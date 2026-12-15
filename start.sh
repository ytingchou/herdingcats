#!/bin/sh
# HerdingCats 一鍵啟動（Linux / macOS）：雙擊或 ./start.sh
# 有現成 binary 就直接開；有 Go 就組裝一次；都沒有就用白話說明。
set -u
cd "$(dirname "$0")" || exit 1
echo ""
echo "  🐱 HerdingCats 貓咪團隊"
echo "  正在準備你的 AI Bot 團隊，請稍等一下…"
echo ""

if [ -x ./herdingcats ]; then
  exec ./herdingcats open
fi
if [ -f ./herdingcats-linux-amd64 ]; then
  cp ./herdingcats-linux-amd64 ./herdingcats && chmod +x ./herdingcats
  exec ./herdingcats open
fi
if command -v go >/dev/null 2>&1; then
  echo "  正在組裝 HerdingCats（只需要做一次）…"
  if CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ./herdingcats ./cmd/herdingcats; then
    echo "  組裝完成！正在開啟瀏覽器介面…"
    exec ./herdingcats open
  fi
  echo "  組裝失敗了。請確認這是完整的 HerdingCats 資料夾（裡面要有 cmd 資料夾），"
  echo "  或把上面訊息截圖給提供這個資料夾的同事看。"
  printf "  按 Enter 關閉…"; read -r _ || true
  exit 1
fi
echo "  這台電腦還缺少一個免費工具（Go），HerdingCats 需要它來組裝程式。"
echo "  1. 安裝 Go（免費）：https://go.dev/dl/"
echo "  2. 或請同事直接給你組裝好的 herdingcats，放在這個資料夾裡"
echo "  3. 好了之後，再執行 ./start.sh 就好"
printf "  按 Enter 關閉…"; read -r _ || true
exit 1
