# VPN Manager

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A Windows desktop application for managing Windows built-in VPN connections (RAS / Settings > VPN profiles) with auto-reconnect functionality. Built with Wails v2, Go, and Svelte 5.

## Features

- **Manage Windows VPN Profiles**: Create, edit, and delete VPN connections directly from the app
- **Multiple Tunnel Types**: Support for Automatic, IKEv2, SSTP, L2TP/IPsec with PSK, and PPTP
- **Authentication Methods**: MSCHAPv2, EAP, PAP, and CHAP
- **Auto-Reconnect**: Per-profile toggle with exponential backoff (2s to 5m)
- **Auto-Start**: Per-profile option to connect when app starts
- **Start on Windows Login**: Adds app to Windows startup programs
- **System Tray**: Minimize to tray, connect/disconnect from tray menu
- **Secure Credential Storage**: Passwords stored in Windows Credential Manager
- **Connection Statistics**: Bytes in/out, uptime, assigned IP, reconnect count
- **Split Tunneling**: Configurable per-profile
- **Dark Theme**: Matches the sibling SSH Tunnel Manager app

## Requirements

### Development
- Go 1.21+
- Node.js 18+ (Node 14 may work but 18+ is recommended for Svelte 5 and Vite 6)
- Wails CLI v2.9.1 (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.1`)

### Runtime
- Windows 10/11 (VPN management uses Windows RAS API and PowerShell)
- No administrator privileges required for per-user VPN connections

## Building

> **IMPORTANT**: Always use `wails build` or the provided build scripts. Do NOT use
> plain `go build` without the correct build tags - this produces a broken binary
> that shows "Wails applications will not build without the correct build tags".

### Install Wails CLI
```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.1
```

### Development Mode
```bash
wails dev
```

### Production Build (Recommended)

**On Windows (native build):**
```powershell
.\scripts\build-windows.ps1
```

**On Linux/macOS (cross-compile):**
```bash
./scripts/build-windows.sh
```

Or manually with Wails CLI:
```bash
wails build -platform windows/amd64 -clean
```

The executable will be in `build/bin/vpnmanager.exe`.

### Cross-Compilation Prerequisites (Linux)

Install MinGW-w64 for Windows cross-compilation:
```bash
# Ubuntu/Debian
sudo apt-get install gcc-mingw-w64-x86-64

# Optional: NSIS for installer
sudo apt-get install nsis
```

### Manual Build (Advanced)

If you cannot use `wails build`, you can build manually with the correct tags:

```bash
# 1. Build frontend first
cd frontend && npm install && npm run build && cd ..

# 2. Build Go binary with required tags
GOOS=windows GOARCH=amd64 CGO_ENABLED=1 \
  CC=x86_64-w64-mingw32-gcc \
  go build -tags "desktop,production" \
  -ldflags "-w -s -H windowsgui" \
  -o build/bin/vpnmanager.exe .
```

### Verifying the Build

The build scripts automatically verify the binary. To manually verify:

```bash
# Check for error strings (should find nothing)
strings build/bin/vpnmanager.exe | grep "will not build without"

# Check PE subsystem (should say "GUI")
file build/bin/vpnmanager.exe
# Expected: PE32+ executable (GUI) x86-64, for MS Windows
```

## Architecture

### Backend (Go)
- `main.go` - Application entry point with Wails configuration
- `app.go` - Main application struct and Wails bindings
- `app_window.go` - Window management (close-to-tray, minimize behavior)
- `tray.go` / `tray_other.go` - System tray (Windows/Linux only)
- `instance_windows.go` - Single-instance guard using Windows mutex
- `internal/config/` - Configuration management (JSON file storage)
- `internal/keychain/` - Windows Credential Manager integration
- `internal/vpn/` - RAS API bindings (RasDial, RasHangUp, etc.) and supervisor
- `internal/stats/` - Connection statistics collector
- `internal/autostart/` - Windows registry (HKCU\...\Run) management

### Frontend (Svelte 5 + Vite)
- `src/App.svelte` - Main application component
- `src/lib/VPNList.svelte` - VPN profile cards with status
- `src/lib/VPNModal.svelte` - Add/edit VPN form with tabs
- `src/lib/SettingsModal.svelte` - App settings
- `src/lib/CloseDialog.svelte` - Close confirmation
- `src/lib/Toasts.svelte` - Toast notifications
- `src/lib/ConfirmDialog.svelte` - Confirmation dialogs
- `src/style.css` - Dark theme CSS variables

## VPN Profile Management

The app uses PowerShell's `Add-VpnConnection` and `Set-VpnConnection` cmdlets for profile management. This approach:

1. **Works without admin privileges** for current-user connections
2. **Integrates with Windows Settings** - profiles appear in Settings > Network > VPN
3. **Supports all Windows VPN types** (IKEv2, SSTP, L2TP, PPTP)
4. **Preserves Windows compatibility** - connections work even if the app is uninstalled

### Connection Lifecycle

1. App calls `RasDial` via rasapi32.dll to initiate connection
2. Polls `RasGetConnectStatus` every 2s to monitor state
3. If disconnected unexpectedly and auto-reconnect is enabled:
   - Wait with exponential backoff (2s, 4s, 8s, ... up to 5m)
   - Retry connection
   - Reset backoff after 30s of stable connection
4. On quit, calls `RasHangUp` for all app-managed connections

## Configuration

Configuration is stored in:
```
%APPDATA%\vpnmanager\vpnmanager.json
```

Credentials are stored in Windows Credential Manager under the target prefix `vpnmanager:`.

## License

MIT
