# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-06-03

### Added

- **Web Admin Scanner** CLI: HTTP GET against ~700 common admin/login paths
- Colored terminal output (200 = found, 403/404/302, other status codes)
- Base URL via `-u` / `--url` or interactive prompt
- Pause before exit (`Press Enter to exit`) for interactive use
- Standard Go layout: `cmd/web-admin-scanner`, `internal/paths`, `internal/scanner`, `internal/ui`
- Pre-built release binaries in `bin/`:
  - Windows: amd64, arm64 (`.exe`)
  - Linux: amd64, arm64
  - macOS (darwin): amd64, arm64
- Cross-compile script: `build-all.ps1`
- MIT License (`LICENSE`) and reference license texts in `licenses/`
- Documentation: `README.md`, Git config (`.gitignore`, `.gitattributes`, `.editorconfig`)

### Notes

- Redirects are not followed (302 reported as-is)
- Request timeout: 15 seconds per path
- **Authorized targets only** — obtain permission before scanning

[1.0.0]: https://github.com/dev2k6/web-admin-scanner/releases/tag/v1.0.0