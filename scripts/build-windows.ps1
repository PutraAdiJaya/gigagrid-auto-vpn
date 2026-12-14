# Build VPN Manager for Windows (native build on Windows)
#
# Prerequisites:
#   - Go 1.21+ (https://go.dev/dl/)
#   - Wails CLI v2.9.1 (go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.1)
#   - Node.js 18+ (https://nodejs.org/)
#   - WebView2 Runtime (usually pre-installed on Windows 10/11)
#
# Usage:
#   .\scripts\build-windows.ps1          # Build production .exe
#   .\scripts\build-windows.ps1 -NSIS    # Build with NSIS installer

param(
    [switch]$NSIS,
    [switch]$Clean
)

$ErrorActionPreference = "Stop"

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$ProjectDir = Split-Path -Parent $ScriptDir
$BuildDir = Join-Path $ProjectDir "build\bin"

Set-Location $ProjectDir

Write-Host "=== VPN Manager Windows Build ===" -ForegroundColor Cyan
Write-Host ""

# Check prerequisites
try {
    $wailsVersion = wails version 2>$null
    Write-Host "Wails CLI: $wailsVersion" -ForegroundColor Green
} catch {
    Write-Host "ERROR: Wails CLI not found. Install with:" -ForegroundColor Red
    Write-Host "  go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.1"
    exit 1
}

try {
    $goVersion = go version 2>$null
    Write-Host "Go: $goVersion" -ForegroundColor Green
} catch {
    Write-Host "ERROR: Go not found. Download from https://go.dev/dl/" -ForegroundColor Red
    exit 1
}

try {
    $nodeVersion = node --version 2>$null
    Write-Host "Node.js: $nodeVersion" -ForegroundColor Green
} catch {
    Write-Host "ERROR: Node.js not found. Download from https://nodejs.org/" -ForegroundColor Red
    exit 1
}

# Verify wails.json exists
if (-not (Test-Path "wails.json")) {
    Write-Host "ERROR: wails.json not found. Run from project root." -ForegroundColor Red
    exit 1
}

# Clean previous build if requested
if ($Clean -and (Test-Path $BuildDir)) {
    Write-Host "Cleaning previous build..."
    Remove-Item -Recurse -Force $BuildDir
}

# Build with Wails CLI
Write-Host "Building Windows executable..." -ForegroundColor Yellow
if ($NSIS) {
    wails build -platform windows/amd64 -clean -nsis
} else {
    wails build -platform windows/amd64 -clean
}

if ($LASTEXITCODE -ne 0) {
    Write-Host "ERROR: Build failed" -ForegroundColor Red
    exit 1
}

# Verify the build
$ExePath = Join-Path $BuildDir "vpnmanager.exe"
if (-not (Test-Path $ExePath)) {
    Write-Host "ERROR: Build failed - vpnmanager.exe not found" -ForegroundColor Red
    exit 1
}

# Check for the error message that indicates missing build tags
$content = Get-Content $ExePath -Raw -Encoding Byte
$stringContent = [System.Text.Encoding]::ASCII.GetString($content)
if ($stringContent -match "will not build without the correct build tags") {
    Write-Host "ERROR: Binary contains Wails build tag error message!" -ForegroundColor Red
    Write-Host "       The build did not use correct tags. This is a build system bug."
    exit 1
}

# Show result
Write-Host ""
Write-Host "=== Build Successful ===" -ForegroundColor Green
Write-Host "Output: $ExePath"
$fileInfo = Get-Item $ExePath
Write-Host "Size: $([math]::Round($fileInfo.Length / 1MB, 2)) MB"
Write-Host ""
Write-Host "To create a zip artifact:"
Write-Host "  Compress-Archive -Path '$ExePath' -DestinationPath 'vpnmanager-windows-amd64.zip'"
