@echo off
chcp 65001 >nul
cd /d "%~dp0"
title HerdingCats
echo.
echo   HerdingCats - your AI Bot team
echo   Getting everything ready, please wait...
echo.
rem ENCODING RULE: this file must stay ASCII-ONLY. cmd.exe parses .bat in
rem the console codepage; non-ASCII bytes garble and can break quotes and
rem parentheses blocks. ASCII parses identically in every codepage.
rem (chcp 65001 above only helps the exe's own UTF-8 output display.)
rem install.ps1 follows the same ASCII-only rule plus a UTF-8 BOM, because
rem Windows PowerShell 5.1 reads a BOM-less .ps1 as ANSI.

rem Architecture: ARM64 laptops need herdingcats-windows-arm64.exe, not amd64.
set "ARCHRAW=%PROCESSOR_ARCHITECTURE%"
if defined PROCESSOR_ARCHITEW6432 set "ARCHRAW=%PROCESSOR_ARCHITEW6432%"
set "ARCH=amd64"
if /i "%ARCHRAW%"=="ARM64" set "ARCH=arm64"
echo   This computer: %ARCHRAW% (needs herdingcats-windows-%ARCH%.exe)

rem Version declared by the source (types.go is the single source of truth).
set "EXPECTED="
if exist "internal\core\types.go" (
  for /f "tokens=2 delims=""" %%v in ('findstr /c:"const Version" "internal\core\types.go"') do set "EXPECTED=%%v"
)
set "EXE=%~dp0herdingcats.exe"
set "PREBUILT=%~dp0herdingcats-windows-%ARCH%.exe"

rem 1) Source + Go: incremental build every time, so syncing a newer source
rem    never keeps running a stale exe. Build to .new, replace on success.
where go >nul 2>nul
if %errorlevel%==0 if exist "cmd\herdingcats" goto build

rem 2) No Go: check the existing exe's version and architecture.
call :check "%EXE%"
if "%OK%"=="1" goto run
call :check "%PREBUILT%"
if "%OK%"=="1" (
  copy /y "%PREBUILT%" "%EXE%" >nul
  goto run
)
if exist "%EXE%" (
  echo   WARNING: existing program version does not match the source (%EXPECTED% windows/%ARCH%),
  echo      and this computer has no Go to rebuild. Opening the existing version.
  echo      To update: install Go and double-click again, or ask a colleague for
  echo      herdingcats-windows-%ARCH%.exe (version %EXPECTED%).
  goto run
)

rem 3) Nothing available: explain, ask first, then install Go via winget.
echo   This computer is missing a free tool (Go) that HerdingCats needs to build itself.
echo   One-time install; afterwards just double-click this file.
echo.
set /p ANSWER=Install it now automatically? (Y/n) 
if /i "%ANSWER%"=="n" goto nogo
where winget >nul 2>nul
if not %errorlevel%==0 goto nogo
echo   Installing, please wait (may take a few minutes)...
winget install --id GoLang.Go -e --silent --accept-package-agreements --accept-source-agreements
set "PATH=%PATH%;C:\Program Files\Go\bin"
where go >nul 2>nul
if not %errorlevel%==0 goto nogo
goto build

:build
echo   Building HerdingCats (only slow the first time or after source updates)...
set CGO_ENABLED=0
go build -trimpath -ldflags="-s -w" -o "%EXE%.new" .\cmd\herdingcats
if not %errorlevel%==0 goto buildfail
"%EXE%.new" version >nul 2>nul
if not %errorlevel%==0 (
  del "%EXE%.new" >nul 2>nul
  echo   New version failed verification; opening the previous version.
  if exist "%EXE%" goto run
  goto fail
)
if exist "%EXE%" copy /y "%EXE%" "%EXE%.prev" >nul
move /y "%EXE%.new" "%EXE%" >nul
if not %errorlevel%==0 (
  del "%EXE%.new" >nul 2>nul
  echo   WARNING: could not replace the old program (HerdingCats may be running).
  echo      Opening the existing version; to update, close the HerdingCats
  echo      window first, then double-click start.bat again.
  if exist "%EXE%" goto run
  goto fail
)
echo   Build complete!
goto run

:buildfail
del "%EXE%.new" >nul 2>nul
if exist "%EXE%" (
  echo   WARNING: build failed; opening the existing version (may not be the latest).
  echo      Please screenshot the messages above for a colleague.
  goto run
)
goto fail

:run
echo   Opening the browser UI... (keep this black window open; closing it stops HerdingCats)
echo.
set FAILS=0
:watchdog
"%EXE%"
if %errorlevel%==0 goto end
set /a FAILS+=1
if %FAILS% GEQ 5 (
  echo   HerdingCats exited %FAILS% times in a row; stopping. See crash-reports.log or screenshot this for a colleague.
  pause
  goto end
)
set /a DELAY=%FAILS%*%FAILS%*2
if %DELAY% GTR 30 set DELAY=30
echo   HerdingCats exited abnormally; auto-restart in %DELAY% s (attempt %FAILS%)... close this window to cancel
timeout /t %DELAY% /nobreak >nul
goto watchdog
echo.
echo   HerdingCats ended (code %errorlevel%).
echo   If the browser did not open, screenshot the messages above for a colleague.
pause
goto end

:nogo
echo.
echo   Go is not installed yet, so HerdingCats cannot start. No problem:
echo   1. Ask a colleague to install Go (free): https://go.dev/dl/ (windows-%ARCH% build)
echo   2. Or ask a colleague for a prebuilt herdingcats-windows-%ARCH%.exe (version %EXPECTED%) in this folder
echo   3. Then double-click this start.bat again
pause
goto end

:fail
echo.
echo   Build failed. Please screenshot the messages above for a colleague,
echo   or check this is a complete HerdingCats folder (it should contain a cmd folder).
echo.
pause
goto end

rem :check <exe> -- OK=1 only when version and architecture both match.
rem Source newer than the exe (code changed, version not bumped) also counts
rem as mismatch: compare timestamps via PowerShell.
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
