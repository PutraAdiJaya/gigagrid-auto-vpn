#!/bin/bash
# Build VPN Manager for Windows (cross-compilation from Linux/macOS)
#
# Prerequisites:
#   - Go 1.21+
#   - Wails CLI v2.9.1 (go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.1)
#   - Node.js 18+
#   - MinGW-w64 (Linux: apt install gcc-mingw-w64-x86-64)
#   - NSIS (optional, for installer: apt install nsis)
#
# Usage:
#   ./scripts/build-windows.sh          # Build production .exe
#   ./scripts/build-windows.sh --nsis   # Build with NSIS installer

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
BUILD_DIR="$PROJECT_DIR/build/bin"

cd "$PROJECT_DIR"

echo "=== VPN Manager Windows Build ==="
echo ""

# Check prerequisites
command -v wails >/dev/null 2>&1 || {
    echo "ERROR: Wails CLI not found. Install with:"
    echo "  go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.1"
    exit 1
}

command -v x86_64-w64-mingw32-gcc >/dev/null 2>&1 || {
    echo "WARNING: MinGW not found. CGO features may not work."
    echo "  Install on Ubuntu: sudo apt install gcc-mingw-w64-x86-64"
}

# Verify wails.json exists
if [ ! -f "wails.json" ]; then
    echo "ERROR: wails.json not found. Run from project root."
    exit 1
fi

# Clean previous build
echo "Cleaning previous build..."
rm -rf "$BUILD_DIR"

# Build with Wails CLI
echo "Building Windows executable..."
if [ "$1" = "--nsis" ]; then
    wails build -platform windows/amd64 -clean -nsis
else
    wails build -platform windows/amd64 -clean
fi

# Verify the build
EXE_PATH="$BUILD_DIR/vpnmanager.exe"
if [ ! -f "$EXE_PATH" ]; then
    echo "ERROR: Build failed - vpnmanager.exe not found"
    exit 1
fi

# Check for the error message that indicates missing build tags
if strings "$EXE_PATH" | grep -q "will not build without the correct build tags"; then
    echo "ERROR: Binary contains Wails build tag error message!"
    echo "       The build did not use correct tags. This is a build system bug."
    exit 1
fi

# Check PE subsystem
PE_TYPE=$(file "$EXE_PATH")
if echo "$PE_TYPE" | grep -q "PE32+ executable (GUI)"; then
    echo "✓ Binary is GUI subsystem (no console window)"
else
    echo "WARNING: Binary may not be GUI subsystem: $PE_TYPE"
fi

# Show result
echo ""
echo "=== Build Successful ==="
echo "Output: $EXE_PATH"
echo "Size: $(du -h "$EXE_PATH" | cut -f1)"
echo ""
echo "To create a zip artifact:"
echo "  zip -j vpnmanager-windows-amd64.zip $EXE_PATH"
