# HerdingCats installer (Windows PowerShell)
# Builds from source (needs Go; asks before auto-installing it), or uses a
# prebuilt binary matching this machine's architecture.
# Usage: .\install.ps1            install, then open the browser UI
#        .\install.ps1 -NoOpen    install only, do not open
#        .\install.ps1 -Autostart install + start automatically at logon
#                                (can be combined with -NoOpen)
# ENCODING RULE: this file must stay ASCII-ONLY (plus a UTF-8 BOM).
# Windows PowerShell 5.1 reads a BOM-less .ps1 as ANSI; non-ASCII text then
# garbles and can break quotes/braces ("missing closing }"). ASCII-only
# content parses identically with or without the BOM, in 5.1 and 7+.
[CmdletBinding()]
param([switch]$NoOpen, [switch]$Autostart)
$ErrorActionPreference = "Stop"
try { [Console]::OutputEncoding = [System.Text.Encoding]::UTF8 } catch {}
$Dest = if ($env:HERDINGCATS_INSTALL_DIR) { $env:HERDINGCATS_INSTALL_DIR } else { Join-Path $env:USERPROFILE ".herdingcats-bin" }
New-Item -ItemType Directory -Force -Path $Dest | Out-Null
$Exe = Join-Path $Dest "herdingcats.exe"
Write-Host "HerdingCats installing/upgrading, please wait..."
# Version declared by the source (types.go is the single source of truth).
# Parse it first so upgrade messages can name the target version.
$Expected = ""
if (Test-Path .\internal\core\types.go) {
    $m = Select-String -Path .\internal\core\types.go -Pattern 'const Version = "([^"]+)"' | Select-Object -First 1
    if ($m) { $Expected = $m.Matches[0].Groups[1].Value }
}
# The pid in server.json may be stale or reused by another program: verify
# the process really is herdingcats (ProcessName / Path) before stopping it.
function Test-IsHerdingCats($Proc) {
    if (-not $Proc) { return $false }
    if ($Proc.ProcessName -match 'herdingcats') { return $true }
    try { if ($Proc.Path -and $Proc.Path -match 'herdingcats') { return $true } } catch {}
    return $false
}
# Upgrade detection: stop a running instance gracefully, restart + verify after.
$ServerInfo = Join-Path $env:USERPROFILE ".herdingcats\server.json"
$WasRunning = $false
if (Test-Path $ServerInfo) {
    try {
        $info = Get-Content $ServerInfo -Raw | ConvertFrom-Json
        $proc = Get-Process -Id $info.pid -ErrorAction SilentlyContinue
        if ($proc -and (Test-IsHerdingCats $proc)) {
            $WasRunning = $true
            Write-Host "Found a running HerdingCats (pid $($info.pid), v$($info.version)); stopping it before upgrade..."
            Stop-Process -Id $info.pid -ErrorAction SilentlyContinue
            $proc.WaitForExit(10000) | Out-Null
            if (-not $proc.HasExited) {
                # Re-verify identity before force-killing (pid may be reused).
                $again = Get-Process -Id $info.pid -ErrorAction SilentlyContinue
                if ($again -and (Test-IsHerdingCats $again)) { Stop-Process -Id $info.pid -Force -ErrorAction SilentlyContinue }
            }
        } elseif ($proc) {
            Write-Host "server.json is stale (pid $($info.pid) is not HerdingCats); ignoring it."
        }
    } catch {}
}
if (Test-Path $Exe) { Write-Host "Existing install will be upgraded (data in ~/.herdingcats is never overwritten)." }

# Architecture: ARM64 laptops need the arm64 build, not amd64.
# PROCESSOR_ARCHITEW6432 is the real architecture when a 32-bit shell runs
# on 64-bit Windows.
$ArchRaw = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
$Arch = switch -Regex ($ArchRaw) { "^ARM64$" { "arm64" } "^AMD64$" { "amd64" } default { $ArchRaw.ToLower() } }
$Prebuilt = ".\herdingcats-windows-$Arch.exe"
Write-Host "This computer: $ArchRaw (needs herdingcats-windows-$Arch.exe)"

function Get-BinaryVersion($Path) {
    try {
        $out = & $Path version 2>$null | Select-Object -First 1
        if ($out -match '^herdingcats (\S+) \(([^,]+),') { return "$($Matches[1]) $($Matches[2])" }
    } catch {}
    return ""
}

$HasSource = Test-Path .\cmd\herdingcats
if (-not (Get-Command go -ErrorAction SilentlyContinue) -and ($HasSource -or -not (Test-Path $Prebuilt))) {
    Write-Host "This computer is missing a free tool (Go) that HerdingCats needs to build itself. One-time install."
    $answer = Read-Host "Install it now automatically? (Y/n)"
    if ($answer -notmatch '^[nN]') {
        if (Get-Command winget -ErrorAction SilentlyContinue) {
            Write-Host "Installing Go, please wait (may take a few minutes)..."
            winget install --id GoLang.Go -e --silent --accept-package-agreements --accept-source-agreements
            $env:PATH = "$env:PATH;C:\Program Files\Go\bin"
        } else {
            Write-Host "No winget on this computer. Install Go from https://go.dev/dl/ or ask a colleague for herdingcats-windows-$Arch.exe."
        }
    }
}
if ($HasSource -and (Get-Command go -ErrorAction SilentlyContinue)) {
    # Source present: build from source (incremental cache) so a synced
    # newer source never leaves a stale binary installed. Build to a temp
    # file first; only replace on success.
    Write-Host "Building HerdingCats..."
    $env:CGO_ENABLED = "0"
    $Tmp = "$Exe.new"
    go build -trimpath -ldflags="-s -w" -o $Tmp ./cmd/herdingcats
    if ($LASTEXITCODE -ne 0) { throw "Build failed (go build exit code $LASTEXITCODE). Please screenshot the messages above for a colleague." }
    & $Tmp version | Out-Null
    if ($LASTEXITCODE -ne 0) { Remove-Item $Tmp -ErrorAction SilentlyContinue; throw "New version failed verification; keeping the old version." }
    if (Test-Path $Exe) { Copy-Item $Exe "$Exe.prev" -Force }
    try { Move-Item $Tmp $Exe -Force } catch {
        Remove-Item $Tmp -ErrorAction SilentlyContinue
        throw "Could not replace the old program (HerdingCats may be running; close its window and re-run install.ps1): $_"
    }
} elseif (Test-Path $Prebuilt) {
    $bv = Get-BinaryVersion $Prebuilt
    if ($Expected -and ($bv -split ' ')[0] -ne $Expected) {
        Write-Host "WARNING: prebuilt version ($bv) does not match the source ($Expected windows/$Arch); no Go to rebuild, installing as-is. Ask a colleague for a newer build or install Go and re-run."
    }
    Copy-Item $Prebuilt $Exe -Force
} else {
    Write-Host "Go is not installed yet, so HerdingCats cannot be built. Install Go (https://go.dev/dl/, windows-$Arch build) and re-run .\install.ps1, or ask a colleague for herdingcats-windows-$Arch.exe (version $Expected)."
    exit 1
}
Write-Host "Installed: $Exe ($(Get-BinaryVersion $Exe))"
if ($env:PATH -notlike "*$Dest*") { Write-Host "(To run 'herdingcats' in a terminal, add $Dest to PATH. Not needed if you never use a terminal.)" }
# Desktop shortcut: double-click opens the browser UI, no terminal needed.
# The Chinese part of the name is built from code points to keep this
# file ASCII-only (see encoding rule at the top).
try {
    $Desktop = [Environment]::GetFolderPath("Desktop")
    $WshShell = New-Object -ComObject WScript.Shell
    $ShortcutName = "HerdingCats " + (-join [char[]](0x8C93, 0x54AA, 0x5718, 0x968A)) + ".lnk"
    $Shortcut = $WshShell.CreateShortcut((Join-Path $Desktop $ShortcutName))
    $Shortcut.TargetPath = $Exe
    $Shortcut.WorkingDirectory = $env:USERPROFILE
    $Shortcut.Description = "HerdingCats - your AI Bot team (opens in browser)"
    $Shortcut.Save()
    Write-Host "Desktop shortcut created: $ShortcutName (double-click to open)"
} catch {
    Write-Host "Desktop shortcut failed (does not affect use): $_"
}
& $Exe init
# Supervisor/watchdog entry: auto-restart on abnormal exit (backoff, stop after 5).
# Generated content is ASCII-only too, so its encoding never matters.
$Supervisor = Join-Path $Dest "herdingcats-supervisor.ps1"
@"
\$fails = 0
while (\$true) {
    \$started = Get-Date
    & "$Exe" open
    if (\$LASTEXITCODE -eq 0) { exit 0 }
    if (((Get-Date) - \$started).TotalSeconds -gt 60) { \$fails = 0 }
    \$fails++
    if (\$fails -ge 5) { Write-Host "HerdingCats exited 5 times in a row; see crash-reports.log"; exit \$LASTEXITCODE }
    \$delay = [Math]::Min(30, \$fails * \$fails * 2)
    Write-Host "HerdingCats exited abnormally; auto-restart in \$delay s (attempt \$fails)..."
    Start-Sleep -Seconds \$delay
}
"@ | Set-Content -Path $Supervisor -Encoding UTF8
if ($Autostart) { & $Exe autostart on }
if (-not $NoOpen) {
    Write-Host "Starting and verifying the new version..."
    Start-Process powershell -ArgumentList "-NoProfile","-ExecutionPolicy","Bypass","-File",$Supervisor
    $ok = $false
    for ($i = 0; $i -lt 50; $i++) {
        Start-Sleep -Milliseconds 200
        if (Test-Path $ServerInfo) {
            try { $info = Get-Content $ServerInfo -Raw | ConvertFrom-Json; if ($info.version -eq $Expected) { $ok = $true; break } } catch {}
        }
    }
    if ($ok) { Write-Host "Upgrade complete and restarted (v$Expected); browser UI opening." }
    elseif (Test-Path "$Exe.prev") {
        Write-Host "WARNING: new version failed startup verification; rolling back to the previous version and restarting..."
        Copy-Item "$Exe.prev" $Exe -Force
        Start-Process powershell -ArgumentList "-NoProfile","-ExecutionPolicy","Bypass","-File",$Supervisor
    } else { Write-Host "WARNING: startup verification timed out; please screenshot this window for a colleague." }
} else {
    Write-Host "Double-click the HerdingCats desktop shortcut to start."
}
