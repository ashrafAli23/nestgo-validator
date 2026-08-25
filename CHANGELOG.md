# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.1] - 2026-08-25

### Changed

- Upgraded dependencies to latest stable; Go directive 1.25.14
  - `go` directive: `1.23.0` → `1.25.14`
  - `github.com/go-playground/validator/v10`: `v10.26.0` → `v10.30.3`
  - `github.com/gabriel-vasile/mimetype`: `v1.4.8` → `v1.4.15`
  - `github.com/leodido/go-urn`: `v1.4.0` → `v1.5.0`
  - `golang.org/x/crypto`: `v0.33.0` → `v0.55.0`
  - `golang.org/x/sys`: `v0.30.0` → `v0.47.0`
  - `golang.org/x/text`: `v0.22.0` → `v0.41.0`
  - `golang.org/x/net` dropped as a dependency (no longer pulled in transitively by `go-playground/validator/v10`)

---
