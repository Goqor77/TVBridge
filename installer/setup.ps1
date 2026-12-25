$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName System.IO.Compression.FileSystem
Write-Host 'TVBridge: WinForms loaded.'
[Windows.Forms.Application]::EnableVisualStyles()
[Net.ServicePointManager]::SecurityProtocol=[Net.SecurityProtocolType]::Tls12
$script:ru=$true
$script:page=0
$script:busy=$false
$script:installed=$false
$script:warn=New-Object 'System.Collections.Generic.List[string]'
$reg='HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\TVBridge'
$prior=Get-ItemProperty -LiteralPath $reg -ErrorAction SilentlyContinue
function T($en,$r){if($script:ru){$r}else{$en}}
function C($hex){[Drawing.ColorTranslator]::FromHtml($hex)}
$form=New-Object Windows.Forms.Form
$form.Text='TVBridge 0.9.5 | Setup'; $form.ClientSize=New-Object Drawing.Size(680,490);$form.StartPosition='CenterScreen';$form.FormBorderStyle='FixedDialog';$form.MaximizeBox=$false;$form.BackColor=C '#101B33';$form.ForeColor=C '#E7EFFF';$form.Font=New-Object Drawing.Font('Segoe UI',10)
function Label($x,$y,$w,$h,$size=10){$v=New-Object Windows.Forms.Label;$v.Location=New-Object Drawing.Point($x,$y);$v.Size=New-Object Drawing.Size($w,$h);$v.Font=New-Object Drawing.Font('Segoe UI',$size);$form.Controls.Add($v);$v}
function Button($x,$y,$w,$h,$caption){$v=New-Object Windows.Forms.Button;$v.Location=New-Object Drawing.Point($x,$y);$v.Size=New-Object Drawing.Size($w,$h);$v.Text=$caption;$v.FlatStyle='Flat';$v.BackColor=C '#294C82';$v.ForeColor=C '#FFFFFF';$form.Controls.Add($v);$v}
function Check($y,$checked){$v=New-Object Windows.Forms.CheckBox;$v.Location=New-Object Drawing.Point(34,$y);$v.Size=New-Object Drawing.Size(605,28);$v.Checked=$checked;$form.Controls.Add($v);$v}
$brand=Label 30 18 620 27 13;$brand.Text='TVBRIDGE  /  REMOTE CONNECT 0.9.5';$brand.ForeColor=C '#9BC2FF'
$title=Label 30 57 620 48 25
$sub=Label 34 112 610 50 11
$lang=New-Object Windows.Forms.ComboBox;$lang.DropDownStyle='DropDownList';$lang.Location=New-Object Drawing.Point(34,183);$lang.Size=New-Object Drawing.Size(300,30);[void]$lang.Items.Add('Русский');[void]$lang.Items.Add('English');$lang.SelectedIndex=0;$form.Controls.Add($lang)
$path=New-Object Windows.Forms.TextBox;$path.Location=New-Object Drawing.Point(34,164);$path.Size=New-Object Drawing.Size(485,28);$path.Text=Join-Path $env:LOCALAPPDATA 'Programs\TVBridge'; if($prior -and $prior.InstallLocation){$path.Text=$prior.InstallLocation};$form.Controls.Add($path)
$browse=Button 530 160 112 30 '...'
$ff=Check 204 $true;$pad=Check 236 $true;$fw=Check 268 $true;$desktop=Check 300 $true;$startup=Check 332 (Test-Path -LiteralPath (Join-Path ([Environment]::GetFolderPath('Startup')) 'TVBridge.lnk'));$launch=Check 364 $true
$progress=New-Object Windows.Forms.ProgressBar;$progress.Location=New-Object Drawing.Point(34,180);$progress.Size=New-Object Drawing.Size(610,20);$form.Controls.Add($progress)
$details=Label 34 218 610 185 10
$back=Button 30 436 125 34 'Назад';$cancel=Button 394 436 115 34 'Отмена';$next=Button 520 436 125 34 'Далее';$form.AcceptButton=$next
$opts=@($path,$browse,$ff,$pad,$fw,$desktop,$startup,$launch)
function Render{
 $lang.Visible=($script:page -eq 0);foreach($v in $opts){$v.Visible=($script:page -eq 1)};$progress.Visible=($script:page -ge 2);$details.Visible=($script:page -ge 2)
 $back.Visible=($script:page -eq 1);$cancel.Visible=($script:page -lt 2);$next.Visible=(!$script:busy);$back.Text=T 'Back' 'Назад';$cancel.Text=T 'Cancel' 'Отмена'
 switch($script:page){0{$title.Text=T 'Welcome to TVBridge' 'Добро пожаловать';$sub.Text=T 'Choose the language for the installation wizard.' 'Выберите язык мастера установки.';$next.Text=T 'Next' 'Далее'}
 1{$title.Text=T 'Installation options' 'Настройка установки';$sub.Text=T 'Choose a folder and components. Downloads need internet; driver and firewall may request administrator approval.' 'Выберите папку и компоненты. Для загрузок нужен интернет; драйвер и брандмауэр могут запросить права администратора.';$browse.Text=T 'Browse...' 'Обзор...';$ff.Text=T 'Install FFmpeg (video; online download)' 'Установить FFmpeg (видео; загрузка из интернета)';$pad.Text=T 'Install virtual Xbox gamepad (driver + client DLL)' 'Установить виртуальный Xbox-геймпад (драйвер и DLL)';$fw.Text=T 'Allow TVBridge on private local networks only' 'Разрешить TVBridge только в частной локальной сети';$desktop.Text=T 'Create desktop shortcut' 'Создать ярлык на рабочем столе';$startup.Text=T 'Start TVBridge at Windows sign-in' 'Запускать TVBridge при входе в Windows';$launch.Text=T 'Launch TVBridge after installation' 'Запустить TVBridge после установки';$next.Text=T 'Install' 'Установить'}
 2{$title.Text=T 'Installing TVBridge' 'Установка TVBridge';$sub.Text=T 'Installing selected components. Do not close this window.' 'Устанавливаются выбранные компоненты. Не закрывайте окно.'}
 3{$title.Text=T 'Installation complete' 'Установка завершена';$sub.Text=T 'Your computer is ready to configure TVBridge.' 'Можно перейти к настройке TVBridge на ПК.';$next.Text=T 'Finish' 'Готово'}
 4{$title.Text=T 'Installation interrupted' 'Установка прервана';$sub.Text=T 'Review the error and run Setup again.' 'Проверьте ошибку и повторите запуск Setup.';$next.Text=T 'Close' 'Закрыть'} }
 $form.Refresh()
}
function Step($pct,$s){Write-Host ("[{0}%] {1}" -f $pct,$s);$progress.Value=$pct;$details.Text=$s;$form.Refresh();[Windows.Forms.Application]::DoEvents()}
function Download($url,$sha,$name){
 $dest=Join-Path $PSScriptRoot $name;$wc=New-Object Net.WebClient
 try{$wc.DownloadFileAsync([Uri]$url,$dest);while($wc.IsBusy){[Windows.Forms.Application]::DoEvents();Start-Sleep -Milliseconds 100};if(!(Test-Path -LiteralPath $dest)){throw 'Download failed.'};if((Get-FileHash -LiteralPath $dest -Algorithm SHA256).Hash -ne $sha){throw "Download integrity check failed: $name"};return $dest}finally{$wc.Dispose()}
}
function ExecWait($file,$arguments,$elevate=$false){
 if($elevate){$proc=Start-Process -FilePath $file -ArgumentList $arguments -Verb RunAs -PassThru}else{$proc=Start-Process -FilePath $file -ArgumentList $arguments -WindowStyle Hidden -PassThru}
 while(!$proc.HasExited){[Windows.Forms.Application]::DoEvents();Start-Sleep -Milliseconds 100};$proc.ExitCode
}
function Shortcut($folder,$enable,$exe,$arguments=""){$lnk=Join-Path $folder 'TVBridge.lnk';$sh=New-Object -ComObject WScript.Shell;if($enable){$l=$sh.CreateShortcut($lnk);$l.TargetPath=$exe;$l.Arguments=$arguments;$l.WorkingDirectory=[IO.Path]::GetDirectoryName($exe);$l.IconLocation="$exe,0";$l.Description='TVBridge Remote Play';$l.Save()}elseif(Test-Path -LiteralPath $lnk){if($sh.CreateShortcut($lnk).TargetPath -eq $exe){Remove-Item -LiteralPath $lnk -Force}}}
function ValidateDir{
 $d=[IO.Path]::GetFullPath($path.Text.Trim()).TrimEnd('\');if($d -notmatch '^[A-Za-z]:\\[^:]+$' -or $d.IndexOfAny([char[]]'"<>|?*') -ge 0){throw (T 'Choose a local installation folder.' 'Выберите локальную папку установки.')}
 if($prior -and $prior.InstallLocation -and $prior.InstallLocation -ne $d){throw (T 'Use the existing installation folder, or uninstall TVBridge first.' 'Используйте прежнюю папку установки или сначала удалите TVBridge.')}
 $cursor=$d;while($cursor){if(Test-Path -LiteralPath $cursor){$item=Get-Item -LiteralPath $cursor -Force;if(!$item.PSIsContainer -or ($item.Attributes -band [IO.FileAttributes]::ReparsePoint)){throw 'Unsafe installation path.'}};$parent=[IO.Path]::GetDirectoryName($cursor);if(!$parent -or $parent -eq $cursor){break};$cursor=$parent}
 if((Test-Path -LiteralPath $d) -and @(Get-ChildItem -LiteralPath $d -Force).Count -gt 0 -and !(Test-Path -LiteralPath (Join-Path $d '.tvbridge-install') -PathType Leaf)){throw (T 'Choose an empty folder or the current TVBridge installation.' 'Выберите пустую папку или текущую установку TVBridge.')}
 return $d
}
function Install{
 $d=ValidateDir;$script:page=2;$script:busy=$true;Render
 try{
  Step 5 (T 'Copying application...' 'Копирование приложения...')
  $exe=Join-Path $d 'TVBridge.exe';foreach($proc in @(Get-Process TVBridge -ErrorAction SilentlyContinue)){if($proc.Path -eq $exe){throw (T 'Exit TVBridge using the tray menu and try again.' 'Выберите «Выход» в системном трее TVBridge и повторите установку.')}}
  [void](New-Item -ItemType Directory -Path $d -Force);Set-Content -LiteralPath (Join-Path $d '.tvbridge-install') -Value 'TVBridge 0.9.5' -Encoding ASCII
  foreach($f in Get-ChildItem -LiteralPath (Join-Path $PSScriptRoot 'payload') -File){$dest=Join-Path $d $f.Name;if($f.Name -eq 'games.json' -and (Test-Path -LiteralPath $dest)){continue};Copy-Item -LiteralPath $f.FullName -Destination $dest -Force}
  $fwInstalled=0;if($prior -and $prior.FirewallInstalled -eq 1){$fwInstalled=1}
  [void](New-Item -Path $reg -Force)
  $uninstall='"'+$PSHOME+'\powershell.exe" -NoProfile -STA -WindowStyle Hidden -ExecutionPolicy Bypass -File "'+(Join-Path $d 'Uninstall.ps1')+'"'
  $vals=@{DisplayName='TVBridge';DisplayVersion='0.9.5';Publisher='Hamato Yoshi';InstallLocation=$d;DisplayIcon="$exe,0";UninstallString=$uninstall;SetupLanguage=$(if($script:ru){'ru'}else{'en'})}
  foreach($key in $vals.Keys){[void](New-ItemProperty -LiteralPath $reg -Name $key -Value $vals[$key] -PropertyType String -Force)}
  foreach($key in @('NoModify','NoRepair')){[void](New-ItemProperty -LiteralPath $reg -Name $key -Value 1 -PropertyType DWord -Force)}
  [void](New-ItemProperty -LiteralPath $reg -Name FirewallInstalled -Value $fwInstalled -PropertyType DWord -Force)
  Shortcut ([Environment]::GetFolderPath('Programs')) $true $exe;Shortcut ([Environment]::GetFolderPath('DesktopDirectory')) $desktop.Checked $exe;Shortcut ([Environment]::GetFolderPath('Startup')) $startup.Checked $exe '--background'
  if($ff.Checked -and !(Test-Path -LiteralPath (Join-Path $d 'ffmpeg.exe'))){try{
   Step 20 (T 'Downloading FFmpeg (large file)...' 'Загрузка FFmpeg (большой файл)...')
   $z=Download 'https://github.com/GyanD/codexffmpeg/releases/download/8.1.2/ffmpeg-8.1.2-full_build.zip' 'B8CDEFAB5F50590A076C27C2B56B0294A0E6154FADED28BA1BA05EBC4F801F57' 'ffmpeg.zip'
   $a=[IO.Compression.ZipFile]::OpenRead($z);try{$entry=$a.GetEntry('ffmpeg-8.1.2-full_build/bin/ffmpeg.exe');if(!$entry){throw 'FFmpeg missing in archive.'};$tmp=Join-Path $PSScriptRoot 'ffmpeg.exe';[IO.Compression.ZipFileExtensions]::ExtractToFile($entry,$tmp,$true);Copy-Item -LiteralPath $tmp -Destination (Join-Path $d 'ffmpeg.exe') -Force}finally{$a.Dispose()};Remove-Item -LiteralPath $z -Force
  }catch{Write-Warning ('FFmpeg: '+$_.Exception.Message);$script:warn.Add('FFmpeg: '+$_.Exception.Message)}}
  if($pad.Checked){try{
   Step 52 (T 'Installing virtual gamepad...' 'Установка виртуального геймпада...')
   if(!(Get-Service -Name ViGEmBus -ErrorAction SilentlyContinue)){
    $driver=Download 'https://github.com/nefarius/ViGEmBus/releases/download/v1.22.0/ViGEmBus_1.22.0_x64_x86_arm64.exe' '89220A7865076B342892F98865F3499FB7C4CFD673159E89D352C360FD014C6A' 'ViGEmBus.exe'
    $sig=Get-AuthenticodeSignature -LiteralPath $driver;if($sig.Status -ne 'Valid'){throw 'ViGEmBus signature validation failed.'}
    $exit=ExecWait $driver @('/exenoui','/qn','/norestart') $true;if($exit -notin @(0,3010,1641)){throw "ViGEmBus exit code $exit"};if($exit -in @(3010,1641)){$script:warn.Add((T 'Driver requires restart.' 'Драйвер требует перезагрузки.'))}
   }
   if(!(Test-Path -LiteralPath (Join-Path $d 'ViGEmClient.dll'))){
    $tgz=Download 'https://files.pythonhosted.org/packages/8a/54/0eaddc33f84247963af078f364b37153d09fcd6cdc398f243ec3e8842c56/vgamepad-0.1.0.tar.gz' '57f6bd01aec0c172947517fb782d150ef9b285f7f4d524c317374fa5c24a89de' 'vgamepad.tar.gz'
    $member='vgamepad-0.1.0/vgamepad/win/vigem/client/x64/ViGEmClient.dll';$tar=Join-Path $env:SystemRoot 'System32\tar.exe';if(!(Test-Path -LiteralPath $tar)){throw 'Windows tar.exe missing.'}
    & $tar -xzf $tgz -C $PSScriptRoot $member;if($LASTEXITCODE -ne 0){throw 'ViGEmClient extraction failed.'};Copy-Item -LiteralPath (Join-Path $PSScriptRoot $member) -Destination (Join-Path $d 'ViGEmClient.dll') -Force
   }
  }catch{Write-Warning ('ViGEm: '+$_.Exception.Message);$script:warn.Add('ViGEm: '+$_.Exception.Message)}}
  if($fw.Checked -or $fwInstalled -eq 1){try{
   Step 80 (T 'Configuring private network access...' 'Настройка доступа в частной сети...')
   $escaped=$exe.Replace("'","''");$code="`$ErrorActionPreference='Stop'; try { Get-NetFirewallRule -Name 'TVBridge-Setup-LAN-TCP','TVBridge-Setup-LAN-UDP' -ErrorAction SilentlyContinue | Remove-NetFirewallRule -ErrorAction Stop; "
   if($fw.Checked){$code+="New-NetFirewallRule -Name 'TVBridge-Setup-LAN-TCP' -DisplayName 'TVBridge private LAN TCP' -Direction Inbound -Action Allow -Program '$escaped' -Protocol TCP -LocalPort '47990','48080-48089' -RemoteAddress LocalSubnet -Profile Private | Out-Null; New-NetFirewallRule -Name 'TVBridge-Setup-LAN-UDP' -DisplayName 'TVBridge private LAN UDP' -Direction Inbound -Action Allow -Program '$escaped' -Protocol UDP -LocalPort 47991 -RemoteAddress LocalSubnet -Profile Private | Out-Null; "}
   $code+="exit 0 } catch { exit 1 }";$enc=[Convert]::ToBase64String([Text.Encoding]::Unicode.GetBytes($code));if($fw.Checked){[void](New-ItemProperty -LiteralPath $reg -Name FirewallInstalled -Value 1 -PropertyType DWord -Force)}
   $exit=ExecWait "$PSHOME\powershell.exe" @('-NoProfile','-WindowStyle','Hidden','-EncodedCommand',$enc) $true;if($exit -ne 0){throw 'Firewall rule setup failed.'};[void](New-ItemProperty -LiteralPath $reg -Name FirewallInstalled -Value ([int]$fw.Checked) -PropertyType DWord -Force)
  }catch{Write-Warning ('Firewall: '+$_.Exception.Message);$script:warn.Add('Firewall: '+$_.Exception.Message)}}
  $script:installed=$true;$script:page=3;$progress.Value=100;$details.Text=(T 'Installed in: ' 'Установлено в: ')+$d
  if($script:warn.Count -gt 0){$details.Text+="`r`n`r`n"+(T 'Some optional components need attention:' 'Некоторые компоненты требуют внимания:')+"`r`n"+($script:warn -join "`r`n")}
  if(!(Test-Path -LiteralPath (Join-Path $d 'ffmpeg.exe'))){$details.Text+="`r`n"+(T 'Video requires FFmpeg. Rerun Setup to install it.' 'Для видео нужен FFmpeg. Повторите Setup для его установки.');$launch.Checked=$false}
  $script:installedPath=$d
 }catch{Write-Warning ($_ | Out-String);$script:page=4;$details.Text=$_.Exception.Message}finally{$script:busy=$false;Render}
}
$lang.Add_SelectedIndexChanged({$script:ru=($lang.SelectedIndex -eq 0);Render})
$browse.Add_Click({$dlg=New-Object Windows.Forms.FolderBrowserDialog;$dlg.SelectedPath=$path.Text;if($dlg.ShowDialog($form) -eq [Windows.Forms.DialogResult]::OK){$path.Text=$dlg.SelectedPath};$dlg.Dispose()})
$back.Add_Click({$script:page=0;Render})
$cancel.Add_Click({$form.Close()})
$next.Add_Click({switch($script:page){0{$script:page=1;Render}1{try{Install}catch{[void][Windows.Forms.MessageBox]::Show($_.Exception.Message,'TVBridge Setup')}}3{if($launch.Checked){try{Start-Process -FilePath (Join-Path $script:installedPath 'TVBridge.exe') -WorkingDirectory $script:installedPath}catch{[void][Windows.Forms.MessageBox]::Show($_.Exception.Message,'TVBridge')}};$form.Close()}4{$form.Close()}}})
$form.Add_FormClosing({param($sender,$eventArgs) if($script:busy){$eventArgs.Cancel=$true}})
$form.Add_Shown({$form.Activate();$form.BringToFront();$form.TopMost=$false;Write-Host 'TVBridge: setup window displayed.'})
$form.TopMost=$true
Render
Write-Host 'TVBridge: opening installation window.'
try{[void]$form.ShowDialog()}finally{$form.Dispose()}
Write-Host 'TVBridge: setup window closed.' 
