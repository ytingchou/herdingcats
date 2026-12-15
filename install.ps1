# HerdingCats 安裝（Windows PowerShell）
# 目前還沒有 release：從原始碼組裝（需要 Go；沒有會先問你要不要自動安裝）。
# 用法：.\install.ps1            安裝完直接開瀏覽器介面
#       .\install.ps1 -NoOpen    只安裝，不開啟
param([switch]$NoOpen)
$ErrorActionPreference = "Stop"
try { [Console]::OutputEncoding = [System.Text.Encoding]::UTF8 } catch {}
$Dest = if ($env:HERDINGCATS_INSTALL_DIR) { $env:HERDINGCATS_INSTALL_DIR } else { Join-Path $env:USERPROFILE ".herdingcats-bin" }
New-Item -ItemType Directory -Force -Path $Dest | Out-Null
$Exe = Join-Path $Dest "herdingcats.exe"
Write-Host "🐱 HerdingCats 安裝中，請稍等…"

if (-not (Get-Command go -ErrorAction SilentlyContinue) -and -not (Test-Path .\herdingcats-windows-amd64.exe)) {
    Write-Host "這台電腦還缺少一個免費工具（Go），HerdingCats 需要它來組裝程式，只需要安裝一次。"
    $answer = Read-Host "要現在自動安裝嗎？(Y/n)"
    if ($answer -notmatch '^[nN]') {
        if (Get-Command winget -ErrorAction SilentlyContinue) {
            Write-Host "安裝 Go 中，請稍等（可能需要幾分鐘）…"
            winget install --id GoLang.Go -e --silent --accept-package-agreements --accept-source-agreements
            $env:PATH = "$env:PATH;C:\Program Files\Go\bin"
        } else {
            Write-Host "這台電腦沒有 winget，請到 https://go.dev/dl/ 安裝 Go，或請同事給你組裝好的 herdingcats.exe。"
        }
    }
}
if (Get-Command go -ErrorAction SilentlyContinue) {
    Write-Host "正在組裝 HerdingCats…"
    $env:CGO_ENABLED = "0"
    go build -trimpath -ldflags="-s -w" -o $Exe ./cmd/herdingcats
} elseif (Test-Path .\herdingcats-windows-amd64.exe) {
    Copy-Item .\herdingcats-windows-amd64.exe $Exe -Force
} else {
    Write-Host "還沒安裝 Go，所以現在裝不起來。安裝 Go（https://go.dev/dl/）後再跑一次 .\install.ps1，或請同事給你 herdingcats.exe。"
    exit 1
}
Write-Host "✅ 安裝完成：$Exe"
if ($env:PATH -notlike "*$Dest*") { Write-Host "（想在終端機打 herdingcats 的話，把 $Dest 加進 PATH；不用終端機的話不用管）" }
# 桌面捷徑：雙擊就開瀏覽器介面，不用終端機
try {
    $Desktop = [Environment]::GetFolderPath("Desktop")
    $WshShell = New-Object -ComObject WScript.Shell
    $Shortcut = $WshShell.CreateShortcut((Join-Path $Desktop "HerdingCats 貓咪團隊.lnk"))
    $Shortcut.TargetPath = $Exe
    $Shortcut.WorkingDirectory = $env:USERPROFILE
    $Shortcut.Description = "HerdingCats - your AI Bot team (opens in browser)"
    $Shortcut.Save()
    Write-Host "✅ 桌面捷徑已建立：HerdingCats 貓咪團隊（雙擊就開）"
} catch {
    Write-Host "桌面捷徑建立失敗（不影響使用）：$_"
}
& $Exe init
if (-not $NoOpen) {
    Write-Host "正在開啟瀏覽器介面…用中文打你想請 Bot 幫忙的事就好。"
    Start-Process $Exe
} else {
    Write-Host "之後雙擊桌面「HerdingCats 貓咪團隊」就能開始。"
}
