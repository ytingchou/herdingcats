#!/bin/sh
# Cross-compile release artifacts + checksums into dist/
# dist/ is generated output (gitignored) — never edit dist/README.md etc.
# by hand; this script refreshes the copies from the repo root.
set -eu
cd "$(dirname "$0")/.."

# Version truth is internal/core/types.go; an explicit arg must match it
# (a mismatched label on artifacts is how stale binaries ship).
EXPECTED=$(sed -n 's/.*const Version = "\([^"]*\)".*/\1/p' internal/core/types.go | head -n 1)
VERSION="${1:-v$EXPECTED}"
if [ "$VERSION" != "v$EXPECTED" ]; then
  echo "error: version arg $VERSION != types.go v$EXPECTED — bump types.go first or pass v$EXPECTED" >&2
  exit 1
fi

mkdir -p dist
export CGO_ENABLED=0
for target in linux/amd64 linux/arm64 windows/amd64 windows/arm64 darwin/amd64 darwin/arm64; do
  os=${target%/*}; arch=${target#*/}
  out="dist/herdingcats-$os-$arch"
  [ "$os" = windows ] && out="$out.exe"
  echo "building $out"
  GOOS=$os GOARCH=$arch go build -trimpath -ldflags="-s -w" -o "$out" ./cmd/herdingcats
done
cp README.md README.zh-TW.md QUICKSTART.md QUICKSTART.zh-TW.md \
   install.sh install.ps1 start.sh start.bat HerdingCats.desktop dist/
printf '%s\n' "$VERSION" > dist/VERSION.txt
( cd dist && sha256sum herdingcats-* > SHA256SUMS )
echo "Built $VERSION artifacts in dist/ (generated, gitignored — do not edit by hand)"
ls -l dist; cat dist/SHA256SUMS
