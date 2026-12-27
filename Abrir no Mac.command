#!/bin/sh
cd "$(dirname "$0")" || exit 1
xattr -dr com.apple.quarantine sistema 2>/dev/null
if [ "$(uname -m)" = "arm64" ]; then P=farol-mac-arm64; else P=farol-mac-intel; fi
chmod +x "sistema/$P" 2>/dev/null
exec "./sistema/$P"
