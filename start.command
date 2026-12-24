#!/bin/bash
# 双击启动 webwright-lite（macOS）。会按本机芯片自动挑 arm64 / amd64 的二进制。
# 想在前台看日志就把这个窗口留着；关了窗口服务就停。
cd "$(dirname "$0")" || exit 1

if [ "$(uname -m)" = "arm64" ]; then
  BIN=./webwright-lite-darwin-arm64
else
  BIN=./webwright-lite-darwin-amd64
fi

chmod +x "$BIN" 2>/dev/null
xattr -dr com.apple.quarantine "$BIN" 2>/dev/null

echo "启动 $BIN ..."
exec "$BIN" -config config.json
