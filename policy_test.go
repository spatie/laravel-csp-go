package csp_test

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"

	csp "github.com/spatie/laravel-csp-go"
)

func ExamplePolicy() {
	policy := new(csp.Policy).
		Add(csp.Script, csp.Self, "cdn.example.com").
		Add(csp.Style, "sha256-hash").
		Add(csp.UpgradeInsecureRequests)
	contents, err := policy.Contents()
	if err != nil {
		panic(err)
	}
	fmt.Println(contents)
	// Output: script-src 'self' cdn.example.com;style-src 'sha256-hash';upgrade-insecure-requests
}

func TestPolicySourceRules(t *testing.T) {
	for _, test := range []struct {
		name   string
		policy *csp.Policy
		want   string
	}{
		{"ordered deduplication", new(csp.Policy).Add(csp.Script, csp.Self, "a.test b.test", "a.test").Add(csp.Style, csp.UnsafeInline).Add(csp.Script, "c.test"), "script-src 'self' a.test b.test c.test;style-src 'unsafe-inline'"},
		{"none replaces sources", new(csp.Policy).Add(csp.Img, csp.Self).Add(csp.Img, csp.None), "img-src 'none'"},
		{"sources replace none", new(csp.Policy).Add(csp.Img, csp.None).Add(csp.Img, "a.test"), "img-src a.test"},
		{"empty add preserves none", new(csp.Policy).Add(csp.Img, csp.None).Add(csp.Img), "img-src 'none'"},
		{"hashes", new(csp.Policy).Add(csp.Script, "sha256-first sha384-second sha512-third"), "script-src 'sha256-first' 'sha384-second' 'sha512-third'"},
		{"trusted names", new(csp.Policy).Add(csp.TrustedTypes, "sha256-policy", "default", csp.AllowDuplicates).Add(csp.RequireTrustedTypesFor, csp.ScriptKeyword), "trusted-types sha256-policy default 'allow-duplicates';require-trusted-types-for 'script'"},
		{"multi directive", new(csp.Policy).AddTo([]csp.Directive{csp.Script, csp.Style}, csp.Self, "x.test"), "script-src 'self' x.test;style-src 'self' x.test"},
		{"report replacement", new(csp.Policy).SetReportURI("/old").Add(csp.Default, csp.Self).SetReportURI("/new").SetReportTo("reports"), "default-src 'self';report-uri /new;report-to reports"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.policy.Contents()
			if err != nil || got != test.want {
				t.Fatalf("got %q, %v, want %q", got, err, test.want)
			}
		})
	}
}

func TestInvalidPoliciesNeverEmitPartialOutput(t *testing.T) {
	for _, test := range []struct {
		name   string
		policy *csp.Policy
		want   error
	}{
		{"directive", new(csp.Policy).Add(csp.Directive("default-src;script-src"), "*"), csp.ErrInvalidDirective},
		{"none", new(csp.Policy).Add(csp.Script, csp.None, "x.test"), csp.ErrNoneWithSources},
		{"raw none", new(csp.Policy).Add(csp.Script, "'none' x.test"), csp.ErrNoneWithSources},
		{"semicolon", new(csp.Policy).Add(csp.Default, csp.Self).Add(csp.Script, "good.test", "evil.test;script-src *"), csp.ErrInvalidValue},
		{"newline", new(csp.Policy).Add(csp.Img, "a.test\r\nX-Evil: yes"), csp.ErrInvalidValue},
		{"control", new(csp.Policy).Add(csp.Img, "a.test\x7f"), csp.ErrInvalidValue},
		{"unicode", new(csp.Policy).Add(csp.Img, "é.test"), csp.ErrInvalidValue},
		{"nonce", new(csp.Policy).AddNonce(csp.Script, "a' 'unsafe-inline"), csp.ErrInvalidValue},
		{"report", new(csp.Policy).SetReportURI("/reports;default-src *"), csp.ErrInvalidValue},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.policy.Add(csp.Style, csp.Self).Contents()
			if got != "" || !errors.Is(err, test.want) {
				t.Fatalf("got %q, %v, want no output and %v", got, err, test.want)
			}
			if _, err := test.policy.MetaTag(); !errors.Is(err, test.want) {
				t.Fatal(err)
			}
		})
	}
}

func TestMetaTagEscapesAndOmitsUnsupportedDirectives(t *testing.T) {
	policy := new(csp.Policy).Add(csp.Script, `https://a.test/"<>&`).
		Add(csp.FrameAncestors, csp.None).Add(csp.Sandbox).
		SetReportURI("/reports").SetReportTo("default")
	got, err := policy.MetaTag()
	want := `<meta http-equiv="Content-Security-Policy" content="script-src https://a.test/&#34;&lt;&gt;&amp;">`
	if err != nil || string(got) != want {
		t.Fatalf("got %q, %v", got, err)
	}
	got, err = new(csp.Policy).Add(csp.Sandbox).MetaTag()
	if got != "" || err != nil {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestRandomNonceAndCancellation(t *testing.T) {
	a, err := csp.RandomNonce(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	b, err := csp.RandomNonce(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := base64.StdEncoding.DecodeString(a)
	if err != nil || len(decoded) != 32 || a == b {
		t.Fatalf("invalid or reused nonce: %q, %q, %v", a, b, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := csp.RandomNonce(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func FuzzPolicyRejectsDirectiveInjection(f *testing.F) {
	for _, seed := range []string{"cdn.example.com", "'self'", "sha256-YWJj", "x;script-src *", "\r\nInjected: yes", "'none' x"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		policy := new(csp.Policy).Add(csp.Script, source)
		value, err := policy.Contents()
		if err != nil {
			if value != "" {
				t.Fatal("partial output")
			}
			return
		}
		if !strings.HasPrefix(value, "script-src") || strings.ContainsAny(value, ";\r\n") {
			t.Fatalf("injected directive: %q", value)
		}
	})
}
