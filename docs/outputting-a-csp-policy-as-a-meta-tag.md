---
title: Outputting a CSP policy as a meta tag
weight: 6
---

In rare circumstances, a large site may have so many external connections that the CSP header exceeds the maximum header size. Or you might be generating a static page and don't control the headers when the response is sent. The [CSP specification](https://developer.mozilla.org/en-US/docs/Web/HTTP/CSP) allows for outputting policy information as a meta tag in the head of a webpage.

This package provides a `cspMetaTag` template function:

```html
<head>
    {{cspMetaTag}}
</head>
```

For meta-only use, initialize the nonce without emitting CSP headers:

```go
Middleware: func(m *laravel.Middleware, _ *config.Config) {
    m.Global.Append(csp.AddCspHeaders{MetaOnly: true})
},
```

The helper renders the configured enforcing policy. To use a specific preset from a handler:

```go
tag, err := csp.From(r).MetaTag(r, MyPreset{})
if err != nil {
    return web.Fail(err)
}
return web.View("page", map[string]any{"CSP": tag})
```

Place `{{.CSP}}` in the view's `<head>`. The result is escaped `template.HTML`, so Go templates do not double-escape the generated tag.

For a standalone policy, call `policy.MetaTag()`. An empty policy produces no tag.

Unlike PHP, this port does not output report-only meta tags. Browsers ignore report-only policies in meta tags. The `report-uri`, `report-to`, `sandbox`, and `frame-ancestors` directives are also omitted because they do not work there. Use HTTP headers when you need these features. The meta helper never emits the configured report-only policy.
