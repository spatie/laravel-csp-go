# Changelog

## v0.1.0

Initial Go port of spatie/laravel-csp, with all 48 service presets, 29 directives, customizable presets and nonce generation, Laravel middleware, native Vite nonce integration, enforcing and report-only reporting endpoints, and escaped enforcing meta tags.

The documentation follows the PHP README's structure. Invalid header input fails without partial output. Unsupported report-only meta tags and meta-only reporting directives are deliberately not emitted.
