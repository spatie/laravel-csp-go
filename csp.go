package csp

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"html/template"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// Preset adds a reusable set of sources to a request's policy.
type Preset interface {
	Configure(policy *Policy, nonce string) error
}

// PresetFunc adapts an application function into a preset.
type PresetFunc func(*Policy, string) error

func (f PresetFunc) Configure(p *Policy, nonce string) error { return f(p, nonce) }

// NonceGenerator runs once per request. Implementations must be concurrency-safe
// and return a base64 value derived from at least 16 cryptographically random bytes.
type NonceGenerator func(context.Context) (string, error)

// RandomNonce returns 32 cryptographically random bytes encoded as base64.
func RandomNonce(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	var data [32]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data[:]), nil
}

// PolicyConfig applies presets before additional directives. Presets must be
// concurrency-safe. Each invocation receives its own policy builder.
type PolicyConfig struct {
	Presets    []Preset
	Directives []DirectiveConfig
}

// DirectiveConfig applies Values to each of Directives. Empty Values means a
// valueless directive, such as upgrade-insecure-requests.
type DirectiveConfig struct {
	Directives []Directive
	Values     []string
}

// Build constructs a fresh policy for nonce.
func (c PolicyConfig) Build(nonce string) (*Policy, error) {
	p := new(Policy)
	for _, preset := range c.Presets {
		if preset == nil {
			return nil, fmt.Errorf("csp: nil preset")
		}
		if err := preset.Configure(p, nonce); err != nil {
			return nil, err
		}
	}
	for _, entry := range c.Directives {
		p.AddTo(entry.Directives, entry.Values...)
	}
	if err := p.Err(); err != nil {
		return nil, err
	}
	return p, nil
}

// ReportingEndpoint defines a named URL for the Reporting-Endpoints header.
type ReportingEndpoint struct{ Name, URL string }

// Config contains the package's environment-backed settings and extension points.
type Config struct {
	Enabled                     bool
	NonceEnabled                bool
	EnabledWhileHotReloading    bool
	Policy                      PolicyConfig
	ReportOnly                  PolicyConfig
	ReportURI, ReportTo         string
	ReportOnlyURI, ReportOnlyTo string
	ReportingEndpoints          []ReportingEndpoint
	NonceGenerator              NonceGenerator
}

// DefaultConfig returns the same defaults as the PHP package.
func DefaultConfig() Config {
	return Config{Enabled: true, NonceEnabled: true, Policy: PolicyConfig{Presets: []Preset{Basic{}}}, NonceGenerator: RandomNonce}
}

// Package registers CSP configuration and view helpers. Middleware remains
// explicit so applications can choose global, route-level, or meta-only use.
type Package struct{ configure []func(*Config) }

// New applies callbacks after environment defaults in each application.
func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }

// Register installs a fresh application-scoped service and CSP meta tag helper.
func (p *Package) Register(app *laravel.Registrar) error {
	cfg := DefaultConfig()
	env := app.Env()
	cfg.Enabled = env.Bool("CSP_ENABLED", true)
	cfg.NonceEnabled = env.Bool("CSP_NONCE_ENABLED", true)
	cfg.EnabledWhileHotReloading = env.Bool("CSP_ENABLED_WHILE_HOT_RELOADING", false)
	cfg.ReportURI = env.String("CSP_REPORT_URI", "")
	cfg.ReportTo = env.String("CSP_REPORT_TO", "")
	cfg.ReportOnlyURI = env.String("CSP_REPORT_ONLY_URI", "")
	cfg.ReportOnlyTo = env.String("CSP_REPORT_ONLY_TO", "")
	for _, change := range p.configure {
		change(&cfg)
	}
	if err := env.Err(); err != nil {
		return err
	}
	if cfg.NonceEnabled && cfg.NonceGenerator == nil {
		return fmt.Errorf("csp: nonce generator is required when nonces are enabled")
	}
	if _, err := reportingEndpoints(cfg.ReportingEndpoints); err != nil {
		return err
	}
	for _, value := range []string{cfg.ReportURI, cfg.ReportTo, cfg.ReportOnlyURI, cfg.ReportOnlyTo} {
		if !safeValue(value) {
			return fmt.Errorf("%w: reporting configuration", ErrInvalidValue)
		}
	}
	cfg.Policy = clonePolicyConfig(cfg.Policy)
	cfg.ReportOnly = clonePolicyConfig(cfg.ReportOnly)
	cfg.ReportingEndpoints = slices.Clone(cfg.ReportingEndpoints)
	service := &Service{config: cfg}
	app.Services(service)
	app.ViewFuncs(func(ctx context.Context) template.FuncMap {
		return template.FuncMap{"cspMetaTag": func(presets ...Preset) (template.HTML, error) {
			return service.MetaTag(ctx, presets...)
		}}
	})
	return nil
}

func clonePolicyConfig(cfg PolicyConfig) PolicyConfig {
	cfg.Presets = slices.Clone(cfg.Presets)
	cfg.Directives = slices.Clone(cfg.Directives)
	for i := range cfg.Directives {
		cfg.Directives[i].Directives = slices.Clone(cfg.Directives[i].Directives)
		cfg.Directives[i].Values = slices.Clone(cfg.Directives[i].Values)
	}
	return cfg
}

// Service builds policies using one application's immutable configuration.
type Service struct{ config Config }

// From returns the CSP service installed in ctx's Laravel application.
func From(ctx context.Context) *Service { return laravel.ServicesOf[*Service](ctx) }

// Nonce returns the native Laravel/Vite nonce attached to the request.
func Nonce(ctx context.Context) string { return vite.CSPNonce(ctx) }

// Policy builds the enforcing policy using the current request's nonce.
func (s *Service) Policy(ctx context.Context) (*Policy, error) { return s.build(ctx, false) }

// ReportOnlyPolicy builds a reporting policy with its own endpoint overrides.
func (s *Service) ReportOnlyPolicy(ctx context.Context) (*Policy, error) { return s.build(ctx, true) }

func (s *Service) build(ctx context.Context, reportOnly bool) (*Policy, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	cfg := s.config
	if !cfg.Enabled {
		return new(Policy), nil
	}
	definition, uri, to := cfg.Policy, cfg.ReportURI, cfg.ReportTo
	if reportOnly {
		definition = cfg.ReportOnly
		if cfg.ReportOnlyURI != "" {
			uri = cfg.ReportOnlyURI
		}
		if cfg.ReportOnlyTo != "" {
			to = cfg.ReportOnlyTo
		}
	}
	nonce := ""
	if cfg.NonceEnabled {
		nonce = Nonce(ctx)
	}
	policy, err := definition.Build(nonce)
	if err != nil {
		return nil, err
	}
	if !policy.Empty() {
		if uri != "" {
			policy.SetReportURI(uri)
		}
		if to != "" {
			policy.SetReportTo(to)
		}
	}
	return policy, policy.Err()
}

// MetaTag builds the configured enforcing policy, or replaces its presets for
// this call. Report-only policies are deliberately not emitted as meta tags.
func (s *Service) MetaTag(ctx context.Context, presets ...Preset) (template.HTML, error) {
	var policy *Policy
	var err error
	if !s.config.Enabled {
		return "", nil
	}
	if len(presets) == 0 {
		policy, err = s.Policy(ctx)
	} else {
		nonce := ""
		if s.config.NonceEnabled {
			nonce = Nonce(ctx)
		}
		policy, err = (PolicyConfig{Presets: presets}).Build(nonce)
	}
	if err != nil {
		return "", err
	}
	return policy.MetaTag()
}

// AddCspHeaders initializes the nonce before rendering and adds policy headers
// afterward. Preset replaces both global policies on a specific route.
// MetaOnly initializes the nonce without emitting policy headers.
type AddCspHeaders struct {
	Preset   Preset
	MetaOnly bool
}

func (m AddCspHeaders) Handle(r *web.Request, next web.Next) *web.Response {
	s := From(r)
	cfg := s.config
	if !cfg.Enabled {
		return next(r)
	}
	debug := config.From(r).App.Debug
	if debug && !cfg.EnabledWhileHotReloading {
		if _, hot := vite.From(r).HotURL(); hot {
			return next(r)
		}
	}
	if cfg.NonceEnabled {
		nonce := Nonce(r)
		if nonce == "" {
			var err error
			nonce, err = cfg.NonceGenerator(r)
			if err != nil {
				return web.Fail(fmt.Errorf("csp: generate nonce: %w", err))
			}
		}
		if err := validateNonce(nonce); err != nil {
			return web.Fail(err)
		}
		r = r.WithContext(vite.WithCSPNonce(r.Context(), nonce))
	}
	response := next(r)
	if m.MetaOnly || (debug && response.Status >= 500) || response.Header.Values("Content-Security-Policy") != nil || response.Header.Values("Content-Security-Policy-Report-Only") != nil {
		return response
	}
	if m.Preset != nil {
		nonce := ""
		if cfg.NonceEnabled {
			nonce = Nonce(r)
		}
		policy, err := (PolicyConfig{Presets: []Preset{m.Preset}}).Build(nonce)
		if err != nil {
			return web.Fail(err)
		}
		value, err := policy.Contents()
		if err != nil {
			return web.Fail(err)
		}
		return response.WithHeader("Content-Security-Policy", value)
	}
	policy, err := s.Policy(r)
	if err != nil {
		return web.Fail(err)
	}
	reportOnly, err := s.ReportOnlyPolicy(r)
	if err != nil {
		return web.Fail(err)
	}
	for i, p := range []*Policy{policy, reportOnly} {
		if p.Empty() {
			continue
		}
		value, err := p.Contents()
		if err != nil {
			return web.Fail(err)
		}
		response.WithHeader([]string{"Content-Security-Policy", "Content-Security-Policy-Report-Only"}[i], value)
	}
	endpoints, err := reportingEndpoints(cfg.ReportingEndpoints)
	if err != nil {
		return web.Fail(err)
	}
	if endpoints != "" {
		response.WithHeader("Reporting-Endpoints", endpoints)
	}
	return response
}

func reportingEndpoints(endpoints []ReportingEndpoint) (string, error) {
	var values []string
	for _, endpoint := range endpoints {
		if endpoint.Name == "" || !safeValue(endpoint.URL) || strings.ContainsAny(endpoint.URL, "\"\\") {
			return "", fmt.Errorf("%w: reporting endpoint", ErrInvalidValue)
		}
		for _, b := range []byte(endpoint.Name) {
			if !(b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || strings.ContainsRune("_-*", rune(b))) {
				return "", fmt.Errorf("%w: reporting endpoint name", ErrInvalidValue)
			}
		}
		values = append(values, endpoint.Name+`="`+endpoint.URL+`"`)
	}
	return strings.Join(values, ", "), nil
}

var _ laravel.Package = (*Package)(nil)
var _ web.Middleware = AddCspHeaders{}
