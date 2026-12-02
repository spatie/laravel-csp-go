---
title: Introduction
weight: 1
---

By default, all scripts on a webpage are allowed to send and fetch data to any site they want. This can be a security problem. Imagine one of your JavaScript dependencies sends all keystrokes, including passwords, to a third party website.

It's very easy for someone to hide this malicious behaviour, making it nearly impossible for you to detect it unless you manually read all the JavaScript code on your site.

Setting Content Security Policy headers helps solve this problem. These headers dictate which sites your site is allowed to contact. This package makes it easy for you to set the right headers.

This documentation does not aim to fully explain all the possible usages of CSP and its directives. We highly recommend that you read [Mozilla's documentation on Content Security Policy](https://developer.mozilla.org/en-US/docs/Web/HTTP/CSP) before using this package.

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md).

## About this port

This is the Go port of [spatie/laravel-csp](https://github.com/spatie/laravel-csp), based on PHP commit `b878b5f33160822a39129022f28e274d1d3f0808`. The [Rust port](https://github.com/spatie/laravel-csp-rust) at `533820f5890177b3b329dde47114c454e1d0ff9c` informed nonce handling, input validation, and meta tag restrictions.

The PHP package has no separate `docs/` tree at that revision. These pages follow its README sections and wording, using the same page hierarchy as the Rust documentation.

All 48 service presets and 29 directives are included. Presets are replaceable Go interfaces and the nonce generator is a replaceable function. There are no model or job extension points in the PHP package. The port has no prerequisite Spatie Go module.

## Differences from PHP

- Configure the package in Go through `New` callbacks instead of publishing a PHP config file. Registration does not add middleware automatically.
- Keywords are quoted constants, such as `csp.Self`. Raw strings remain raw. Use variadic sources, `AddTo` for several directives, and an empty argument list for valueless directives.
- Builder errors are sticky. `Err()` or `Contents()` returns the first error and serialization never emits an incomplete policy.
- Header values reject non-ASCII text, control characters, and semicolons. Use ASCII URLs and punycode domain names. Nonces reject characters outside the CSP base64 alphabet. Custom generators must supply at least 16 bytes of cryptographic randomness.
- Nonces use 32 random bytes encoded as base64 and are stored in Laravel's native request context, shared with Vite and views. They are never cached across requests.
- Report-only policies, reporting directives, `sandbox`, and `frame-ancestors` are not emitted in meta tags because browsers do not support them there. Meta tag contents are escaped.
- `LaravelPulse` preserves the PHP preset's source rules for serving compatible dashboard assets. It does not install PHP's Pulse or Livewire in Go. Most applications should not use that preset.
- Register CSP middleware before rendering views. For meta-only pages, use `MetaOnly: true`. Existing enforcing or report-only headers take precedence over global policies. Debug server errors and hot reload bypass headers as in PHP.
