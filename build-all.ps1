# Cross-compile web-admin-scanner into bin/
$ErrorActionPreference = "Stop"
$root = $PSScriptRoot
$bin = Join-Path $root "bin"
New-Item -ItemType Directory -Force -Path $bin | Out-Null

$targets = @(
    @{ GOOS = "windows"; GOARCH = "amd64"; Out = "web-admin-scanner-windows-amd64.exe" },
    @{ GOOS = "windows"; GOARCH = "arm64"; Out = "web-admin-scanner-windows-arm64.exe" },
    @{ GOOS = "linux";   GOARCH = "amd64"; Out = "web-admin-scanner-linux-amd64" },
    @{ GOOS = "linux";   GOARCH = "arm64"; Out = "web-admin-scanner-linux-arm64" },
    @{ GOOS = "darwin";  GOARCH = "amd64"; Out = "web-admin-scanner-darwin-amd64" },
    @{ GOOS = "darwin";  GOARCH = "arm64"; Out = "web-admin-scanner-darwin-arm64" }
)

Push-Location $root
foreach ($t in $targets) {
    $env:GOOS = $t.GOOS
    $env:GOARCH = $t.GOARCH
    $out = Join-Path $bin $t.Out
    Write-Host "Building $($t.GOOS)/$($t.GOARCH) -> $($t.Out)"
    go build -trimpath -ldflags="-s -w" -o $out ./cmd/web-admin-scanner
}
Remove-Item Env:GOOS -ErrorAction SilentlyContinue
Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
Pop-Location
Write-Host "Done. Output: $bin"