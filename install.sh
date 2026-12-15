#!/bin/sh
# HerdingCats 安裝（Linux / macOS）
# 目前還沒有 release：從原始碼組裝（需要 Go）。
# 用法：./install.sh            安裝完直接開瀏覽器介面
#       ./install.sh --no-open  只安裝，不開啟
set -eu
NO_OPEN=0
[ "${1:-}" = "--no-open" ] && NO_OPEN=1
DEST="${HERDINGCATS_INSTALL_DIR:-$HOME/.local/bin}"
mkdir -p "$DEST"
echo "🐱 HerdingCats 安裝中，請稍等…"
if command -v go >/dev/null 2>&1; then
  echo "正在組裝 HerdingCats…"
  CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$DEST/herdingcats" ./cmd/herdingcats
elif [ -f ./herdingcats-linux-amd64 ]; then
  cp ./herdingcats-linux-amd64 "$DEST/herdingcats"; chmod +x "$DEST/herdingcats"
else
  echo "這台電腦還缺少一個免費工具（Go），HerdingCats 需要它來組裝程式。"
  echo "請安裝 Go（https://go.dev/dl/）後再跑一次 ./install.sh，"
  echo "或請同事直接給你組裝好的 herdingcats。"
  exit 1
fi
echo "✅ 安裝完成：$DEST/herdingcats"
case ":$PATH:" in *":$DEST:"*) ;; *) echo "（想在終端機打 herdingcats 的話，把 $DEST 加進 PATH；不用終端機的話不用管）";; esac
# 桌面捷徑（Linux .desktop，雙擊就開瀏覽器介面）
if [ -d "$HOME/Desktop" ]; then
  cat > "$HOME/Desktop/HerdingCats 貓咪團隊.desktop" <<EOF2
[Desktop Entry]
Type=Application
Name=HerdingCats 貓咪團隊
Exec=$DEST/herdingcats open
Terminal=true
Categories=Utility;
EOF2
  chmod +x "$HOME/Desktop/HerdingCats 貓咪團隊.desktop" || true
  echo "✅ 桌面捷徑已建立：HerdingCats 貓咪團隊（雙擊就開）"
fi
"$DEST/herdingcats" init
if [ "$NO_OPEN" = "0" ]; then
  echo "正在開啟瀏覽器介面…用中文打你想請 Bot 幫忙的事就好。"
  nohup "$DEST/herdingcats" open >/dev/null 2>&1 &
else
  echo "之後執行 herdingcats open（或雙擊桌面捷徑）就能開始。"
fi
