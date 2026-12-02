package csp_test

import (
	csp "github.com/spatie/laravel-csp-go"
	"os"
	"strings"
	"testing"
)

func TestPresetsMatchPHPFixtures(t *testing.T) {
	for _, tt := range []struct {
		name   string
		preset csp.Preset
	}{
		{"AdobeFonts", csp.AdobeFonts{}},
		{"Alchemer", csp.Alchemer{}},
		{"Algolia", csp.Algolia{}},
		{"Basic", csp.Basic{}},
		{"Bootstrap", csp.Bootstrap{}},
		{"BunnyFonts", csp.BunnyFonts{}},
		{"Chargebee", csp.Chargebee{}},
		{"Clarity", csp.Clarity{}},
		{"CloudflareCdn", csp.CloudflareCdn{}},
		{"CloudflareTurnstile", csp.CloudflareTurnstile{}},
		{"CloudflareWebAnalytics", csp.CloudflareWebAnalytics{}},
		{"Cookiebot", csp.Cookiebot{}},
		{"Fathom", csp.Fathom{}},
		{"Featurebase", csp.Featurebase{}},
		{"Firebase", csp.Firebase{}},
		{"GoogleAds", csp.GoogleAds{}},
		{"GoogleAnalytics", csp.GoogleAnalytics{}},
		{"GoogleFonts", csp.GoogleFonts{}},
		{"GoogleLookerStudio", csp.GoogleLookerStudio{}},
		{"GoogleMaps", csp.GoogleMaps{}},
		{"GoogleRecaptcha", csp.GoogleRecaptcha{}},
		{"GoogleTagManager", csp.GoogleTagManager{}},
		{"GoogleTlds", csp.GoogleTlds{}},
		{"Hcaptcha", csp.Hcaptcha{}},
		{"HeapAnalytics", csp.HeapAnalytics{}},
		{"Hireroad", csp.Hireroad{}},
		{"HotJar", csp.HotJar{}},
		{"HubSpot", csp.HubSpot{}},
		{"Intercom", csp.Intercom{}},
		{"JQuery", csp.JQuery{}},
		{"JsDelivr", csp.JsDelivr{}},
		{"LaravelPulse", csp.LaravelPulse{}},
		{"Maze", csp.Maze{}},
		{"MetaPixel", csp.MetaPixel{}},
		{"Plain", csp.Plain{}},
		{"PlausibleAnalytics", csp.PlausibleAnalytics{}},
		{"Posthog", csp.Posthog{}},
		{"Rollbar", csp.Rollbar{}},
		{"Sentry", csp.Sentry{}},
		{"Stripe", csp.Stripe{}},
		{"SurveyMonkey", csp.SurveyMonkey{}},
		{"ThereThere", csp.ThereThere{}},
		{"TicketTailor", csp.TicketTailor{}},
		{"Tolt", csp.Tolt{}},
		{"TrackJs", csp.TrackJs{}},
		{"Vimeo", csp.Vimeo{}},
		{"VisualWebsiteOptimizer", csp.VisualWebsiteOptimizer{}},
		{"Whereby", csp.Whereby{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, err := (csp.PolicyConfig{Presets: []csp.Preset{tt.preset}}).Build("")
			if err != nil {
				t.Fatal(err)
			}
			got, err := p.Contents()
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile("testdata/presets/" + tt.name + ".txt")
			if err != nil {
				t.Fatal(err)
			}
			if got != strings.TrimSpace(string(want)) {
				t.Fatalf("got %q\nwant %q", got, want)
			}
		})
	}
}
