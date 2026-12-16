#!/bin/sh
# HerdingCats 一鍵啟動（Linux / macOS）
# 雙擊 HerdingCats.desktop，或在終端機跑 sh start.sh（不需要執行權限）。
#
# 更新規則（重要）：sync 新版原始碼後，舊 binary 不能繼續用。
# 有 Go + 原始碼時每次都跑 `go build`（增量快取，沒改就很快；
# 原始碼比 binary 新、或版本不符時自動重組）。沒 Go 時只用
# 架構相符的 prebuilt，並檢查版本；不符會明說，不默默跑舊版。
set -u
cd "$(dirname "$0")" || exit 1
chmod +x ./start.sh ./install.sh 2>/dev/null || true
echo ""
echo "  🐱 HerdingCats 貓咪團隊"
echo "  正在準備你的 AI Bot 團隊，請稍等一下…"
echo ""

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

# 原始碼宣告的版本（types.go 是唯一真相；沒有原始碼時退回 release-version）
EXPECTED=""
if [ -f internal/core/types.go ]; then
  EXPECTED=$(sed -n 's/.*const Version = "\([^"]*\)".*/\1/p' internal/core/types.go | head -n 1)
fi
if [ -z "$EXPECTED" ] && [ -f .github/release-version ]; then
  EXPECTED=$(sed 's/^v//' .github/release-version | head -n 1)
fi

# binary_version <path> -> "0.9.0 linux/amd64"（跑不起來或格式不符印空）
binary_version() {
  [ -x "$1" ] || return 0
  "$1" version 2>/dev/null | sed -n 's/^herdingcats \([^ ]*\) (\([^)]*\),.*/\1 \2/p'
}
# version_ok <path>：版本與 OS/架構都相符才算可用
version_ok() {
  bv=$(binary_version "$1")
  [ -n "$bv" ] || return 1
  [ "${bv##* }" = "$OS/$ARCH" ] || return 1
  [ -z "$EXPECTED" ] || [ "${bv%% *}" = "$EXPECTED" ]
}
source_newer() { # $1=binary；原始碼（.go / go.mod / 內嵌 templates）比它新？
  [ -f "$1" ] || return 0
  [ -n "$(find cmd internal templates go.mod -newer "$1" -print 2>/dev/null | head -n 1)" ]
}

pause_close() {
  if [ -t 0 ]; then printf "  按 Enter 關閉…"; read -r _ || true; fi
}
run() {
  # Auto-healing watchdog: relaunch on crash with backoff (2,5,10,20,30s),
  # give up after 5 consecutive crashes so a real bug surfaces honestly.
  # Clean exit (Ctrl+C / close) does not relaunch. HERDINGCATS_NO_WATCHDOG=1 disables.
  if [ "${HERDINGCATS_NO_WATCHDOG:-}" = "1" ]; then exec ./herdingcats open "$@"; fi
  fails=0
  while :; do
    started=$(date +%s)
    ./herdingcats open "$@"; code=$?
    [ "$code" = "0" ] && exit 0
    # Ran >60s then crashed: reset counter (transient, not a crash loop)
    [ $(( $(date +%s) - started )) -gt 60 ] && fails=0
    fails=$((fails+1))
    if [ "$fails" -ge 5 ]; then
      echo "  ⚠️ HerdingCats 連續結束 $fails 次，先停下來。請看 ~/.herdingcats/crash-reports.log 或把訊息截圖給同事。"
      pause_close; exit "$code"
    fi
    delay=$((fails*fails*2)); [ "$delay" -gt 30 ] && delay=30
    echo "  🛡️ HerdingCats 異常結束（代碼 $code），${delay} 秒後自動重啟（第 $fails 次）…按 Ctrl+C 取消"
    sleep "$delay"
  done
}

build_and_run() {
  echo "  正在組裝 HerdingCats（原始碼有更新或第一次才會久一點）…"
  [ -x ./herdingcats ] && cp -f ./herdingcats ./herdingcats.prev 2>/dev/null
  if CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ./herdingcats.new ./cmd/herdingcats \
     && chmod +x ./herdingcats.new && ./herdingcats.new version >/dev/null 2>&1 \
     && mv -f ./herdingcats.new ./herdingcats; then
    echo "  ✅ 已自動升級到 $(./herdingcats version 2>/dev/null | head -n 1)（上一版保留為 herdingcats.prev，可回退）"
    echo "  組裝完成！正在開啟瀏覽器介面…"
    run "$@"
  fi
  rm -f ./herdingcats.new
  if [ -x ./herdingcats ]; then
    echo "  ⚠️ 組裝失敗，先用現有版本開啟（可能不是最新版）。請把上面訊息截圖給提供這個資料夾的同事看。"
    run "$@"
  fi
  echo "  組裝失敗了。請確認這是完整的 HerdingCats 資料夾（裡面要有 cmd 資料夾），"
  echo "  或把上面訊息截圖給提供這個資料夾的同事看。"
  pause_close
  exit 1
}

# 1) 有原始碼 + Go：增量 build 保證跑的是這份原始碼的版本
if [ -d cmd/herdingcats ] && command -v go >/dev/null 2>&1; then
  build_and_run "$@"
fi

# 2) 沒 Go（或沒原始碼）：現有 binary 版本+架構相符、且原始碼沒更新，才直接開
if [ -x ./herdingcats ] && version_ok ./herdingcats && ! source_newer ./herdingcats; then
  run "$@"
fi
# 3) 架構相符的 prebuilt（版本也要相符；不符就不用，免得跑到舊版還不知道）
if [ -f "$PREBUILT" ] && version_ok "$PREBUILT" && ! source_newer "$PREBUILT"; then
  cp "$PREBUILT" ./herdingcats && chmod +x ./herdingcats
  run "$@"
fi
if [ -x ./herdingcats ]; then
  echo "  ⚠️ 現有程式版本（$(binary_version ./herdingcats)）和原始碼（$EXPECTED $OS/$ARCH）不符或原始碼較新，"
  echo "     而這台電腦沒有 Go 可以重組。先用現有版本開啟，更新請看下面說明。"
  run "$@"
fi

# 4) 缺 Go：偵測套件管理員，先說明、問過你，才安裝（絕不默默 sudo）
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
echo "  2. 或請同事直接給你組裝好的 herdingcats-$OS-$ARCH（版本 $EXPECTED），放在這個資料夾裡"
echo "  3. 好了之後，再雙擊 HerdingCats.desktop 或執行 sh start.sh 就好"
pause_close
exit 1
