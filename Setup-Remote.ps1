# Run as administrator, after connecting the official Tailscale client on both devices.
# The rule applies ONLY to TVBridge on the Tailscale interface and the TV's VPN IP.
# No router configuration or public port forwarding is performed.
param([Parameter(Mandatory=$true)][string]$TVAddress)
$ErrorActionPreference = 'Stop'
$parsed = $null
if (![System.Net.IPAddress]::TryParse($TVAddress,[ref]$parsed) -or $parsed.AddressFamily -ne [System.Net.Sockets.AddressFamily]::InterNetwork) { throw 'Enter the Tailscale IPv4 of your TV.' }
$b = $parsed.GetAddressBytes()
if ($b[0] -ne 100 -or $b[1] -lt 64 -or $b[1] -gt 127) { throw 'Expected Tailscale IPv4 (100.64.0.0/10).' }
$adapter = @(Get-NetAdapter | Where-Object { $_.Name -match 'Tailscale' -and $_.Status -eq 'Up' })
if ($adapter.Count -ne 1) { throw 'Connect Tailscale on Windows first. Expected one active Tailscale adapter.' }
$addresses = @(Get-NetIPAddress -InterfaceIndex $adapter[0].ifIndex -AddressFamily IPv4 | Where-Object { $parts = $_.IPAddress.Split('.'); $parts[0] -eq '100' -and [int]$parts[1] -ge 64 -and [int]$parts[1] -le 127 })
if ($addresses.Count -ne 1) { throw 'Tailscale IPv4 not found.' }
$exe = (Resolve-Path (Join-Path $PSScriptRoot 'TVBridge.exe')).Path
$rule = 'TVBridge-Remote-TV'
# Create replacement before removing previous rule so failure does not remove working access.
$new = New-NetFirewallRule -Name ($rule+'-'+[guid]::NewGuid()) -DisplayName 'TVBridge - Tailscale TV' -Direction Inbound -Action Allow -Protocol TCP -LocalPort '47990','48080-48089' -Program $exe -InterfaceAlias $adapter[0].Name -LocalAddress $addresses[0].IPAddress -RemoteAddress $parsed.ToString() -Profile Any
Get-NetFirewallRule -Name "$rule-*" -ErrorAction SilentlyContinue | Where-Object { $_.Name -ne $new.Name } | Remove-NetFirewallRule
Write-Host "PC VPN address: $($addresses[0].IPAddress)"
Write-Host 'Enter that address and the pairing key in TVBridge on TV. Keep Tailscale and TVBridge running.'
Write-Host 'Existing broader firewall rules are not changed; review them separately. Never forward TVBridge ports on the router.'
