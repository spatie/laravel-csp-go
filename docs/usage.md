---
title: Usage
weight: 3
---

This package ships with a few commonly used presets to get you started. We're happy to receive PRs for more services!

| Preset | Service |
| --- | --- |
| `Basic` | Scripts, styles and images from your own domain |
| `AdobeFonts` | [Adobe Fonts](https://fonts.adobe.com) |
| `Alchemer` | [alchemer.com](https://www.alchemer.com) |
| `Algolia` | [algolia.com](https://www.algolia.com) |
| `Bootstrap` | [getbootstrap.com](https://getbootstrap.com) |
| `BunnyFonts` | [fonts.bunny.net](https://fonts.bunny.net) |
| `Chargebee` | [chargebee.com](https://www.chargebee.com) |
| `CloudflareCdn` | [Cloudflare CDN](https://www.cloudflare.com/application-services/products/cdn/) |
| `CloudflareTurnstile` | [Cloudflare Turnstile](https://www.cloudflare.com/application-services/products/turnstile/) |
| `CloudflareWebAnalytics` | [Cloudflare Web Analytics](https://developers.cloudflare.com/web-analytics/) |
| `Cookiebot` | [cookiebot.com](https://www.cookiebot.com) |
| `Fathom` | [usefathom.com](https://usefathom.com) |
| `Featurebase` | [featurebase.app](https://www.featurebase.app) |
| `Firebase` | [firebase.google.com](https://firebase.google.com) |
| `GoogleTlds` | Google top-level domains for connections and images |
| `GoogleAnalytics`, `GoogleTagManager` | Google Analytics and Tag Manager |
| `GoogleAds` | [ads.google.com](https://ads.google.com) |
| `GoogleFonts` | [fonts.google.com](https://fonts.google.com) |
| `GoogleLookerStudio` | [lookerstudio.google.com](https://lookerstudio.google.com) |
| `GoogleMaps` | [maps.google.com](https://maps.google.com) |
| `GoogleRecaptcha` | [Google reCAPTCHA](https://developers.google.com/recaptcha) |
| `Hcaptcha` | [hcaptcha.com](https://hcaptcha.com) |
| `HeapAnalytics` | [heap.io](https://heap.io) |
| `Hireroad` | [hireroad.com](https://hireroad.com) |
| `HotJar` | [hotjar.com](https://hotjar.com) |
| `HubSpot` | [hubspot.com](https://www.hubspot.com) |
| `Intercom` | [intercom.com](https://intercom.com) |
| `JsDelivr` | [jsdelivr.com](https://www.jsdelivr.com) |
| `JQuery` | [jquery.com](https://jquery.com) |
| `LaravelPulse` | [Laravel Pulse](https://laravel.com/docs/pulse), standalone on Pulse routes only |
| `Maze` | [maze.co](https://maze.co) |
| `MetaPixel` | [Meta Pixel](https://www.facebook.com/business/tools/meta-pixel) |
| `Clarity` | [clarity.microsoft.com](https://clarity.microsoft.com) |
| `Plain` | [plain.com](https://plain.com) |
| `PlausibleAnalytics` | [plausible.io](https://plausible.io) |
| `Posthog` | [posthog.com](https://posthog.com) |
| `Rollbar` | [rollbar.com](https://rollbar.com) |
| `Sentry` | [sentry.io](https://sentry.io) |
| `Stripe` | [stripe.com](https://stripe.com) |
| `SurveyMonkey` | [surveymonkey.com](https://www.surveymonkey.com) |
| `ThereThere` | [there-there.app](https://there-there.app) |
| `TicketTailor` | [tickettailor.com](https://www.tickettailor.com) |
| `Tolt` | [tolt.io](https://tolt.io) |
| `TrackJs` | [trackjs.com](https://trackjs.com) |
| `Vimeo` | [vimeo.com](https://vimeo.com) |
| `VisualWebsiteOptimizer` | [vwo.com](https://vwo.com) |
| `Whereby` | [whereby.com](https://whereby.com) |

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

### Laravel Pulse

The `LaravelPulse` preset is a standalone policy for the PHP Pulse dashboard's resources. Use it only on a route serving compatible assets, not in the global preset list or combined with `Basic`.

Pulse uses inline scripts and styles, and its bundled Livewire/Alpine JavaScript requires `unsafe-eval`. This preset allows those features while blocking other resources by default. It allows same-origin connections, Bunny's Figtree fonts, data images, Gravatar avatars, and Unavatar icons. Custom cards or avatar URLs may need a custom preset with additional sources.

This preset does not install Laravel Pulse in Go.
