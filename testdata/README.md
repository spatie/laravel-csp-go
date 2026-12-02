# PHP preset fixtures

The 48 files in `presets/` come from the PHP package's committed Pest snapshots at spatie/laravel-csp commit `b878b5f33160822a39129022f28e274d1d3f0808`, in `tests/.pest/snapshots/PresetTest/`. The only transformation replaces snapshot newlines with CSP directive separators.

The Go presets were translated from PHP source separately from these expected values. `TestPresetsMatchPHPFixtures` checks source order and allowlists with nonces disabled. The PHP source and fixtures are covered by the MIT license in this repository.
