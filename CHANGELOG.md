# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- State file storage under `$XDG_STATE_HOME/dotman/<repo-hash>/state.yaml` with one-time migration from `<dotfiles>/state.yaml`.
- `--ignore-state` flag for `install` to override corrupted state file errors.
- Exclusive file locking and unique temporary files for state persistence.
- `--version` flag to report build version.
- GoReleaser configuration and tag-triggered release workflow.
- `govulncheck` and pinned tool versions in CI.

### Changed
- Re-enabled `errcheck` in `.golangci.yml` and fixed unchecked error returns.
- Batched state file writes during installation instead of saving per operation.
- Cleaned up stale state entries during `uninstall` when target files no longer exist.
- Validated configuration before differential apply so failed installs leave existing links intact.
- Switched `ignores` matching to glob patterns and preserved template file permissions with atomic writes.

### Removed
- Dead code including the duplicate `pkg/module/validation` package and unused helpers.
