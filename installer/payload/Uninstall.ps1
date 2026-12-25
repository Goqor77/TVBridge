$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Windows.Forms
$dir=$PSScriptRoot
$reg='HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\TVBridge'
$ru=$false
try {$ru=((Get-ItemProperty -LiteralPath $reg).SetupLanguage -eq 'ru')}catch{}
function T($en,$r){if($ru){$r}else{$en}}
function Say($s){[void][Windows.Forms.MessageBox]::Show($s,'TVBridge')}
try{
 $p=Get-ItemProperty -LiteralPath $reg
 if($p.InstallLocation -ne $dir -or !(Test-Path -LiteralPath (Join-Path $dir '.tvbridge-install'))){throw 'Installation identity mismatch.'}
 $ans=[Windows.Forms.MessageBox]::Show((T 'Remove TVBridge? Your games, relay configuration and shared drivers will be kept.' 'Удалить TVBridge? Список игр, настройки сервера и общие драйверы сохранятся.'),'TVBridge',[Windows.Forms.MessageBoxButtons]::YesNo,[Windows.Forms.MessageBoxIcon]::Question)
 if($ans -ne [Windows.Forms.DialogResult]::Yes){exit 0}
 foreach($proc in @(Get-Process TVBridge -ErrorAction SilentlyContinue)){if($proc.Path -eq (Join-Path $dir 'TVBridge.exe')){Stop-Process -Id $proc.Id -ErrorAction Stop; $proc.WaitForExit(5000)|Out-Null}}
 $warn=$false
 if($p.FirewallInstalled -eq 1){
  $code="`$ErrorActionPreference='Stop'; try { Get-NetFirewallRule -Name 'TVBridge-Setup-LAN-TCP','TVBridge-Setup-LAN-UDP' -ErrorAction SilentlyContinue | Remove-NetFirewallRule -ErrorAction Stop; exit 0 } catch { exit 1 }"
  $enc=[Convert]::ToBase64String([Text.Encoding]::Unicode.GetBytes($code))
  try{$q=Start-Process -FilePath "$PSHOME\powershell.exe" -Verb RunAs -ArgumentList @('-NoProfile','-WindowStyle','Hidden','-EncodedCommand',$enc) -PassThru -Wait; if($q.ExitCode -ne 0){$warn=$true}}catch{$warn=$true}
 }
 foreach($folder in @([Environment]::GetFolderPath('DesktopDirectory'),[Environment]::GetFolderPath('Programs'),[Environment]::GetFolderPath('Startup'))){
  $link=Join-Path $folder 'TVBridge.lnk'; if(Test-Path -LiteralPath $link){$sh=New-Object -ComObject WScript.Shell; if($sh.CreateShortcut($link).TargetPath -eq (Join-Path $dir 'TVBridge.exe')){Remove-Item -LiteralPath $link -Force}}
 }
 foreach($name in @('TVBridge.exe','README_RU.md','README_REMOTE.md','Setup-Dependencies.ps1','Setup-Remote.ps1','Configure-Relay.ps1','games.example.json','remote.example.json','ffmpeg.exe','ViGEmClient.dll','.tvbridge-install')){
  $file=Join-Path $dir $name; if(Test-Path -LiteralPath $file -PathType Leaf){Remove-Item -LiteralPath $file -Force}
 }
 Remove-Item -LiteralPath $reg -Force
 if($warn){Say (T 'Removed. Firewall rules could not be removed; ask an administrator to remove TVBridge-Setup-LAN-TCP and TVBridge-Setup-LAN-UDP.' 'Программа удалена. Правила брандмауэра не удалены: администратор может удалить TVBridge-Setup-LAN-TCP и TVBridge-Setup-LAN-UDP.')}else{Say (T 'TVBridge removed. Personal configuration was kept.' 'TVBridge удалён. Личные настройки сохранены.')}
 Remove-Item -LiteralPath $MyInvocation.MyCommand.Path -Force
 if(@(Get-ChildItem -LiteralPath $dir -Force).Count -eq 0){Remove-Item -LiteralPath $dir -Force}
}catch{Say $_.Exception.Message; exit 1}
