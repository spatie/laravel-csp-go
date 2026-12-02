# Set Content Security Policy headers in Laravel Go apps

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-csp-go?style=flat-square)](https://github.com/spatie/laravel-csp-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-csp-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-csp-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-csp-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-csp-go)

By default, all scripts on a webpage are allowed to send and fetch data to any site they want. This can be a security problem. Imagine one of your JavaScript dependencies sends all keystrokes, including passwords, to a third party website.

Setting Content Security Policy headers helps solve this problem. These headers dictate which sites your site is allowed to contact. This package makes it easy for you to set the right headers in Laravel Go applications.

This readme does not aim to fully explain all the possible usages of CSP and its directives. We highly recommend that you read [Mozilla's documentation on Content Security Policy](https://developer.mozilla.org/en-US/docs/Web/HTTP/CSP) before using this package.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-csp-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-csp-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-csp-go@v0.1.0
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    "github.com/spatie/laravel-csp-go"
    laravel "go.laravel.com"
    "go.laravel.com/config"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{csp.New()},
        Middleware: func(m *laravel.Middleware, _ *config.Config) {
            m.Global.Append(csp.AddCspHeaders{})
        },
    }
}
```

Alternatively, apply `csp.AddCspHeaders{}` on a route or route group. A route can replace the configured policies with `csp.AddCspHeaders{Preset: MyPreset{}}`. Registering the package alone does not add middleware.

## Usage

This package ships with all 48 presets from [spatie/laravel-csp](https://github.com/spatie/laravel-csp). `Basic` allows same-origin resources, blocks objects, and adds a request-scoped nonce to scripts and styles.

```go
csp.New(func(cfg *csp.Config) {
    cfg.Policy.Presets = []csp.Preset{csp.Basic{}, csp.GoogleFonts{}, csp.Stripe{}}
    cfg.ReportOnly.Presets = []csp.Preset{MyPreset{}}
    cfg.ReportURI = "https://example.com/csp-reports"
})
```

Configuration callbacks run after environment defaults. The `CSP_ENABLED`, `CSP_NONCE_ENABLED`, `CSP_ENABLED_WHILE_HOT_RELOADING`, `CSP_REPORT_URI`, `CSP_REPORT_TO`, `CSP_REPORT_ONLY_URI`, and `CSP_REPORT_ONLY_TO` variables match the PHP package.

### Creating a preset

An example of a CSP directive is `script-src`. If this has the value `'self' www.google.com` then your site can only load scripts from its own domain or `www.google.com`.

```go
type MyPreset struct{}

func (MyPreset) Configure(p *csp.Policy, nonce string) error {
    return p.Add(csp.Script, csp.Self, "www.google.com").
        Add(csp.Style, "sha256-hash").
        AddNonce(csp.Script, nonce).Err()
}
```

Keywords such as `csp.Self` include their required quotes. Hashes are quoted automatically. Calling `Add(csp.UpgradeInsecureRequests)` adds a valueless directive. `Contents()` returns the serialized policy or an error without partial output. Trusted Types names remain unquoted.

### Using inline scripts and styles

When using CSP you must specifically allow inline scripts or styles. The recommended way is a nonce, unique per request and shared by the CSP header and HTML tags. `Basic` configures script and style nonces for you.

```html
<script nonce="{{cspNonce}}">
    // Your inline script
</script>
```

The middleware uses Laravel's native Vite nonce context. `{{vite ...}}` and `{{viteReactRefresh}}` use the same nonce. From a handler, retrieve it with `csp.Nonce(r)`. Replace `cfg.NonceGenerator` with your own context-aware function when needed.

### Outputting a CSP policy as a meta tag

Place `{{cspMetaTag}}` in the HTML `<head>`. For meta-only use, register `csp.AddCspHeaders{MetaOnly: true}` to initialize nonces without adding HTTP policies.

Unlike PHP, this port does not output report-only meta tags, which browsers do not support. It also removes `report-uri`, `report-to`, `frame-ancestors`, and `sandbox` from meta tags and escapes the content. Use HTTP headers for these features.

### Reporting CSP errors

Register presets in `cfg.ReportOnly.Presets` to test a policy without blocking requests. Configure `ReportURI` for legacy reporting, or `ReportTo` and `ReportingEndpoints` for the Reporting API. Separate `ReportOnlyURI` and `ReportOnlyTo` settings fall back to the enforcing policy's endpoints when empty.

See the [full documentation](https://spatie.be/docs/laravel-csp-go/v1/introduction) for presets, configuration, and differences from PHP.

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-csp-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
