---
title: Using inline scripts and styles
weight: 5
---

When using CSP you must specifically allow the use of inline scripts or styles. The recommended way of doing that with this package is to use a nonce. A nonce is a number that is unique per request. The nonce must be specified in the CSP headers and in an attribute on the HTML tag. This way an attacker has no way of injecting malicious scripts or styles without knowing the nonce.

First add the nonce to the right directives in your policy. `Basic` already does this:

```go
func (MyPreset) Configure(p *csp.Policy, nonce string) error {
    return p.Add(csp.Script, csp.Self).
        Add(csp.Style, csp.Self).
        AddNonce(csp.Script, nonce).
        AddNonce(csp.Style, nonce).Err()
}
```

Next add the nonce to style and script tags in Laravel's Go HTML templates:

```html
<style nonce="{{cspNonce}}">
    /* Your inline styles */
</style>
<script nonce="{{cspNonce}}">
    // Your inline script
</script>
```

To retrieve the nonce in a handler or pass it to another library, use `csp.Nonce(r)`. The middleware initializes it before the handler and view render. The nonce is generated once per request, shared between nested CSP middleware, and never stored on a global service.

There are other options for inline styles and scripts. Take a look at the [CSP docs on Mozilla's developer site](https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Content-Security-Policy/script-src) to learn more.

### Integration with Vite

The middleware stores its nonce through Laravel Go's native `vite.WithCSPNonce`. The framework's `{{vite ...}}`, `{{viteReactRefresh}}`, and `{{cspNonce}}` helpers all read the same value.

If earlier middleware has already attached a native Vite nonce, CSP reuses it rather than generating another. Invalid nonce characters fail the request.

Replace the default generator when you need custom behavior:

```go
csp.New(func(cfg *csp.Config) {
    cfg.NonceGenerator = func(ctx context.Context) (string, error) {
        return csp.RandomNonce(ctx)
    }
})
```

The generated nonce should be a **base64 value** derived from at least **16 bytes of secure random data**. Never use a fixed nonce outside tests. The default generator uses 32 random bytes. For more details, see the [W3C CSP specification](https://www.w3.org/TR/CSP3/#grammardef-base64-value).

Set `cfg.NonceEnabled = false` or `CSP_NONCE_ENABLED=false` to disable automatic nonce generation and attachment. This can be useful when you need `unsafe-inline` and cannot add nonces, but it makes your policy less secure. Disabling nonces does not add `unsafe-inline` automatically.

Do not cache rendered pages containing a nonce independently of their matching headers. Cached HTML with a newly generated header nonce will not run its inline scripts.
