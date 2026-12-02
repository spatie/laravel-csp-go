---
title: Installation and setup
weight: 2
---

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-csp-go@v0.1.0
```

Install the package explicitly in `bootstrap/app.go`. You can add CSP headers to all responses of your app by registering the middleware globally:

```go
import (
    csp "github.com/spatie/laravel-csp-go"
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

Installing the Go module alone does not activate the package. Registering `csp.New()` installs configuration and the `cspMetaTag` template helper, but middleware remains explicit. No package-tools dependency or config publishing command is needed.

Alternatively you can apply the middleware on the route or route group level:

```go
route.Get("/my-page", showPage).Middleware(csp.AddCspHeaders{})
```

You can also pass a preset to the middleware:

```go
route.Get("/my-page", showPage).Middleware(csp.AddCspHeaders{Preset: MyPreset{}})
```

The given preset overrides both configured policies for that route. It does not inherit global reporting endpoints. If a nested route already sets either CSP header, outer middleware preserves it.

## Configuration

Pass configuration callbacks to `New`. They run after environment defaults. `DefaultConfig()` exposes the same defaults outside an application:

```go
csp.New(func(cfg *csp.Config) {
    cfg.Policy.Presets = []csp.Preset{csp.Basic{}}
    cfg.ReportOnly.Presets = nil
    cfg.Enabled = true
    cfg.NonceEnabled = true
    cfg.EnabledWhileHotReloading = false
    cfg.NonceGenerator = csp.RandomNonce
})
```

| Environment variable | Default | Config field |
| --- | --- | --- |
| `CSP_ENABLED` | `true` | `Enabled` |
| `CSP_NONCE_ENABLED` | `true` | `NonceEnabled` |
| `CSP_ENABLED_WHILE_HOT_RELOADING` | `false` | `EnabledWhileHotReloading` |
| `CSP_REPORT_URI` | empty | `ReportURI` |
| `CSP_REPORT_TO` | empty | `ReportTo` |
| `CSP_REPORT_ONLY_URI` | empty | `ReportOnlyURI` |
| `CSP_REPORT_ONLY_TO` | empty | `ReportOnlyTo` |

Invalid typed environment values stop startup. Empty report-only endpoints fall back to their enforcing counterparts. Set preset lists, additional directives and reporting endpoint lists in code.

Debug server error responses do not receive headers. In debug mode, CSP is also skipped while Vite is hot reloading unless `EnabledWhileHotReloading` is true.

Presets and nonce generators may be shared by concurrent requests and must be concurrency-safe. Policy builders belong to one request. Reusing a `Package` across isolated applications creates fresh configuration for each application.
