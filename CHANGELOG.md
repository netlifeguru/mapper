# Changelog

All notable changes to this project will be documented in this file.

This project follows:

- [Semantic Versioning](https://semver.org/)
- [Keep a Changelog](https://keepachangelog.com/)

---

## [0.1.0] - 2026-05-23

### Added

- Initial public release
- Fast SQL row-to-struct mapping for Go applications
- Database-agnostic row scanning through the `mapper.Rows` interface
- Struct mapping with `db` tags, `json` tags, exported field names, and snake_case fallback
- Map scanning support for dynamic row handling
- Custom row mapping through the `ScanMapper` interface
- Nullable-style value support for structs with fields such as `String`, `Time`, `Bool`, `Int64`, `Float64`, and `Valid`
- Pointer field assignment support
- JSON field assignment support for slices and maps
- Typed row helper methods for common value conversions
- Cached scan plans for repeated struct scanning
- Reusable internal scan workspaces to reduce allocation overhead
- Standard library based implementation
- Documentation links for NetLife Guru docs and pkg.go.dev

### Notes

- This is the first public `v0` release.
- The API may still change before `v1.0.0`.