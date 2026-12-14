# Building VPN Manager

## Prerequisites

- **Go** 1.21+ (https://go.dev/dl/)
- **Node.js** 18+ with npm (https://nodejs.org/)
- **Wails CLI** v2.9.1 (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.1`)
- **Windows 10/11** (target platform)

## Build Steps

```powershell
# Install frontend dependencies
cd frontend && npm install && cd ..

# Build for Windows
wails build -platform windows/amd64 -clean

# Output: build\bin\vpnmanager.exe
```

Or use the helper script:

```powershell
.\scripts\build-windows.ps1
```

## Development Mode

```powershell
wails dev
```

## Running Tests

```powershell
go test -v ./...
```

## Releasing

Releases are built automatically by GitHub Actions when a version tag is pushed.

```powershell
git tag v0.1.0
git push origin v0.1.0
```

The workflow (`.github/workflows/release.yml`) will:
1. Build `vpnmanager.exe` on `windows-latest`
2. Package it as `vpnmanager-windows-amd64-<version>.zip`
3. Publish a GitHub Release with the zip attached

Tags that contain a hyphen (e.g. `v0.2.0-beta.1`) are published as pre-releases automatically.
