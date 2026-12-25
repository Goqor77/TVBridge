$ErrorActionPreference='Stop'
$root=$PSScriptRoot
$env:GOOS='windows';$env:GOARCH='amd64';$env:CGO_ENABLED='0'
Push-Location (Join-Path $root 'host')
try { go build -ldflags '-s -w -H=windowsgui' -o (Join-Path $root 'TVBridge.exe') .; if($LASTEXITCODE -ne 0){throw 'Host build failed'} } finally { Pop-Location }
$payload=Join-Path $root 'installer\payload'
foreach($f in @('TVBridge.exe','README_RU.md','README_REMOTE.md','README_UPDATES.md','Configure-Direct.ps1','Configure-Relay.ps1','Setup-Dependencies.ps1','Setup-Remote.ps1','direct.example.json','remote.example.json','games.json','games.example.json')){Copy-Item (Join-Path $root $f) $payload -Force}
Push-Location (Join-Path $root 'installer')
try { go build -ldflags '-s -w -H=windowsgui' -o (Join-Path $root 'TVBridge_0.9.5_Setup.exe') .; if($LASTEXITCODE -ne 0){throw 'Setup build failed'} } finally { Pop-Location }
