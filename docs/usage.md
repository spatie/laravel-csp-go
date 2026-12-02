---
title: Usage
weight: 3
---

This package ships with a few commonly used presets to get you started. We're happy to receive PRs for more services!

Register the presets you want to use for your application in `Policy.Presets` or `ReportOnly.Presets`:

```go
Packages: []laravel.Package{
    csp.New(func(cfg *csp.Config) {
        cfg.Policy.Presets = []csp.Preset{csp.Basic{}, csp.GoogleFonts{}, csp.Stripe{}}
        cfg.ReportOnly.Presets = []csp.Preset{MyPreset{}}
    }),
},
```

If you have app-specific needs or the service you're integrating isn't included in this package, you can [create your own preset](creating-a-preset.md). You can also register global directives:

```go
csp.New(func(cfg *csp.Config) {
    cfg.Policy.Directives = []csp.DirectiveConfig{
        {Directives: []csp.Directive{csp.Script, csp.Style}, Values: []string{csp.UnsafeEval, csp.UnsafeInline}},
    }
    cfg.ReportOnly.Directives = []csp.DirectiveConfig{
        {Directives: []csp.Directive{csp.Script}, Values: []string{csp.Self}},
    }
})
```

Directives are applied after presets. Setting `cfg.Policy = csp.PolicyConfig{}` disables the enforcing policy while leaving report-only configuration available. A reporting URL alone does not make an empty policy active.

## Included presets

`Basic`, `AdobeFonts`, `Alchemer`, `Algolia`, `Bootstrap`, `BunnyFonts`, `Chargebee`, `Clarity`, `CloudflareCdn`, `CloudflareTurnstile`, `CloudflareWebAnalytics`, `Cookiebot`, `Fathom`, `Featurebase`, `Firebase`, `GoogleAds`, `GoogleAnalytics`, `GoogleFonts`, `GoogleLookerStudio`, `GoogleMaps`, `GoogleRecaptcha`, `GoogleTagManager`, `GoogleTlds`, `Hcaptcha`, `HeapAnalytics`, `Hireroad`, `HotJar`, `HubSpot`, `Intercom`, `JQuery`, `JsDelivr`, `LaravelPulse`, `Maze`, `MetaPixel`, `Plain`, `PlausibleAnalytics`, `Posthog`, `Rollbar`, `Sentry`, `Stripe`, `SurveyMonkey`, `ThereThere`, `TicketTailor`, `Tolt`, `TrackJs`, `Vimeo`, `VisualWebsiteOptimizer`, and `Whereby`.

All names are exported types in the root `csp` package. Instantiate them with `{}`, for example `csp.GoogleFonts{}`. Each preset's serialized policy is checked against an independent fixture from the PHP package.

### Laravel Pulse

The `LaravelPulse` preset is a standalone policy for the PHP Pulse dashboard's resources. Use it only on a route serving compatible assets, not in the global preset list or combined with `Basic`.

Pulse uses inline scripts and styles, and its bundled Livewire/Alpine JavaScript requires `unsafe-eval`. This preset allows those features while blocking other resources by default. It allows same-origin connections, Bunny's Figtree fonts, data images, Gravatar avatars, and Unavatar icons. Custom cards or avatar URLs may need a custom preset with additional sources.

This preset does not install Laravel Pulse in Go.
