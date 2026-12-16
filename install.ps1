# HerdingCats 安裝（Windows PowerShell）
# 從原始碼組裝（需要 Go；沒有會先問你要不要自動安裝），或用架構相符的 prebuilt。
# 用法：.\install.ps1            安裝完直接開瀏覽器介面
#       .\install.ps1 -NoOpen    只安裝，不開啟
#       .\install.ps1 -Autostart 安裝並設定開機自動啟動（可與 -NoOpen 併用）
# 注意：本檔必須是 UTF-8 BOM，Windows PowerShell 5.1 才不會把中文讀成亂碼。
[CmdletBinding()]
param([switch]$NoOpen, [switch]$Autostart)
$ErrorActionPreference = "Stop"
try { [Console]::OutputEncoding = [System.Text.Encoding]::UTF8 } catch {}
$Dest = if ($env:HERDINGCATS_INSTALL_DIR) { $env:HERDINGCATS_INSTALL_DIR } else { Join-Path $env:USERPROFILE ".herdingcats-bin" }
New-Item -ItemType Directory -Force -Path $Dest | Out-Null
$Exe = Join-Path $Dest "herdingcats.exe"
Write-Host "🐱 HerdingCats 安裝/升級中，請稍等…"
# 原始碼宣告的版本（types.go 是唯一真相）— 先解析，升級訊息才印得出目標版本
$Expected = ""
if (Test-Path .\internal\core\types.go) {
    $m = Select-String -Path .\internal\core\types.go -Pattern 'const Version = "([^"]+)"' | Select-Object -First 1
    if ($m) { $Expected = $m.Matches[0].Groups[1].Value }
}
# server.json 的 pid 可能是舊檔、pid 已被別的程式重用：停止前先驗證
# 該程序真的是 herdingcats（ProcessName / Path），不是就忽略。
function Test-IsHerdingCats($Proc) {
    if (-not $Proc) { return $false }
    if ($Proc.ProcessName -match 'herdingcats') { return $true }
    try { if ($Proc.Path -and $Proc.Path -match 'herdingcats') { return $true } } catch {}
    return $false
}
# 升級偵測：正在跑的實例先優雅停止，升級後自動重啟+驗證
$ServerInfo = Join-Path $env:USERPROFILE ".herdingcats\server.json"
$WasRunning = $false
if (Test-Path $ServerInfo) {
    try {
        $info = Get-Content $ServerInfo -Raw | ConvertFrom-Json
        $proc = Get-Process -Id $info.pid -ErrorAction SilentlyContinue
        if ($proc -and (Test-IsHerdingCats $proc)) {
            $WasRunning = $true
            Write-Host "偵測到正在執行的 HerdingCats (pid $($info.pid), v$($info.version))，升級前先停止…"
            Stop-Process -Id $info.pid -ErrorAction SilentlyContinue
            $proc.WaitForExit(10000) | Out-Null
            if (-not $proc.HasExited) {
                # 強制結束前再驗證一次身分（pid 可能已被重用）
                $again = Get-Process -Id $info.pid -ErrorAction SilentlyContinue
                if ($again -and (Test-IsHerdingCats $again)) { Stop-Process -Id $info.pid -Force -ErrorAction SilentlyContinue }
            }
        } elseif ($proc) {
            Write-Host "server.json 是舊紀錄（pid $($info.pid) 不是 HerdingCats），忽略不處理。"
        }
    } catch {}
}
if (Test-Path $Exe) { Write-Host "目前已安裝版本將升級（資料在 ~/.herdingcats，升級不覆蓋）" }

# 架構：ARM64 筆電要用 arm64 版，不能拿 amd64 充數（PROCESSOR_ARCHITEW6432
# 是 32 位元 shell 跑在 64 位元 Windows 時的真實架構）。
$ArchRaw = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
$Arch = switch -Regex ($ArchRaw) { "^ARM64$" { "arm64" } "^AMD64$" { "amd64" } default { $ArchRaw.ToLower() } }
$Prebuilt = ".\herdingcats-windows-$Arch.exe"
Write-Host "這台電腦架構：$ArchRaw（需要 herdingcats-windows-$Arch.exe）"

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
    & $Tmp version | Out-Null
    if ($LASTEXITCODE -ne 0) { Remove-Item $Tmp -ErrorAction SilentlyContinue; throw "新版驗證失敗，保留舊版不升級。" }
    if (Test-Path $Exe) { Copy-Item $Exe "$Exe.prev" -Force }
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
# Supervisor/watchdog 入口：異常結束自動重啟（退避、連續 5 次停）
$Supervisor = Join-Path $Dest "herdingcats-supervisor.ps1"
@"
\$fails = 0
while (\$true) {
    \$started = Get-Date
    & "$Exe" open
    if (\$LASTEXITCODE -eq 0) { exit 0 }
    if (((Get-Date) - \$started).TotalSeconds -gt 60) { \$fails = 0 }
    \$fails++
    if (\$fails -ge 5) { Write-Host "HerdingCats 連續結束 5 次，請看 crash-reports.log"; exit \$LASTEXITCODE }
    \$delay = [Math]::Min(30, \$fails * \$fails * 2)
    Write-Host "HerdingCats 異常結束，\$delay 秒後自動重啟（第 \$fails 次）…"
    Start-Sleep -Seconds \$delay
}
"@ | Set-Content -Path $Supervisor -Encoding UTF8
if ($Autostart) { & $Exe autostart on }
if (-not $NoOpen) {
    Write-Host "正在啟動並驗證新版…"
    Start-Process powershell -ArgumentList "-NoProfile","-ExecutionPolicy","Bypass","-File",$Supervisor
    $ok = $false
    for ($i = 0; $i -lt 50; $i++) {
        Start-Sleep -Milliseconds 200
        if (Test-Path $ServerInfo) {
            try { $info = Get-Content $ServerInfo -Raw | ConvertFrom-Json; if ($info.version -eq $Expected) { $ok = $true; break } } catch {}
        }
    }
    if ($ok) { Write-Host "✅ 升級完成並已重新啟動（v$Expected），瀏覽器介面開啟中。" }
    elseif (Test-Path "$Exe.prev") {
        Write-Host "⚠️ 新版啟動驗證失敗，自動退回上一版並重新啟動…"
        Copy-Item "$Exe.prev" $Exe -Force
        Start-Process powershell -ArgumentList "-NoProfile","-ExecutionPolicy","Bypass","-File",$Supervisor
    } else { Write-Host "⚠️ 啟動驗證逾時，請把畫面訊息截圖給同事。" }
} else {
    Write-Host "之後雙擊桌面「HerdingCats 貓咪團隊」就能開始。"
}
