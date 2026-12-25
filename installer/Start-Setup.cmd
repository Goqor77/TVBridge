@echo off
setlocal
cd /d "%~dp0"
echo TVBridge 0.4.6 - Setup diagnostic mode
"%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe" -NoLogo -NoProfile -STA -ExecutionPolicy Bypass -File "%~dp0Launch-Setup.ps1"
set "rc=%errorlevel%"
echo.
echo Setup exit code: %rc%
echo Logs: %LOCALAPPDATA%\TVBridge\Logs
pause
exit /b %rc%
