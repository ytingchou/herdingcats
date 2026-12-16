#!/bin/sh
# HerdingCats 安裝（Linux / macOS）
# 目前還沒有 release：從原始碼組裝（需要 Go；缺 Go 會先問你要不要安裝）。
# 用法：sh install.sh            安裝完直接開瀏覽器介面（不用執行權限）
#       sh install.sh --no-open  只安裝，不開啟
#       sh install.sh --autostart  安裝並設定開機自動啟動（可與 --no-open 併用）
set -eu
NO_OPEN=0; AUTOSTART=0
for arg in "$@"; do
  case "$arg" in
    --no-open) NO_OPEN=1 ;;
    --autostart) AUTOSTART=1 ;;
    --help|-h) echo "用法：sh install.sh [--no-open] [--autostart]"; exit 0 ;;
    *) echo "不認識的參數：$arg（用法：sh install.sh [--no-open] [--autostart]）" >&2; exit 2 ;;
  esac
done
cd "$(dirname "$0")"
chmod +x ./start.sh ./install.sh 2>/dev/null || true
# 原始碼宣告的版本（types.go 是唯一真相）— 先解析，升級訊息才印得出目標版本
EXPECTED=""
if [ -f internal/core/types.go ]; then
  EXPECTED=$(sed -n 's/.*const Version = "\([^"]*\)".*/\1/p' internal/core/types.go | head -n 1)
fi
# server.json 的 pid 可能是舊檔、pid 已被別的程式重用：殺之前先驗證
# 該程序真的是 herdingcats（/proc cmdline/exe 或 ps），不是就忽略。
pid_is_herdingcats() {
  _pid="$1"
  if [ -r "/proc/$_pid/cmdline" ]; then
    if tr '\0' ' ' < "/proc/$_pid/cmdline" 2>/dev/null | grep -qi herdingcats; then return 0; fi
    _exe=$(readlink "/proc/$_pid/exe" 2>/dev/null || true)
    case "$_exe" in *herdingcats*) return 0 ;; esac
    return 1
  fi
  ps -p "$_pid" -o command= 2>/dev/null | grep -qi herdingcats
}
DEST="${HERDINGCATS_INSTALL_DIR:-$HOME/.local/bin}"
mkdir -p "$DEST"
echo "🐱 HerdingCats 安裝/升級中，請稍等…"
# --- 升級偵測：已有版本/正在跑的實例（server.json）---
OLD_VERSION=""
if [ -x "$DEST/herdingcats" ]; then
  OLD_VERSION=$("$DEST/herdingcats" version 2>/dev/null | head -n 1 || true)
fi
RUNNING_PID=""
if [ -f "$HOME/.herdingcats/server.json" ]; then
  RUNNING_PID=$(sed -n 's/.*"pid":\([0-9]*\).*/\1/p' "$HOME/.herdingcats/server.json" | head -n 1)
  if [ -n "$RUNNING_PID" ] && kill -0 "$RUNNING_PID" 2>/dev/null && pid_is_herdingcats "$RUNNING_PID"; then
    echo "偵測到正在執行的 HerdingCats（pid $RUNNING_PID），升級前先優雅停止…"
    kill "$RUNNING_PID" 2>/dev/null || true
    i=0; while kill -0 "$RUNNING_PID" 2>/dev/null && [ $i -lt 50 ]; do sleep 0.2; i=$((i+1)); done
    # 強制結束前再驗證一次身分（pid 可能已被重用）
    if kill -0 "$RUNNING_PID" 2>/dev/null && pid_is_herdingcats "$RUNNING_PID"; then
      kill -9 "$RUNNING_PID" 2>/dev/null || true
    fi
  else
    if [ -n "$RUNNING_PID" ]; then echo "server.json 是舊紀錄（pid $RUNNING_PID 不是 HerdingCats 或已結束），忽略不處理。"; fi
    RUNNING_PID=""
  fi
fi
[ -n "$OLD_VERSION" ] && echo "目前版本：$OLD_VERSION → 目標版本：${EXPECTED:-未知}（資料在 ~/.herdingcats，升級不覆蓋）"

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
  chmod +x "$DEST/herdingcats.new"
  if ! "$DEST/herdingcats.new" version >/dev/null 2>&1; then
    echo "⚠️ 新版驗證失敗，保留舊版不升級。"; rm -f "$DEST/herdingcats.new"; exit 1
  fi
  [ -x "$DEST/herdingcats" ] && cp -f "$DEST/herdingcats" "$DEST/herdingcats.prev"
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
# Supervisor/watchdog 入口：異常結束自動重啟（退避、連續 5 次停）
cat > "$DEST/herdingcats-supervisor" <<EOF3
#!/bin/sh
fails=0
while :; do
  started=\$(date +%s)
  "$DEST/herdingcats" open "\$@"; code=\$?
  [ "\$code" = "0" ] && exit 0
  [ \$(( \$(date +%s) - started )) -gt 60 ] && fails=0
  fails=\$((fails+1))
  [ "\$fails" -ge 5 ] && { echo "HerdingCats 連續結束 5 次，請看 ~/.herdingcats/crash-reports.log"; exit "\$code"; }
  delay=\$((fails*fails*2)); [ "\$delay" -gt 30 ] && delay=30
  echo "HerdingCats 異常結束，\${delay} 秒後自動重啟（第 \$fails 次）…"
  sleep "\$delay"
done
EOF3
chmod +x "$DEST/herdingcats-supervisor"
if [ "$AUTOSTART" = "1" ]; then
  "$DEST/herdingcats" autostart on || echo "⚠️ 開機自動啟動設定失敗，之後可執行 herdingcats autostart on"
fi
if [ "$NO_OPEN" = "0" ]; then
  echo "正在啟動並驗證新版…"
  nohup "$DEST/herdingcats-supervisor" >"$HOME/.herdingcats-open.log" 2>&1 &
  ok=0; i=0
  while [ $i -lt 50 ]; do
    if [ -f "$HOME/.herdingcats/server.json" ] && grep -q "\"version\":\"$EXPECTED\"" "$HOME/.herdingcats/server.json" 2>/dev/null; then ok=1; break; fi
    sleep 0.2; i=$((i+1))
  done
  if [ "$ok" = "1" ]; then
    echo "✅ 升級完成並已重新啟動（v$EXPECTED），瀏覽器介面開啟中。"
  elif [ -x "$DEST/herdingcats.prev" ]; then
    echo "⚠️ 新版啟動驗證失敗，自動退回上一版…"
    cp -f "$DEST/herdingcats.prev" "$DEST/herdingcats"
    nohup "$DEST/herdingcats-supervisor" >"$HOME/.herdingcats-open.log" 2>&1 &
    echo "已退回上一版並重新啟動。請把 ~/.herdingcats-open.log 截圖給同事。"
  else
    echo "⚠️ 啟動驗證逾時，請看 ~/.herdingcats-open.log"
  fi
else
  echo "之後雙擊桌面「HerdingCats 貓咪團隊」或執行 herdingcats open 就能開始。"
fi
