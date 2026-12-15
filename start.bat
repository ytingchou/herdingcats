@echo off
chcp 65001 >nul
cd /d "%~dp0"
title HerdingCats 貓咪團隊
echo.
echo   🐱 HerdingCats 貓咪團隊
echo   正在準備你的 AI Bot 團隊，請稍等一下…
echo.

rem 架構檢查：一般電腦是 AMD64；ARM64（少數筆電）需要 arm64 版
echo   這台電腦架構：%PROCESSOR_ARCHITECTURE%
if /i "%PROCESSOR_ARCHITECTURE%"=="ARM64" echo   你是 ARM64 電腦：組裝會自動產生 arm64 版；若同事給你現成 exe，請確認是 herdingcats-windows-arm64.exe。

rem 1) 已經有現成的程式就直接開
if exist "%~dp0herdingcats.exe" goto run
if exist "%~dp0herdingcats-windows-amd64.exe" (
  copy /y "%~dp0herdingcats-windows-amd64.exe" "%~dp0herdingcats.exe" >nul
  goto run
)

rem 2) 有 Go 就自己組裝（只需要做一次，之後雙擊就開）
where go >nul 2>nul
if %errorlevel%==0 goto build

rem 3) 沒有 Go：先說明、問過你，才用 winget 安裝
echo   這台電腦還缺少一個免費工具（Go），HerdingCats 需要它來組裝程式。
echo   只需要安裝一次，之後雙擊這個檔案就能直接開。
echo.
set /p ANSWER=要現在自動安裝嗎？(Y/n) 
if /i "%ANSWER%"=="n" goto nogo
where winget >nul 2>nul
if not %errorlevel%==0 goto nogo
echo   安裝中，請稍等（可能需要幾分鐘）…
winget install --id GoLang.Go -e --silent --accept-package-agreements --accept-source-agreements
set "PATH=%PATH%;C:\Program Files\Go\bin"
where go >nul 2>nul
if not %errorlevel%==0 goto nogo

:build
echo   正在組裝 HerdingCats（只需要做一次）…
set CGO_ENABLED=0
go build -trimpath -ldflags="-s -w" -o "%~dp0herdingcats.exe" .\cmd\herdingcats
if not %errorlevel%==0 goto fail
echo   組裝完成！

:run
echo   正在開啟瀏覽器介面…（這個黑色視窗開著就好，關掉它就會停止）
echo.
"%~dp0herdingcats.exe"
if %errorlevel%==0 goto end
echo.
echo   HerdingCats 結束了（代碼 %errorlevel%）。
echo   如果瀏覽器沒有打開，請把上面訊息截圖給提供這個資料夾的同事看。
pause
goto end

:nogo
echo.
echo   還沒安裝 Go，所以現在開不起來，沒關係：
echo   1. 請同事幫你安裝 Go（免費）：https://go.dev/dl/
echo   2. 或請同事直接給你組裝好的 herdingcats.exe，放在這個資料夾裡
echo   3. 好了之後，再雙擊這個 start.bat 就好
echo.
pause
goto end

:fail
echo.
echo   組裝失敗了。請把上面訊息截圖給提供這個資料夾的同事看，
echo   或確認這個資料夾是完整的 HerdingCats 資料夾（裡面要有 cmd 資料夾）。
echo.
pause

:end
