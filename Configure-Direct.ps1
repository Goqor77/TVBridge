param([string]$Address)
$ErrorActionPreference = 'Stop'
if (!$Address) { $Address = Read-Host 'Public hostname or IPv4 and external port (example: my-pc.example:48100)' }
if ($Address -notmatch '^([A-Za-z0-9.-]+):([0-9]{1,5})$') { throw 'Enter hostname:port or IPv4:port (without https:// or path).' }
$hostName=$Matches[1];$portNumber=[int]$Matches[2]
if ($portNumber -lt 1 -or $portNumber -gt 65535 -or $Matches[2] -ne [string]$portNumber) { throw 'Invalid port.' }
foreach($label in $hostName.Split('.')){if($label.Length -lt 1 -or $label.Length -gt 63 -or $label.StartsWith('-') -or $label.EndsWith('-')){throw 'Invalid hostname.'}}
if ($hostName.Length -gt 253) { throw 'Invalid hostname.' }
$json = @{address=$Address} | ConvertTo-Json -Compress
[IO.File]::WriteAllText((Join-Path $PSScriptRoot 'direct.json'), $json, (New-Object Text.UTF8Encoding($false)))
Write-Host 'Direct TLS configured. Restart TVBridge, then pair again on the trusted LAN.'
Write-Host 'No firewall or router rules were changed. Read README_REMOTE.md before enabling access.'
