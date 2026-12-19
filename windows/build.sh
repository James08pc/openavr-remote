#!/bin/sh
# Compile OpenAVR-Remote.exe pour Windows (depuis Linux, macOS ou Windows avec Go 1.24+)
set -e
cd "$(dirname "$0")/.."
go run github.com/akavel/rsrc@v0.10.2 -ico windows/icon.ico -o windows/rsrc_windows_amd64.syso
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H=windowsgui" -o dist/OpenAVR-Remote.exe ./windows
echo "→ dist/OpenAVR-Remote.exe"
