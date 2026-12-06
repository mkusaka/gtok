# Changelog

All notable changes to gtok. Add entries under **Unreleased**;
`scripts/release.sh` turns that section into the next version's release notes.

## [Unreleased]

## [v0.0.4] - 2026-12-06

### Fixed

- v0.0.3 release was blocked by a lint failure in the new process ancestry code;
  this release ships `invocation.parents`.

## [v0.0.3] - 2026-12-06

### Added

- JSONL logs record `invocation.parents`, the best-effort calling process chain
  (`pid`, `name`, executable `path`), so you can tell which tool or agent ran git.

## [v0.0.2] - 2026-11-15

### Changed

- Renamed the project from gthok to gtok: binary, Go module path, `.gtok.yaml`
  config files, `GTOK_*` environment variables and release asset names.

## [v0.0.1] - 2026-11-09

### Added

- Initial gthok 0.0.1: a transparent Git wrapper that normalizes Git operations
  before applying declarative policy and trusted pre/post hooks.
- Management commands for normalization, explanation, hooks, configuration,
  shims, diagnostics, and offline documentation.
- Linux and macOS releases for amd64 and arm64, SHA-256 checksums, build
  provenance, Linux deb/rpm packages, a Homebrew formula, and a GitHub Action.
- Installable through mise's GitHub backend: `mise use github:mkusaka/gthok`.

### Documentation and contracts

- Replaced inherited documentation and examples with Git operation, matcher,
  trust, hook, transform, delegate and local-resolution guidance.
- Listed every registered Git action with example routes/scopes; added public
  Draft 2020-12 schemas and checked-in regeneration checks.
- Added tested protected-force-push, history-audit and commit-trailer examples.
- Recognized fetch-pack hand options, safe reflog display options and bisect
  start/terms options while preserving arbitrary bisect-run child arguments.

[Unreleased]: https://github.com/mkusaka/gtok/compare/v0.0.4...HEAD
[v0.0.4]: https://github.com/mkusaka/gtok/compare/v0.0.3...v0.0.4
[v0.0.3]: https://github.com/mkusaka/gtok/compare/v0.0.2...v0.0.3
[v0.0.2]: https://github.com/mkusaka/gtok/compare/v0.0.1...v0.0.2
[v0.0.1]: https://github.com/mkusaka/gtok/releases/tag/v0.0.1
