param([string]$Relay)
$ErrorActionPreference = 'Stop'
if (!$Relay) { $Relay = Read-Host 'Public relay hostname (example: relay.example.com)' }
if ($Relay -notmatch '^[A-Za-z0-9.-]+(:[0-9]{1,5})?$') { throw 'Enter hostname[:port], without https:// or path.' }
$json = @{relay=$Relay} | ConvertTo-Json -Compress
[System.IO.File]::WriteAllText((Join-Path $PSScriptRoot 'remote.json'), $json, (New-Object System.Text.UTF8Encoding($false)))
Write-Host 'Saved remote.json. Restart TVBridge.exe. Copy the relay/ID and pairing key from the dashboard.'
