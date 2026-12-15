# HerdingCats installer (Windows PowerShell). Builds from source if Go is
# available, otherwise installs prebuilt .\herdingcats-windows-amd64.exe.
$ErrorActionPreference = "Stop"
$Dest = if ($env:HERDINGCATS_INSTALL_DIR) { $env:HERDINGCATS_INSTALL_DIR } else { Join-Path $env:USERPROFILE ".herdingcats-bin" }
New-Item -ItemType Directory -Force -Path $Dest | Out-Null
$Exe = Join-Path $Dest "herdingcats.exe"
if (Get-Command go -ErrorAction SilentlyContinue) {
    Write-Host "Building HerdingCats with $(go version)..."
    $env:CGO_ENABLED = "0"
    go build -trimpath -ldflags="-s -w" -o $Exe ./cmd/herdingcats
} elseif (Test-Path .\herdingcats-windows-amd64.exe) {
    Copy-Item .\herdingcats-windows-amd64.exe $Exe -Force
} else {
    Write-Error "Go not found and no prebuilt herdingcats-windows-amd64.exe present. Install Go to build from source (no release/dist tag published yet), or ask the project owner for a prebuilt binary."
    exit 1
}
Write-Host "Installed: $Exe"
if ($env:PATH -notlike "*$Dest*") { Write-Host "Add $Dest to your PATH." }
# Desktop shortcut for colleagues: double-click opens the web UI.
try {
    $Desktop = [Environment]::GetFolderPath("Desktop")
    $WshShell = New-Object -ComObject WScript.Shell
    $Shortcut = $WshShell.CreateShortcut((Join-Path $Desktop "HerdingCats 貓咪團隊.lnk"))
    $Shortcut.TargetPath = $Exe
    $Shortcut.WorkingDirectory = $env:USERPROFILE
    $Shortcut.Description = "HerdingCats - your AI Bot team (opens in browser)"
    $Shortcut.Save()
    Write-Host "Desktop shortcut created: HerdingCats 貓咪團隊 (double-click to open)"
} catch {
    Write-Host "Could not create desktop shortcut (continuing): $_"
}
& $Exe init
& $Exe doctor
