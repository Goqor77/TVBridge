$ErrorActionPreference = 'Stop'
if ($env:LOCALAPPDATA) { $dir = Join-Path $env:LOCALAPPDATA 'TVBridge\Logs' } else { $dir = Join-Path $env:TEMP 'TVBridge\Logs' }
$log = Join-Path $dir 'Setup.log'
$transcript = $false
$code = 0
try {
    [void](New-Item -ItemType Directory -Path $dir -Force)
    try { Start-Transcript -LiteralPath $log -Force | Out-Null; $transcript=$true } catch { Write-Warning $_.Exception.Message }
    Write-Host 'TVBridge 0.9.5 setup bootstrap'
    Write-Host "PowerShell version: $($PSVersionTable.PSVersion)"
    Write-Host "Apartment: $([Threading.Thread]::CurrentThread.GetApartmentState())"
    Write-Host "Log: $log"
    & (Join-Path $PSScriptRoot 'setup.ps1')
} catch {
    $code=1
    $message = ($_ | Format-List * -Force | Out-String) + "`r`n" + $_.ScriptStackTrace
    Write-Host $message -ForegroundColor Red
    if (!$transcript) { try { Add-Content -LiteralPath $log -Value $message -Encoding UTF8 } catch {} }
    try { Add-Type -AssemblyName System.Windows.Forms; [void][System.Windows.Forms.MessageBox]::Show("Ошибка запуска мастера / Setup startup error:`r`n$($_.Exception.Message)`r`n`r`n$log", 'TVBridge Setup') } catch {}
} finally {
    if ($transcript) { try { Stop-Transcript | Out-Null } catch {} }
}
exit $code
