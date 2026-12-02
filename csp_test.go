package csp_test

import (
	"context"
	"errors"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	csp "github.com/spatie/laravel-csp-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

type applicationPreset struct{ host string }

func (p applicationPreset) Configure(policy *csp.Policy, nonce string) error {
	return policy.Add(csp.Script, p.host).AddNonce(csp.Script, nonce).Err()
}

func newApp(t testing.TB, pkg laravel.Package, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg},
		Views: fstest.MapFS{
			"page.html":   {Data: []byte(`<head>{{cspMetaTag}}</head><script nonce="{{cspNonce}}">ok</script>{{viteReactRefresh}}`)},
			"custom.html": {Data: []byte(`<head>{{cspMetaTag .Preset}}</head>`)},
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Global.Append(csp.AddCspHeaders{}) },
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Get("/page", func(r *web.Request) *web.Response { return web.View("page", nil) })
			route.Get("/custom-meta", func(r *web.Request) *web.Response {
				return web.View("custom", map[string]any{"Preset": applicationPreset{"custom-meta.test"}})
			})
			route.Get("/nonce", func(r *web.Request) *web.Response { return web.Text(csp.Nonce(r)) })
			route.Get("/custom", func(r *web.Request) *web.Response { return web.Text(csp.Nonce(r)) }).Middleware(csp.AddCspHeaders{Preset: applicationPreset{"custom.test"}})
			route.Get("/existing", func(r *web.Request) *web.Response {
				return web.Text("ok").WithHeader("Content-Security-Policy-Report-Only", "default-src 'none'")
			})
			route.Get("/error", func(r *web.Request) *web.Response { return web.Abort(503) })
		}},
	}, with...)
}

func TestRequestNonceIsSharedWithPoliciesViewsAndVite(t *testing.T) {
	client := newApp(t, csp.New())
	first := client.Get("/page").AssertOK()
	match := regexp.MustCompile(`<script nonce="([^"]+)"`).FindStringSubmatch(first.Body)
	if len(match) != 2 {
		t.Fatalf("missing nonce attribute: %s", first.Body)
	}
	nonce := html.UnescapeString(match[1])
	first.AssertHeaderContains("Content-Security-Policy", "script-src 'self' 'nonce-"+nonce+"'").
		AssertSee("http-equiv=\"Content-Security-Policy\"")
	if !strings.Contains(first.Body, "&#39;nonce-"+nonce+"&#39;") {
		t.Fatalf("meta tag nonce mismatch: %s", first.Body)
	}
	second := client.Get("/nonce").AssertOK()
	if second.Body == nonce || second.Body == "" {
		t.Fatal("nonce leaked across requests")
	}
}

func TestCustomPresetsAndNonceGeneratorAreUsedEndToEnd(t *testing.T) {
	client := newApp(t, csp.New(func(cfg *csp.Config) {
		cfg.Policy.Presets = []csp.Preset{applicationPreset{"app.test"}}
		cfg.NonceGenerator = func(context.Context) (string, error) { return "Y3VzdG9tLWdlbmVyYXRvci1ub25jZQ==", nil }
		cfg.ReportOnly.Presets = []csp.Preset{csp.Basic{}}
		cfg.ReportURI = "/enforce"
		cfg.ReportTo = "enforce"
		cfg.ReportOnlyURI = "/report-only"
		cfg.ReportOnlyTo = "preview"
		cfg.ReportingEndpoints = []csp.ReportingEndpoint{{Name: "enforce", URL: "https://a.test/reports"}, {Name: "preview", URL: "https://b.test/reports"}}
	}))
	client.Get("/nonce").AssertOK().AssertSee("Y3VzdG9tLWdlbmVyYXRvci1ub25jZQ==").
		AssertHeader("Content-Security-Policy", "script-src app.test 'nonce-Y3VzdG9tLWdlbmVyYXRvci1ub25jZQ==';report-uri /enforce;report-to enforce").
		AssertHeaderContains("Content-Security-Policy-Report-Only", "report-uri /report-only;report-to preview").
		AssertHeader("Reporting-Endpoints", `enforce="https://a.test/reports", preview="https://b.test/reports"`)
	client.Get("/custom").AssertOK().AssertHeader("Content-Security-Policy", "script-src custom.test 'nonce-Y3VzdG9tLWdlbmVyYXRvci1ub25jZQ=='").
		AssertHeaderMissing("Content-Security-Policy-Report-Only").AssertHeaderMissing("Reporting-Endpoints")
	client.Get("/existing").AssertOK().AssertHeaderMissing("Content-Security-Policy").
		AssertHeader("Content-Security-Policy-Report-Only", "default-src 'none'").AssertHeaderMissing("Reporting-Endpoints")
}

func TestReportOnlyFallbackAndEmptyPolicies(t *testing.T) {
	for _, empty := range []bool{false, true} {
		client := newApp(t, csp.New(func(cfg *csp.Config) {
			cfg.NonceEnabled = false
			cfg.Policy = csp.PolicyConfig{}
			cfg.ReportURI = "/shared"
			cfg.ReportTo = "shared"
			if !empty {
				cfg.ReportOnly.Directives = []csp.DirectiveConfig{{Directives: []csp.Directive{csp.Script, csp.Style}, Values: []string{csp.Self}}}
			}
		}))
		response := client.Get("/nonce").AssertOK().AssertHeaderMissing("Content-Security-Policy")
		if empty {
			response.AssertHeaderMissing("Content-Security-Policy-Report-Only")
		} else {
			response.AssertHeader("Content-Security-Policy-Report-Only", "script-src 'self';style-src 'self';report-uri /shared;report-to shared")
		}
	}
}

func TestEnvironmentDefaultsAndExplicitOverrides(t *testing.T) {
	pkg := csp.New()
	first := newApp(t, pkg, laraveltest.Env(map[string]string{"CSP_ENABLED": "false"}))
	second := newApp(t, pkg, laraveltest.Env(map[string]string{"CSP_NONCE_ENABLED": "false", "CSP_REPORT_URI": "/env"}))
	first.Get("/nonce").AssertOK().AssertHeaderMissing("Content-Security-Policy")
	second.Get("/nonce").AssertOK().AssertHeaderContains("Content-Security-Policy", "report-uri /env")
	overridden := newApp(t, csp.New(func(cfg *csp.Config) { cfg.Enabled = true; cfg.NonceEnabled = false }), laraveltest.Env(map[string]string{"CSP_ENABLED": "false"}))
	overridden.Get("/nonce").AssertOK().AssertHeaderPresent("Content-Security-Policy")
}

func TestDebugErrorAndHotReloadBypasses(t *testing.T) {
	newApp(t, csp.New(), laraveltest.Env(map[string]string{"APP_DEBUG": "false"})).Get("/error").AssertStatus(503).AssertHeaderPresent("Content-Security-Policy")
	newApp(t, csp.New(), laraveltest.Env(map[string]string{"APP_DEBUG": "true"})).Get("/error").AssertStatus(503).AssertHeaderMissing("Content-Security-Policy")
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "public"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "public/hot"), []byte("http://localhost:5173"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, enabled := range []bool{false, true} {
		client := newApp(t, csp.New(func(cfg *csp.Config) { cfg.EnabledWhileHotReloading = enabled }),
			laraveltest.Env(map[string]string{"APP_DEBUG": "true"}),
			laraveltest.OptionFunc(func(_ testing.TB, opts *laravel.Options) { opts.Config.App.BasePath = dir }))
		response := client.Get("/page").AssertOK()
		if enabled {
			response.AssertHeaderPresent("Content-Security-Policy")
			match := regexp.MustCompile(`'nonce-([^']+)'`).FindStringSubmatch(response.Header.Get("Content-Security-Policy"))
			if len(match) != 2 {
				t.Fatal("missing policy nonce")
			}
			nonce := match[1]
			if !strings.Contains(response.Body, `<script type="module" nonce="`+nonce+`">`) {
				t.Fatalf("Vite nonce missing: %s", response.Body)
			}
		} else {
			response.AssertHeaderMissing("Content-Security-Policy")
		}
	}
}

func TestMetaOnlyAndMiddlewareAreExplicit(t *testing.T) {
	for _, metaOnly := range []bool{false, true} {
		client := newApp(t, csp.New(), laraveltest.OptionFunc(func(_ testing.TB, opts *laravel.Options) {
			opts.Middleware = func(m *laravel.Middleware, _ *config.Config) {
				if metaOnly {
					m.Global.Append(csp.AddCspHeaders{MetaOnly: true})
				}
			}
		}))
		response := client.Get("/page").AssertOK().AssertHeaderMissing("Content-Security-Policy")
		if metaOnly && !regexp.MustCompile(`<script nonce="[^"]+"`).MatchString(response.Body) {
			t.Fatal("missing meta-only nonce")
		}
		client.Get("/custom-meta").AssertOK().AssertHeaderMissing("Content-Security-Policy").AssertSee("script-src custom-meta.test")
	}
}

func TestFailuresDoNotSendAnIncompletePolicy(t *testing.T) {
	for _, configure := range []func(*csp.Config){
		func(cfg *csp.Config) {
			cfg.NonceGenerator = func(context.Context) (string, error) { return "", errors.New("generator offline") }
		},
		func(cfg *csp.Config) {
			cfg.NonceGenerator = func(context.Context) (string, error) { return "bad nonce", nil }
		},
		func(cfg *csp.Config) {
			cfg.ReportOnly.Presets = []csp.Preset{csp.PresetFunc(func(p *csp.Policy, _ string) error { return p.Add(csp.Script, "x;default-src *").Err() })}
		},
	} {
		newApp(t, csp.New(configure)).Get("/nonce").AssertStatus(500).AssertHeaderMissing("Content-Security-Policy").AssertHeaderMissing("Content-Security-Policy-Report-Only")
	}
}

func TestInvalidConfigurationStopsStartup(t *testing.T) {
	for _, test := range []struct {
		env    map[string]string
		change func(*csp.Config)
	}{
		{env: map[string]string{"CSP_ENABLED": "perhaps"}},
		{change: func(cfg *csp.Config) { cfg.NonceGenerator = nil }},
		{change: func(cfg *csp.Config) { cfg.ReportURI = "/reports\r\nInjected: yes" }},
		{change: func(cfg *csp.Config) {
			cfg.ReportingEndpoints = []csp.ReportingEndpoint{{Name: "x", URL: `https://x.test/"`}}
		}},
	} {
		pkg := csp.New(func(cfg *csp.Config) {
			if test.change != nil {
				test.change(cfg)
			}
		})
		_, err := laravel.New(laravel.Options{Config: laraveltest.Config(), Env: config.NewEnv(test.env), Packages: []laravel.Package{pkg}})
		if err == nil {
			t.Fatal("expected startup error")
		}
	}
}

func TestConcurrentRequestsKeepNoncesIsolated(t *testing.T) {
	client := newApp(t, csp.New())
	var seen sync.Map
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			response := client.Get("/page").AssertOK()
			match := regexp.MustCompile(`<script nonce="([^"]+)"`).FindStringSubmatch(response.Body)
			if len(match) != 2 {
				t.Error("missing nonce attribute")
				return
			}
			nonce := html.UnescapeString(match[1])
			if _, loaded := seen.LoadOrStore(nonce, true); loaded {
				t.Error("reused nonce")
			}
			if nonce == "" || !strings.Contains(response.Header.Get("Content-Security-Policy"), "'nonce-"+nonce+"'") || !strings.Contains(response.Body, "&#39;nonce-"+nonce+"&#39;") {
				t.Error("nonce mismatch")
			}
		})
	}
	wg.Wait()
}

func TestExistingNativeViteNonceIsPreserved(t *testing.T) {
	client := newApp(t, csp.New(func(cfg *csp.Config) {
		cfg.NonceGenerator = func(context.Context) (string, error) { return "", errors.New("must not run") }
	}), laraveltest.OptionFunc(func(_ testing.TB, opts *laravel.Options) {
		opts.Middleware = func(m *laravel.Middleware, _ *config.Config) {
			m.Global.Append(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
				return next(r.WithContext(vite.WithCSPNonce(r.Context(), "bmF0aXZlLW5vbmNlLWZyb20taG9zdA==")))
			}), csp.AddCspHeaders{})
		}
	}))
	client.Get("/nonce").AssertOK().AssertSee("bmF0aXZlLW5vbmNlLWZyb20taG9zdA==").AssertHeaderContains("Content-Security-Policy", "'nonce-bmF0aXZlLW5vbmNlLWZyb20taG9zdA=='")
}
