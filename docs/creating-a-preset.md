---
title: Creating a preset
weight: 4
---

An example of a CSP directive is `script-src`. If this has the value `'self' www.google.com` then your site can only load scripts from its own domain or `www.google.com`. You'll find [a list with all CSP directives](https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Content-Security-Policy) at Mozilla's developer site.

According to the spec certain directive values need quotes. Examples are `'self'`, `'none'`, and `'unsafe-inline'`. Use the keyword constants to add the quotes. Script and style hashes are detected and quoted automatically.

```go
type MyPreset struct{}

func (MyPreset) Configure(p *csp.Policy, nonce string) error {
    return p.Add(csp.Script, csp.Self, "www.google.com").
        Add(csp.Style, "sha256-hash").
        AddNonce(csp.Script, nonce).Err()
}
```

Register your preset alongside the built-in ones:

```go
csp.New(func(cfg *csp.Config) {
    cfg.Policy.Presets = []csp.Preset{csp.Basic{}, MyPreset{}}
})
```

For a short preset, use `csp.PresetFunc`:

```go
custom := csp.PresetFunc(func(p *csp.Policy, nonce string) error {
    return p.Add(csp.Img, "images.example.com").Err()
})
```

You may also use the same sources for multiple directives:

```go
p.AddTo([]csp.Directive{csp.Script, csp.Style}, "www.google.com", "analytics.google.com")
p.Add(csp.Script, csp.UnsafeEval, csp.UnsafeInline)
```

There are a few cases where you don't need to specify a value, such as `upgrade-insecure-requests`. Leave off the values:

```go
p.Add(csp.UpgradeInsecureRequests)
```

`csp.None` must be the only value in an add operation. It replaces earlier sources on that directive. Adding later sources replaces `None`. Duplicate sources are removed while preserving their first position.

`Add` returns the builder for chaining. Invalid directives or values set its first error. Always check `Err()` when returning from a preset or `Contents()` before using a standalone policy. A failed builder never serializes partial output. `SetReportURI` and `SetReportTo` replace existing reporting directives.

### Trusted Types

Use `csp.TrustedTypes` to allow specific Trusted Types policy names. Combine it with `csp.RequireTrustedTypesFor` to require Trusted Types for script injection sinks:

```go
p.Add(csp.TrustedTypes, "default", "my-policy", csp.AllowDuplicates)
p.Add(csp.RequireTrustedTypesFor, csp.ScriptKeyword)
```

Policy names are not quoted, even if they look like a hash. Use `csp.None` on its own to disallow policy creation, or `"*"` to allow any policy name.

### Standalone policies

Policy construction does not need a running Laravel application:

```go
func policyContents() (string, error) {
    return new(csp.Policy).Add(csp.Default, csp.Self).Contents()
}
```

Or compose presets and directives using `csp.PolicyConfig.Build(nonce)`. Pass an empty nonce to omit nonce handling. The policy builder is mutable and must not be shared across concurrent requests.
