---
title: Reporting CSP errors
weight: 7
---

### In the browser

Instead of outright blocking all violations, you can configure a CSP policy in report-only mode by registering presets in `ReportOnly.Presets`. In this case all requests will be made, but violations will display in your browser's console.

```go
csp.New(func(cfg *csp.Config) {
    cfg.ReportOnly.Presets = []csp.Preset{MyPreset{}}
})
```

### To an external URL

Any violations against the policy can be reported to a given URL. There are two CSP directives for this:

- `report-uri` is the original directive. It is deprecated, but still supported by most browsers. Set the URL in `ReportURI` or `CSP_REPORT_URI`.
- `report-to` is the modern replacement. It points to a named endpoint defined in the `Reporting-Endpoints` HTTP header. Set the name in `ReportTo` and the URL in `ReportingEndpoints`.

While the new directive is rolling out across browsers, you can configure both at the same time. Older browsers use `report-uri`, newer ones use `report-to`.

```go
csp.New(func(cfg *csp.Config) {
    cfg.ReportURI = "https://example.com/csp-reports"
    cfg.ReportTo = "default"
    cfg.ReportingEndpoints = []csp.ReportingEndpoint{
        {Name: "default", URL: "https://example.com/csp-reports"},
    }
})
```

A service specifically built for handling these violation reports is [report-uri.com](https://report-uri.com).

If enforcing and report-only policies need to report to different endpoints, configure `ReportOnlyURI` and `ReportOnlyTo`:

```go
csp.New(func(cfg *csp.Config) {
    cfg.ReportURI = "https://example.report-uri.com/r/d/csp/enforce"
    cfg.ReportOnlyURI = "https://example.report-uri.com/r/d/csp/reportOnly"
    cfg.ReportTo = "enforce"
    cfg.ReportOnlyTo = "preview"
    cfg.ReportingEndpoints = []csp.ReportingEndpoint{
        {Name: "enforce", URL: "https://example.com/enforce"},
        {Name: "preview", URL: "https://example.com/preview"},
    }
})
```

When a report-only endpoint is empty, it reuses the enforcing endpoint. Reporting settings do not activate an otherwise empty policy. Route-specific preset overrides do not inherit global reporting configuration.

This package configures response headers. It does not add a report ingestion route or store reports. Point reporting at your own endpoint or a reporting service. Reporting through meta tags is not supported by browsers.
