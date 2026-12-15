#!/bin/sh
# HerdingCats installer (Linux). Builds from source if Go is available,
# otherwise installs a prebuilt ./herdingcats-linux-amd64 next to this script.
set -eu
DEST="${HERDINGCATS_INSTALL_DIR:-$HOME/.local/bin}"
mkdir -p "$DEST"
if command -v go >/dev/null 2>&1; then
  echo "Building HerdingCats with $(go version)..."
  CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$DEST/herdingcats" ./cmd/herdingcats
elif [ -f ./herdingcats-linux-amd64 ]; then
  cp ./herdingcats-linux-amd64 "$DEST/herdingcats"; chmod +x "$DEST/herdingcats"
else
  echo "error: Go not found and no prebuilt herdingcats-linux-amd64 present." >&2
  echo "Install Go to build from source (no release/dist tag published yet), or ask the project owner for a prebuilt binary." >&2
  exit 1
fi
echo "Installed: $DEST/herdingcats"
case ":$PATH:" in *":$DEST:"*) ;; *) echo "Add $DEST to your PATH.";; esac
"$DEST/herdingcats" init
"$DEST/herdingcats" doctor || true
