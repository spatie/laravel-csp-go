---
title: Installation and setup
weight: 2
---

## Upgrading to v0.1.3

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.7.0`.

```sh
go get github.com/spatie/laravel-csp-go@v0.1.3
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

Registering `csp.New()` installs the configuration and template helpers. Add the middleware to enable CSP headers.

Alternatively you can apply the middleware on the route or route group level:

```go
route.Get("/my-page", showPage).Middleware(csp.AddCspHeaders{})
```

You can also pass a preset to the middleware:

```go
route.Get("/my-page", showPage).Middleware(csp.AddCspHeaders{Preset: MyPreset{}})
```

The given preset overrides the configured policies for that route or group of routes, including their reporting settings.

## Configuration

You can configure the package in a callback passed to `New`:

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

Callbacks run after the environment settings. Set preset lists, additional directives and reporting endpoint lists in code.

Debug server error responses do not receive headers. In debug mode, CSP is also skipped while Vite is hot reloading unless `EnabledWhileHotReloading` is true.
