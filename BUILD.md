# Building VPN Manager

## Prerequisites

- **Go** 1.21+ (https://go.dev/dl/)
- **Node.js** 18+ with npm (https://nodejs.org/)
- **Wails CLI** v2.9.1 (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.1`)
- **Windows 10/11** (target platform)

## Build Steps

```bash
# Install frontend dependencies
cd frontend && npm install && cd ..

# Build for Windows
wails build -platform windows/amd64

# Output: build/bin/vpnmanager.exe
```

## Development Mode

```bash
wails dev
```

## Running Tests

```bash
go test -v ./...
```

## Restoring Git History

If you received this as a source archive with `vpnmanager.bundle`:

```bash
git clone vpnmanager.bundle vpn-manager
cd vpn-manager
```

This restores the full commit history from the bundle.
