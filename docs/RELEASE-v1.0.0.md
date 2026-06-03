# v1.0.0 — Initial release

**Release date:** 2026-06-03

First stable release of **Web Admin Scanner**: a small Go CLI to discover common admin panel and login paths on web applications.

## Highlights

- ~700 built-in paths (PHP, ASP, WordPress, phpMyAdmin, dashboards, APIs, staging paths, and more)
- Simple usage: `web-admin-scanner -u https://example.com` or run without flags to enter the base URL
- **Six pre-built binaries** — no Go toolchain required to run

## Downloads

Pick the binary for your platform from the **Assets** section of this release (or use files from the `bin/` folder in the repository):

| Asset | Platform |
|-------|----------|
| `web-admin-scanner-windows-amd64.exe` | Windows 64-bit |
| `web-admin-scanner-windows-arm64.exe` | Windows ARM64 |
| `web-admin-scanner-linux-amd64` | Linux 64-bit |
| `web-admin-scanner-linux-arm64` | Linux ARM64 |
| `web-admin-scanner-darwin-amd64` | macOS Intel |
| `web-admin-scanner-darwin-arm64` | macOS Apple Silicon |

On Linux/macOS: `chmod +x <binary>` then run.

## Quick start

```bash
./web-admin-scanner-linux-amd64 -u https://your-authorized-target.example
```

Windows:

```powershell
.\web-admin-scanner-windows-amd64.exe -u https://your-authorized-target.example
```

## Legal

Use only on systems you **own** or have **explicit written permission** to test. See [README](../README.md).

## Full changelog

See [CHANGELOG.md](../CHANGELOG.md).