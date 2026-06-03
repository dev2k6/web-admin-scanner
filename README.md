# Web Admin Scanner

CLI tool to discover common **admin panel** and login paths on a web application by sending HTTP requests against a built-in wordlist (~700 paths).

> **Legal / ethical use only.** Run this tool **only** against systems you own or have **explicit written permission** to test. Unauthorized scanning may violate law and policy.

**Author:** Thai Nguyen ([@dev2k6](https://github.com/dev2k6))

---

## Features

- Large default path list (PHP, ASP, CFM, JS, CGI, WordPress, phpMyAdmin, dashboards, APIs, staging paths, etc.)
- Colored terminal output (200 = found, 403/404/302 and other status codes)
- Optional base URL via flag or interactive prompt
- Pauses at exit (`Press Enter to exit`) so you can read results when double-clicking on Windows
- Pre-built binaries for Windows, Linux, and macOS (amd64 / arm64)

---

## Quick start (pre-built binaries)

Binaries live in [`bin/`](bin/). Pick the file that matches your OS and CPU:

| Binary | Platform |
|--------|----------|
| `web-admin-scanner-windows-amd64.exe` | Windows 64-bit (Intel/AMD) |
| `web-admin-scanner-windows-arm64.exe` | Windows ARM64 |
| `web-admin-scanner-linux-amd64` | Linux 64-bit |
| `web-admin-scanner-linux-arm64` | Linux ARM64 (e.g. Raspberry Pi, cloud ARM) |
| `web-admin-scanner-darwin-amd64` | macOS Intel |
| `web-admin-scanner-darwin-arm64` | macOS Apple Silicon (M1/M2/M3) |

### Windows

```powershell
cd bin
.\web-admin-scanner-windows-amd64.exe -u https://example.com
```

Or run without `-u` to be prompted for the base URL:

```powershell
.\web-admin-scanner-windows-amd64.exe
```

### Linux / macOS

```bash
cd bin
chmod +x web-admin-scanner-linux-amd64   # or darwin-arm64, etc.
./web-admin-scanner-linux-amd64 -u https://example.com
```

**Base URL** should be the site root (scheme + host, optional port), e.g. `https://target.example.com` — trailing slashes are trimmed automatically.

---

## Usage

```
  WEB ADMIN SCANNER  ·  ~700 paths
  Authorized targets only.

  Usage:
    -u https://example.com     pass base URL
    (no flags)                  prompt for base URL
```

| Flag | Description |
|------|-------------|
| `-u`, `--url` | Base URL to scan (if omitted, you are prompted) |

**Response labels**

| HTTP status | Output |
|-------------|--------|
| 200 | **found!** (highlighted) |
| 403 | Forbidden |
| 404 | Not Found |
| 302 | Redirecting |
| Other | Status code shown |

Redirects are **not** followed (302 is reported as-is).

---

## Build from source

**Requirements:** [Go](https://go.dev/) 1.21+

```bash
git clone https://github.com/dev2k6/web-admin-scanner.git
cd web-admin-scanner
go build -o web-admin-scanner ./cmd/web-admin-scanner
```

*(Replace the clone URL with your repository if different.)*

### Rebuild all platforms into `bin/`

On Windows (PowerShell):

```powershell
.\build-all.ps1
```

This produces the six binaries listed in the table above under `bin/`.

Manual cross-compile example (Linux amd64 from any host):

```bash
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/web-admin-scanner-linux-amd64 ./cmd/web-admin-scanner
```

---

## Project layout

```
web-admin-scanner/
├── bin/                          # release binaries (committed)
├── cmd/web-admin-scanner/         # main entrypoint
├── internal/
│   ├── paths/                    # path wordlist
│   ├── scanner/                  # HTTP scan logic
│   └── ui/                       # banner, colors, exit prompt
├── build-all.ps1                 # cross-compile script
├── go.mod
└── README.md
```

---

## Customizing paths

Edit [`internal/paths/paths.go`](internal/paths/paths.go) (`var Paths = []string{ ... }`), then rebuild.

---

## Disclaimer

This software is provided for **education and authorized security testing** only. The author is not responsible for misuse. Always obtain permission before scanning any target.

---

## License

This project is licensed under the **MIT License** — see [`LICENSE`](LICENSE).

Full texts of common licenses (MIT, Apache-2.0, BSD-2/3-Clause, ISC, GPL-3.0-only, Unlicense, CC0-1.0) are in [`licenses/`](licenses/) — see [`licenses/README.md`](licenses/README.md).