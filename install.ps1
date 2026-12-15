# HerdingCats 安裝（Windows PowerShell）
# 從原始碼組裝（需要 Go；沒有會先問你要不要自動安裝），或用架構相符的 prebuilt。
# 用法：.\install.ps1            安裝完直接開瀏覽器介面
#       .\install.ps1 -NoOpen    只安裝，不開啟
# 注意：本檔必須是 UTF-8 BOM，Windows PowerShell 5.1 才不會把中文讀成亂碼。
param([switch]$NoOpen)
$ErrorActionPreference = "Stop"
try { [Console]::OutputEncoding = [System.Text.Encoding]::UTF8 } catch {}
$Dest = if ($env:HERDINGCATS_INSTALL_DIR) { $env:HERDINGCATS_INSTALL_DIR } else { Join-Path $env:USERPROFILE ".herdingcats-bin" }
New-Item -ItemType Directory -Force -Path $Dest | Out-Null
$Exe = Join-Path $Dest "herdingcats.exe"
Write-Host "🐱 HerdingCats 安裝中，請稍等…"

# 架構：ARM64 筆電要用 arm64 版，不能拿 amd64 充數（PROCESSOR_ARCHITEW6432
# 是 32 位元 shell 跑在 64 位元 Windows 時的真實架構）。
$ArchRaw = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
$Arch = switch -Regex ($ArchRaw) { "^ARM64$" { "arm64" } "^AMD64$" { "amd64" } default { $ArchRaw.ToLower() } }
$Prebuilt = ".\herdingcats-windows-$Arch.exe"
Write-Host "這台電腦架構：$ArchRaw（需要 herdingcats-windows-$Arch.exe）"

# 原始碼宣告的版本（types.go 是唯一真相）
$Expected = ""
if (Test-Path .\internal\core\types.go) {
    $m = Select-String -Path .\internal\core\types.go -Pattern 'const Version = "([^"]+)"' | Select-Object -First 1
    if ($m) { $Expected = $m.Matches[0].Groups[1].Value }
}
function Get-BinaryVersion($Path) {
    try {
        $out = & $Path version 2>$null | Select-Object -First 1
        if ($out -match '^herdingcats (\S+) \(([^,]+),') { return "$($Matches[1]) $($Matches[2])" }
    } catch {}
    return ""
}

$HasSource = Test-Path .\cmd\herdingcats
if (-not (Get-Command go -ErrorAction SilentlyContinue) -and ($HasSource -or -not (Test-Path $Prebuilt))) {
    Write-Host "這台電腦還缺少一個免費工具（Go），HerdingCats 需要它來組裝程式，只需要安裝一次。"
    $answer = Read-Host "要現在自動安裝嗎？(Y/n)"
    if ($answer -notmatch '^[nN]') {
        if (Get-Command winget -ErrorAction SilentlyContinue) {
            Write-Host "安裝 Go 中，請稍等（可能需要幾分鐘）…"
            winget install --id GoLang.Go -e --silent --accept-package-agreements --accept-source-agreements
            $env:PATH = "$env:PATH;C:\Program Files\Go\bin"
        } else {
            Write-Host "這台電腦沒有 winget，請到 https://go.dev/dl/ 安裝 Go，或請同事給你組裝好的 herdingcats-windows-$Arch.exe。"
        }
    }
}
if ($HasSource -and (Get-Command go -ErrorAction SilentlyContinue)) {
    # 有原始碼就從原始碼組裝（增量快取）：原始碼較新或版本不符都會重組，
    # 不會裝到舊 binary。先組到暫存檔，成功才換掉。
    Write-Host "正在組裝 HerdingCats…"
    $env:CGO_ENABLED = "0"
    $Tmp = "$Exe.new"
    go build -trimpath -ldflags="-s -w" -o $Tmp ./cmd/herdingcats
    if ($LASTEXITCODE -ne 0) { throw "組裝失敗（go build 代碼 $LASTEXITCODE），請把上面訊息截圖給同事看。" }
    try { Move-Item $Tmp $Exe -Force } catch {
        Remove-Item $Tmp -ErrorAction SilentlyContinue
        throw "換掉舊程式失敗（HerdingCats 可能正在執行，請先關掉它的視窗再重跑 install.ps1）：$_"
    }
} elseif (Test-Path $Prebuilt) {
    $bv = Get-BinaryVersion $Prebuilt
    if ($Expected -and ($bv -split ' ')[0] -ne $Expected) {
        Write-Host "⚠️ prebuilt 版本（$bv）和原始碼（$Expected windows/$Arch）不符；沒有 Go 可重組，先照裝，建議請同事給新版或安裝 Go 後重跑。"
    }
    Copy-Item $Prebuilt $Exe -Force
} else {
    Write-Host "還沒安裝 Go，所以現在裝不起來。安裝 Go（https://go.dev/dl/，選 windows-$Arch 版）後再跑一次 .\install.ps1，或請同事給你 herdingcats-windows-$Arch.exe（版本 $Expected）。"
    exit 1
}
Write-Host "✅ 安裝完成：$Exe（$(Get-BinaryVersion $Exe)）"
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
