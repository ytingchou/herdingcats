# HerdingCats installer (Windows PowerShell) -- dist copy, may lag the root
# install.ps1; prefer the root one when installing from a cloned repo.
# Builds from source (needs Go; asks before auto-installing it).
# Usage: .\install.ps1            install, then open the browser UI
#        .\install.ps1 -NoOpen    install only, do not open
# ENCODING RULE: ASCII-ONLY plus UTF-8 BOM. Windows PowerShell 5.1 reads a
# BOM-less .ps1 as ANSI; non-ASCII text garbles and can break quotes/braces
# ("missing closing }"). ASCII parses identically with or without the BOM.
param([switch]$NoOpen)
$ErrorActionPreference = "Stop"
try { [Console]::OutputEncoding = [System.Text.Encoding]::UTF8 } catch {}
$Dest = if ($env:HERDINGCATS_INSTALL_DIR) { $env:HERDINGCATS_INSTALL_DIR } else { Join-Path $env:USERPROFILE ".herdingcats-bin" }
New-Item -ItemType Directory -Force -Path $Dest | Out-Null
$Exe = Join-Path $Dest "herdingcats.exe"
Write-Host "HerdingCats installing, please wait..."

if (-not (Get-Command go -ErrorAction SilentlyContinue) -and -not (Test-Path .\herdingcats-windows-amd64.exe)) {
    Write-Host "This computer is missing a free tool (Go) that HerdingCats needs to build itself. One-time install."
    $answer = Read-Host "Install it now automatically? (Y/n)"
    if ($answer -notmatch '^[nN]') {
        if (Get-Command winget -ErrorAction SilentlyContinue) {
            Write-Host "Installing Go, please wait (may take a few minutes)..."
            winget install --id GoLang.Go -e --silent --accept-package-agreements --accept-source-agreements
            $env:PATH = "$env:PATH;C:\Program Files\Go\bin"
        } else {
            Write-Host "No winget on this computer. Install Go from https://go.dev/dl/ or ask a colleague for a prebuilt herdingcats.exe."
        }
    }
}
if (Get-Command go -ErrorAction SilentlyContinue) {
    Write-Host "Building HerdingCats..."
    $env:CGO_ENABLED = "0"
    go build -trimpath -ldflags="-s -w" -o $Exe ./cmd/herdingcats
} elseif (Test-Path .\herdingcats-windows-amd64.exe) {
    Copy-Item .\herdingcats-windows-amd64.exe $Exe -Force
} else {
    Write-Host "Go is not installed yet, so HerdingCats cannot be built. Install Go (https://go.dev/dl/) and re-run .\install.ps1, or ask a colleague for herdingcats.exe."
    exit 1
}
Write-Host "Installed: $Exe"
if ($env:PATH -notlike "*$Dest*") { Write-Host "(To run 'herdingcats' in a terminal, add $Dest to PATH. Not needed if you never use a terminal.)" }
# Desktop shortcut: double-click opens the browser UI, no terminal needed.
# Chinese part of the name is built from code points (ASCII-only rule).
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
if (-not $NoOpen) {
    Write-Host "Opening the browser UI... just type what you want a Bot to help with."
    Start-Process $Exe
} else {
    Write-Host "Double-click the HerdingCats desktop shortcut to start."
}
