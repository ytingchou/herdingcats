#!/bin/sh
# Cross-compile release artifacts + checksums into dist/
set -eu
VERSION="${1:-v0.4.0}"
mkdir -p dist
export CGO_ENABLED=0
GOOS=linux  GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/herdingcats-linux-amd64 ./cmd/herdingcats
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/herdingcats-windows-amd64.exe ./cmd/herdingcats
cp README.md install.sh install.ps1 dist/
( cd dist && sha256sum herdingcats-linux-amd64 herdingcats-windows-amd64.exe > SHA256SUMS )
echo "Built $VERSION artifacts in dist/"; ls -l dist; cat dist/SHA256SUMS
