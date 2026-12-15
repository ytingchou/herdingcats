#!/bin/sh
# HerdingCats 一鍵啟動（Linux / macOS）
# 雙擊 HerdingCats.desktop，或在終端機跑 sh start.sh（不需要執行權限）。
# 有現成 binary 就直接開；有 Go 就組裝一次；缺 Go 會先用中文問你要不要安裝。
set -u
cd "$(dirname "$0")" || exit 1
chmod +x ./start.sh ./install.sh 2>/dev/null || true
echo ""
echo "  🐱 HerdingCats 貓咪團隊"
echo "  正在準備你的 AI Bot 團隊，請稍等一下…"
echo ""

# 架構偵測（prebuilt binary 檔名用）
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

pause_close() {
  # 從檔案總管雙擊開啟時，視窗不要直接消失
  if [ -t 0 ]; then printf "  按 Enter 關閉…"; read -r _ || true; fi
}

if [ -x ./herdingcats ]; then
  exec ./herdingcats open "$@"
fi
if [ -f "$PREBUILT" ]; then
  cp "$PREBUILT" ./herdingcats && chmod +x ./herdingcats
  exec ./herdingcats open "$@"
fi

build_and_run() {
  echo "  正在組裝 HerdingCats（只需要做一次）…"
  if CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ./herdingcats ./cmd/herdingcats; then
    echo "  組裝完成！正在開啟瀏覽器介面…"
    exec ./herdingcats open "$@"
  fi
  echo "  組裝失敗了。請確認這是完整的 HerdingCats 資料夾（裡面要有 cmd 資料夾），"
  echo "  或把上面訊息截圖給提供這個資料夾的同事看。"
  pause_close
  exit 1
}

if command -v go >/dev/null 2>&1; then
  build_and_run "$@"
fi

# 缺 Go：偵測套件管理員，先說明、問過你，才安裝（絕不默默 sudo）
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

echo "  這台電腦還缺少一個免費工具（Go），HerdingCats 需要它來組裝程式。"
echo "  只需要安裝一次，之後雙擊就能直接開。"
if [ -n "$PKG" ]; then
  echo "  偵測到套件管理員：$PKG"
  echo "  將執行：$PKG_CMD"
  printf "  要現在安裝嗎？(Y/n) "
  read -r ANSWER || ANSWER=n
  case "$ANSWER" in
    n|N|no|NO) : ;;
    *)
      echo "  安裝中，請稍等（可能需要輸入你的密碼）…"
      if eval "$PKG_CMD" && command -v go >/dev/null 2>&1; then
        build_and_run "$@"
      fi
      echo "  自動安裝沒有成功，沒關係，照下面步驟做就好。"
      ;;
  esac
fi
echo "  1. 安裝 Go（免費）：https://go.dev/dl/ （選 $OS-$ARCH 版）"
echo "  2. 或請同事直接給你組裝好的 herdingcats（$OS-$ARCH），放在這個資料夾裡"
echo "  3. 好了之後，再雙擊 HerdingCats.desktop 或執行 sh start.sh 就好"
pause_close
exit 1
