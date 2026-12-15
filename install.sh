#!/bin/sh
# HerdingCats 安裝（Linux / macOS）
# 目前還沒有 release：從原始碼組裝（需要 Go；缺 Go 會先問你要不要安裝）。
# 用法：sh install.sh            安裝完直接開瀏覽器介面（不用執行權限）
#       sh install.sh --no-open  只安裝，不開啟
set -eu
cd "$(dirname "$0")"
chmod +x ./start.sh ./install.sh 2>/dev/null || true
NO_OPEN=0
[ "${1:-}" = "--no-open" ] && NO_OPEN=1
DEST="${HERDINGCATS_INSTALL_DIR:-$HOME/.local/bin}"
mkdir -p "$DEST"
echo "🐱 HerdingCats 安裝中，請稍等…"

case "$(uname -m)" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) ARCH="$(uname -m)" ;;
esac
case "$(uname -s)" in
  Darwin) OS=darwin ;;
  *) OS=linux ;;
esac
PREBUILT="./herdingcats-$OS-$ARCH"
# 原始碼宣告的版本（types.go 是唯一真相）
EXPECTED=""
if [ -f internal/core/types.go ]; then
  EXPECTED=$(sed -n 's/.*const Version = "\([^"]*\)".*/\1/p' internal/core/types.go | head -n 1)
fi
binary_version() {
  [ -x "$1" ] || return 0
  "$1" version 2>/dev/null | sed -n 's/^herdingcats \([^ ]*\) (\([^)]*\),.*/\1 \2/p'
}

install_go() {
  # 偵測套件管理員，先說明、問過你，才安裝（絕不默默 sudo）
  PKG=""; PKG_CMD=""
  if command -v apt-get >/dev/null 2>&1; then
    PKG="apt-get"; PKG_CMD="sudo apt-get update && sudo apt-get install -y golang-go"
  elif command -v dnf >/dev/null 2>&1; then
    PKG="dnf"; PKG_CMD="sudo dnf install -y golang"
  elif command -v pacman >/dev/null 2>&1; then
    PKG="pacman"; PKG_CMD="sudo pacman -S --noconfirm go"
  elif command -v zypper >/dev/null 2>&1; then
    PKG="zypper"; PKG_CMD="sudo zypper install -y go"
  elif command -v brew >/dev/null 2>&1; then
    PKG="brew"; PKG_CMD="brew install go"
  fi
  echo "這台電腦還缺少一個免費工具（Go），HerdingCats 需要它來組裝程式，只需要安裝一次。"
  if [ -z "$PKG" ]; then
    return 1
  fi
  echo "偵測到套件管理員：$PKG"
  echo "將執行：$PKG_CMD"
  printf "要現在安裝嗎？(Y/n) "
  read -r ANSWER || ANSWER=n
  case "$ANSWER" in
    n|N|no|NO) return 1 ;;
  esac
  echo "安裝中，請稍等（可能需要輸入你的密碼）…"
  eval "$PKG_CMD"
}

if ! command -v go >/dev/null 2>&1 && { [ ! -f "$PREBUILT" ] || [ -d cmd/herdingcats ]; }; then
  install_go || true
fi
if [ -d cmd/herdingcats ] && command -v go >/dev/null 2>&1; then
  # 有原始碼就從原始碼組裝（增量快取），保證裝的是這份原始碼的版本，
  # 不會裝到舊 binary。先組到暫存檔，成功才換掉舊的。
  echo "正在組裝 HerdingCats…"
  CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$DEST/herdingcats.new" ./cmd/herdingcats
  mv -f "$DEST/herdingcats.new" "$DEST/herdingcats"
elif [ -f "$PREBUILT" ]; then
  # 只用架構相符的 prebuilt（檔名含 $OS-$ARCH）；版本不符先警告。
  chmod +x "$PREBUILT" 2>/dev/null || true
  BV=$(binary_version "$PREBUILT")
  if [ -n "$EXPECTED" ] && [ "${BV%% *}" != "$EXPECTED" ]; then
    echo "⚠️ prebuilt 版本（${BV:-未知}）和原始碼（$EXPECTED $OS/$ARCH）不符；沒有 Go 可重組，先照裝，建議請同事給新版或安裝 Go 後重跑。"
  fi
  cp "$PREBUILT" "$DEST/herdingcats"
else
  echo "還沒安裝 Go，所以現在裝不起來，沒關係："
  echo "1. 安裝 Go（免費）：https://go.dev/dl/ （選 $OS-$ARCH 版）"
  echo "2. 或請同事直接給你組裝好的 herdingcats（$OS-$ARCH）"
  echo "3. 好了之後，再執行 sh install.sh 就好"
  exit 1
fi
chmod +x "$DEST/herdingcats"
echo "✅ 安裝完成：$DEST/herdingcats（$(binary_version "$DEST/herdingcats")）"
case ":$PATH:" in *":$DEST:"*) ;; *) echo "（想在終端機打 herdingcats 的話，把 $DEST 加進 PATH；不用終端機的話不用管）";; esac

# 桌面捷徑（Linux .desktop，雙擊就開瀏覽器介面）
# 同時放進應用程式選單與桌面（桌面資料夾存在時）
write_desktop() {
  mkdir -p "$(dirname "$1")"
  cat > "$1" <<EOF2
[Desktop Entry]
Type=Application
Name=HerdingCats 貓咪團隊
Name[en]=HerdingCats
Comment=你的 AI Bot 團隊（在瀏覽器開啟）
Exec="$DEST/herdingcats" open
Terminal=true
Categories=Utility;
EOF2
  chmod +x "$1" || true
}
if [ "$OS" = "linux" ]; then
  write_desktop "$HOME/.local/share/applications/herdingcats.desktop"
  echo "✅ 應用程式捷徑已建立（搜尋 HerdingCats 就找得到）"
  if [ -d "$HOME/Desktop" ]; then
    write_desktop "$HOME/Desktop/HerdingCats 貓咪團隊.desktop"
    echo "✅ 桌面捷徑已建立：HerdingCats 貓咪團隊（雙擊就開；若檔案總管問，選「允許啟動 / Allow Launching」）"
  fi
fi
"$DEST/herdingcats" init
if [ "$NO_OPEN" = "0" ]; then
  echo "正在開啟瀏覽器介面…用中文打你想請 Bot 幫忙的事就好。"
  echo "（若瀏覽器沒有自動打開，視窗會印出連結，複製貼到瀏覽器就好）"
  nohup "$DEST/herdingcats" open >"$HOME/.herdingcats-open.log" 2>&1 &
else
  echo "之後雙擊桌面「HerdingCats 貓咪團隊」或執行 herdingcats open 就能開始。"
fi
