$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot 'android')
if (!(Get-Command java -ErrorAction SilentlyContinue)) { throw 'Install JDK 17 and add it to PATH.' }
if (!(Get-Command gradle -ErrorAction SilentlyContinue)) { throw 'Install Gradle 8.9 or open the android folder in Android Studio.' }
if (!$env:ANDROID_HOME -and !$env:ANDROID_SDK_ROOT -and !(Test-Path 'local.properties')) { throw 'Install Android SDK Platform 35 and Build Tools 35.0.0; configure ANDROID_HOME or local.properties.' }
gradle --no-daemon :app:assembleDebug
if ($LASTEXITCODE -ne 0) { throw 'APK build failed.' }
Copy-Item 'app\build\outputs\apk\debug\app-debug.apk' (Join-Path $PSScriptRoot 'TVBridge-Android-TV-0.9.5.apk') -Force
Write-Host 'APK generated in project root.'
