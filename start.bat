@echo off
chcp 65001 >nul
cd /d "%~dp0"
title HerdingCats 貓咪團隊
echo.
echo   🐱 HerdingCats 貓咪團隊
echo   正在準備你的 AI Bot 團隊，請稍等一下…
echo.
rem 注意：本檔刻意不用 UTF-8 BOM（BOM 會讓 cmd 把第一行 @echo off 讀壞）；
rem 中文靠上面 chcp 65001。install.ps1 則必須有 BOM（PowerShell 5.1）。

rem 架構：ARM64 筆電要用 herdingcats-windows-arm64.exe，不能拿 amd64 充數。
set "ARCHRAW=%PROCESSOR_ARCHITECTURE%"
if defined PROCESSOR_ARCHITEW6432 set "ARCHRAW=%PROCESSOR_ARCHITEW6432%"
set "ARCH=amd64"
if /i "%ARCHRAW%"=="ARM64" set "ARCH=arm64"
echo   這台電腦架構：%ARCHRAW%（需要 herdingcats-windows-%ARCH%.exe）

rem 原始碼宣告的版本（types.go 是唯一真相）
set "EXPECTED="
if exist "internal\core\types.go" (
  for /f "tokens=2 delims=""" %%v in ('findstr /c:"const Version" "internal\core\types.go"') do set "EXPECTED=%%v"
)
set "EXE=%~dp0herdingcats.exe"
set "PREBUILT=%~dp0herdingcats-windows-%ARCH%.exe"

rem 1) 有原始碼 + Go：每次增量 build，原始碼較新或版本不符自動重組，
rem    sync 新版後不會繼續跑舊 exe。先組到 .new，成功才換掉。
where go >nul 2>nul
if %errorlevel%==0 if exist "cmd\herdingcats" goto build

rem 2) 沒 Go：檢查現有 exe 的版本與架構
call :check "%EXE%"
if "%OK%"=="1" goto run
call :check "%PREBUILT%"
if "%OK%"=="1" (
  copy /y "%PREBUILT%" "%EXE%" >nul
  goto run
)
if exist "%EXE%" (
  echo   ⚠️ 現有程式版本和原始碼（%EXPECTED% windows/%ARCH%）不符，
  echo      而這台電腦沒有 Go 可以重組。先用現有版本開啟。
  echo      更新方法：安裝 Go 後再雙擊，或請同事給你 herdingcats-windows-%ARCH%.exe（版本 %EXPECTED%）。
  goto run
)

rem 3) 什麼都沒有：先說明、問過你，才用 winget 安裝 Go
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
goto build

:build
echo   正在組裝 HerdingCats（原始碼有更新或第一次才會久一點）…
set CGO_ENABLED=0
go build -trimpath -ldflags="-s -w" -o "%EXE%.new" .\cmd\herdingcats
if not %errorlevel%==0 goto buildfail
"%EXE%.new" version >nul 2>nul
if not %errorlevel%==0 (
  del "%EXE%.new" >nul 2>nul
  echo   新版驗證失敗，退回上一版開啟。
  if exist "%EXE%" goto run
  goto fail
)
if exist "%EXE%" copy /y "%EXE%" "%EXE%.prev" >nul
move /y "%EXE%.new" "%EXE%" >nul
if not %errorlevel%==0 (
  del "%EXE%.new" >nul 2>nul
  echo   ⚠️ 換掉舊程式失敗（HerdingCats 可能正在執行）。先用現有版本開啟；
  echo      要更新請先關掉 HerdingCats 視窗，再雙擊 start.bat。
  if exist "%EXE%" goto run
  goto fail
)
echo   組裝完成！
goto run

:buildfail
del "%EXE%.new" >nul 2>nul
if exist "%EXE%" (
  echo   ⚠️ 組裝失敗，先用現有版本開啟（可能不是最新版）。請把上面訊息截圖給同事看。
  goto run
)
goto fail

:run
echo   正在開啟瀏覽器介面…（這個黑色視窗開著就好，關掉它就會停止）
echo.
set FAILS=0
:watchdog
"%EXE%"
if %errorlevel%==0 goto end
set /a FAILS+=1
if %FAILS% GEQ 5 (
  echo   HerdingCats 連續結束 %FAILS% 次，先停下來。請看 crash-reports.log 或截圖給同事。
  pause
  goto end
)
set /a DELAY=%FAILS%*%FAILS%*2
if %DELAY% GTR 30 set DELAY=30
echo   HerdingCats 異常結束，%DELAY% 秒後自動重啟（第 %FAILS% 次）…關閉視窗可取消
timeout /t %DELAY% /nobreak >nul
goto watchdog
echo.
echo   HerdingCats 結束了（代碼 %errorlevel%）。
echo   如果瀏覽器沒有打開，請把上面訊息截圖給提供這個資料夾的同事看。
pause
goto end

:nogo
echo.
echo   還沒安裝 Go，所以現在開不起來，沒關係：
echo   1. 請同事幫你安裝 Go（免費）：https://go.dev/dl/（選 windows-%ARCH% 版）
echo   2. 或請同事直接給你組裝好的 herdingcats-windows-%ARCH%.exe（版本 %EXPECTED%），放在這個資料夾裡
echo   3. 好了之後，再雙擊這個 start.bat 就好
pause
goto end

:fail
echo.
echo   組裝失敗了。請把上面訊息截圖給提供這個資料夾的同事看，
echo   或確認這個資料夾是完整的 HerdingCats 資料夾（裡面要有 cmd 資料夾）。
echo.
pause
goto end

rem :check <exe> — 版本與架構都相符時 OK=1。
rem 原始碼比 exe 新（改了 code 沒改版本號）也算不符：用 PowerShell 比時間。
:check
set "OK=0"
if not exist "%~1" goto :eof
set "BV="
set "BA="
for /f "tokens=2,3 delims= ()," %%a in ('"%~1" version 2^>nul') do (
  set "BV=%%a"
  set "BA=%%b"
)
if not "%BA%"=="windows/%ARCH%" goto :eof
if defined EXPECTED if not "%BV%"=="%EXPECTED%" goto :eof
if exist "cmd\herdingcats" (
  powershell -NoProfile -Command "try { $src=(Get-ChildItem -Recurse cmd,internal,templates -File -ErrorAction Stop | Measure-Object LastWriteTime -Maximum).Maximum; if ($src -gt (Get-Item '%~1').LastWriteTime) { exit 3 } } catch { exit 0 }" >nul 2>nul
  if errorlevel 3 goto :eof
)
set "OK=1"
goto :eof

:end
