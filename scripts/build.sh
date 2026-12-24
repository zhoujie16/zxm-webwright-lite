#!/bin/bash
# 编译三平台二进制 + 打 mac 分发包。在仓库根目录执行：bash scripts/build.sh
set -euo pipefail
cd "$(dirname "$0")/.."

# go 不在 PATH 时改成绝对路径，例如 /usr/local/go/bin/go
GO="${GO:-go}"
export CGO_ENABLED=0 GOFLAGS=-mod=mod

mkdir -p dist
( cd server && "$GO" build -trimpath -ldflags '-s -w' -o ../dist/webwright-lite-linux-amd64  ./cmd/server )
( cd server && GOOS=darwin GOARCH=arm64 "$GO" build -trimpath -ldflags '-s -w' -o ../dist/webwright-lite-darwin-arm64 ./cmd/server )
( cd server && GOOS=darwin GOARCH=amd64 "$GO" build -trimpath -ldflags '-s -w' -o ../dist/webwright-lite-darwin-amd64 ./cmd/server )

# skill 自带接口文档与原理页（拷走 skill 目录也能查参数）；references 由 docs 同步，别手改
rm -rf skill/webwright-browser-ops/references
mkdir -p skill/webwright-browser-ops/references
cp -r docs/api skill/webwright-browser-ops/references/api
cp docs/how-it-works.md docs/devel.md skill/webwright-browser-ops/references/

# 组包：README + 配置 + 启动脚本 + 两个 mac 二进制 + 扩展 + skill
PKG=dist/webwright-lite-macos
rm -rf "$PKG" dist/webwright-lite-macos.zip
mkdir -p "$PKG"
cp README.md config.json start.command "$PKG"/
cp dist/webwright-lite-darwin-arm64 dist/webwright-lite-darwin-amd64 "$PKG"/
cp -r extension skill docs server scripts "$PKG"/
( cd dist && zip -qr webwright-lite-macos.zip webwright-lite-macos )

ls -lh dist/webwright-lite-macos.zip
