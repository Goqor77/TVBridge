$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
if (!(Test-Path '.\ffmpeg.exe') -and !(Get-Command ffmpeg.exe -ErrorAction SilentlyContinue)) {
  Write-Host 'Installing FFmpeg via winget...'
  winget install --id Gyan.FFmpeg -e --accept-package-agreements --accept-source-agreements
  if ($LASTEXITCODE -ne 0) { throw 'FFmpeg install failed. Download from https://www.gyan.dev/ffmpeg/builds/ and place ffmpeg.exe here.' }
  $link = "$env:LOCALAPPDATA\Microsoft\WinGet\Links\ffmpeg.exe"
  if (Test-Path $link) { Copy-Item $link '.\ffmpeg.exe' -Force }
}
if (!(Test-Path '.\ViGEmClient.dll')) {
  $answer = Read-Host 'Install optional Xbox virtual controller dependency? (y/N)'
  if ($answer -match '^[yY]$') {
    if (!(Get-Command py -ErrorAction SilentlyContinue)) { Write-Warning 'Install Python 3 x64 from python.org first, then rerun this script.' }
    else {
      $temp = Join-Path $env:TEMP ('tvbridge-' + [guid]::NewGuid())
      $env:VGAMEPAD_SKIP_VIGEMBUS_INSTALL = 'true'
      try {
        py -3 -m pip install --target $temp vgamepad==0.1.0
        if ($LASTEXITCODE -ne 0) { throw 'vgamepad installation failed' }
        Copy-Item (Join-Path $temp 'vgamepad\win\vigem\client\x64\ViGEmClient.dll') '.\ViGEmClient.dll' -Force
      } finally { Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue; Remove-Item Env:VGAMEPAD_SKIP_VIGEMBUS_INSTALL -ErrorAction SilentlyContinue }
      Write-Host 'If ViGEmBus is not installed, install the signed driver from https://github.com/nefarius/ViGEmBus/releases/latest .'
    }
  }
}
Write-Host 'Done. Reopen your terminal / start TVBridge.exe. Allow firewall access on PRIVATE networks only.'
