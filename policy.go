// Package csp sets Content Security Policy headers in Laravel Go applications.
package csp

import (
	"errors"
	"fmt"
	"html"
	"html/template"
	"slices"
	"strings"
)

var (
	ErrInvalidDirective = errors.New("unsupported CSP directive")
	ErrInvalidValue     = errors.New("invalid CSP value")
	ErrNoneWithSources  = errors.New("'none' must be the only source in an add operation")
)

type directiveValues struct {
	directive Directive
	values    []string
}

// Policy is an ordered, deduplicated builder. Its zero value is an empty policy.
// After an invalid operation, Contents returns the error and no policy text.
// A policy belongs to one request and must not be mutated concurrently.
type Policy struct {
	directives []directiveValues
	err        error
}

// Add appends sources, splitting space-separated expressions. Calling Add
// without sources adds a valueless directive. None replaces earlier sources,
// and later sources replace None. Invalid operations do not partially apply.
func (p *Policy) Add(directive Directive, values ...string) *Policy {
	if p.err != nil {
		return p
	}
	if !directive.valid() {
		p.err = fmt.Errorf("%w: %q", ErrInvalidDirective, directive)
		return p
	}
	var sources []string
	for _, value := range values {
		if !safeValue(value) {
			p.err = fmt.Errorf("%w: %q", ErrInvalidValue, value)
			return p
		}
		for _, token := range strings.Fields(value) {
			if directive != TrustedTypes && (strings.HasPrefix(token, "sha256-") || strings.HasPrefix(token, "sha384-") || strings.HasPrefix(token, "sha512-")) {
				token = "'" + token + "'"
			}
			sources = append(sources, token)
		}
	}
	none := slices.Contains(sources, None)
	if none && len(sources) > 1 {
		p.err = ErrNoneWithSources
		return p
	}
	i := slices.IndexFunc(p.directives, func(v directiveValues) bool { return v.directive == directive })
	if i < 0 {
		p.directives = append(p.directives, directiveValues{directive: directive})
		i = len(p.directives) - 1
	}
	current := &p.directives[i].values
	if none {
		*current = nil
	} else if len(sources) > 0 {
		*current = slices.DeleteFunc(*current, func(v string) bool { return v == None })
	}
	for _, source := range sources {
		if !slices.Contains(*current, source) {
			*current = append(*current, source)
		}
	}
	return p
}

// AddTo applies the same sources to several directives.
func (p *Policy) AddTo(directives []Directive, values ...string) *Policy {
	for _, directive := range directives {
		p.Add(directive, values...)
	}
	return p
}

// AddNonce allows nonce for directive. An empty nonce omits nonce handling.
func (p *Policy) AddNonce(directive Directive, nonce string) *Policy {
	if p.err != nil || nonce == "" {
		return p
	}
	if err := validateNonce(nonce); err != nil {
		p.err = err
		return p
	}
	return p.Add(directive, "'nonce-"+nonce+"'")
}

// SetReportURI replaces the legacy violation report URL.
func (p *Policy) SetReportURI(uri string) *Policy { return p.replace(Report, uri) }

// SetReportTo replaces the name of the Reporting API endpoint.
func (p *Policy) SetReportTo(name string) *Policy { return p.replace(ReportTo, name) }

func (p *Policy) replace(directive Directive, value string) *Policy {
	if p.err != nil {
		return p
	}
	replacement := new(Policy).Add(directive, value)
	if replacement.err != nil {
		p.err = replacement.err
		return p
	}
	p.directives = slices.DeleteFunc(p.directives, func(v directiveValues) bool { return v.directive == directive })
	p.directives = append(p.directives, replacement.directives...)
	return p
}

// Err returns the first builder error.
func (p *Policy) Err() error { return p.err }

// Empty reports whether there are no directives.
func (p *Policy) Empty() bool { return len(p.directives) == 0 }

// Contents serializes a policy, or returns an error without partial output.
func (p *Policy) Contents() (string, error) {
	if p.err != nil {
		return "", p.err
	}
	var directives []string
	for _, entry := range p.directives {
		value := string(entry.directive)
		if len(entry.values) > 0 {
			value += " " + strings.Join(entry.values, " ")
		}
		directives = append(directives, value)
	}
	return strings.Join(directives, ";"), nil
}

// MetaTag escapes an enforcing policy for use in an HTML head. Directives not
// supported in meta tags are omitted. Report-only policies require HTTP headers.
func (p *Policy) MetaTag() (template.HTML, error) {
	if p.err != nil {
		return "", p.err
	}
	filtered := new(Policy)
	for _, entry := range p.directives {
		switch entry.directive {
		case Report, ReportTo, FrameAncestors, Sandbox:
			continue
		}
		filtered.directives = append(filtered.directives, entry)
	}
	if filtered.Empty() {
		return "", nil
	}
	value, err := filtered.Contents()
	if err != nil {
		return "", err
	}
	return template.HTML(`<meta http-equiv="Content-Security-Policy" content="` + html.EscapeString(value) + `">`), nil
}

func safeValue(value string) bool {
	for _, b := range []byte(value) {
		if b < 32 || b > 126 || b == ';' {
			return false
		}
	}
	return true
}

func validateNonce(nonce string) error {
	if nonce == "" {
		return fmt.Errorf("%w: empty nonce", ErrInvalidValue)
	}
	for _, b := range []byte(nonce) {
		if !(b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || strings.ContainsRune("+/-_=", rune(b))) {
			return fmt.Errorf("%w: unsafe nonce", ErrInvalidValue)
		}
	}
	return nil
}
