# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-12-19

### Changed
- The client targets the stable pkg.go.dev `v1` API (`https://pkg.go.dev/v1`).
  The `v1beta` paths now only redirect there.
- **Breaking:** removed `PackageInfo.CommitTime` and `SearchResult.Name`. The
  `v1` API no longer returns them, so they were always empty.

### Added
- `ModuleInfo.Deprecated`, `DeprecationReason`, `Retracted` and
  `RetractionReason`.
- `SearchResult.ImportedByCounts`: how many packages and modules import each
  result.

### Fixed
- `Package` dropped the documentation, imports and licenses it asked for with
  `PackageOptions.Doc`, `Imports` and `Licenses`. They are now returned in
  `PackageInfo.Docs`, `Imports` and `Licenses`.

## [0.2.0] - 2026-12-13

### Changed
- Minimum Go version raised from 1.23 to 1.26, the oldest Go release still
  supported upstream.
- Requests are built through one shared helper and iterators through one
  generic pager, removing duplicated code across endpoints. Requests now carry
  the caller's context from creation (`http.NewRequestWithContext`).

### Fixed
- `…Iter` sequences can be ranged over more than once. Previously a second
  `range` resumed from the last page token instead of starting from the first
  page.

## [0.1.0] - 2026-06-25

Initial release. A Go client for the pkg.go.dev `v1beta` API.

### Added
- `Client` with functional options (`WithHTTPClient`, `WithBaseURL`).
- Single-resource lookups: `Package`, `Module`.
- Paginated endpoints with both page-by-page methods and Go 1.23 `iter.Seq2`
  iterators: `Versions`/`VersionsIter`, `ModulePackages`/`ModulePackagesIter`,
  `Search`/`SearchIter`, `Symbols`/`SymbolsIter`, `ImportedBy`/`ImportedByIter`.
- `Vulnerabilities` lookup.
- Typed errors: `APIError`, `ErrAmbiguousPath`, `ErrRateLimit`.
- `RateLimit` parsing from response headers.
- `mock` package providing a test double for consumer tests.
- Integration tests behind the `integration` build tag and the
  `PKGSITE_INTEGRATION` environment variable.

[1.0.0]: https://github.com/pouya1364/pkgsite/compare/v0.2.0...v1.0.0
[0.2.0]: https://github.com/pouya1364/pkgsite/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/pouya1364/pkgsite/releases/tag/v0.1.0
