# TVBridge 0.9.5 — настройка обновлений
Hamato Yoshi

## Что нужно сделать один раз
Нужны Python 3, OpenSSL, Android Studio / SDK 35 и Gradle 8.9. Для публикации удобно создать отдельный публичный репозиторий GitHub (не MoneraCalc), например TVBridge. Используйте только свой репозиторий и доверенный ключ. Пока адрес и ключ не настроены, загрузок нет.

### 1. Создайте ключ подписания списка релизов
В терминале (OpenSSL из доверенной установки):
```
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:3072 -out tvbridge-release-private.pem
```
Храните этот приватный ключ вне папки проекта, не публикуйте в GitHub или архиве. Сделайте защищённую резервную копию. Этот ключ отличается от ключа подписи APK. При утрате ключа нельзя доверенно обновлять существующие клиенты без их ручной перенастройки.

В корне распакованного проекта выполните, заменив OWNER и REPO на свои:
```
python release-tools/release.py configure --key PATH_TO_PRIVATE_KEY --manifest-url https://github.com/OWNER/REPO/releases/latest/download/update.json --auto-check
```
Получатся публичные конфигурации `update-config.json` и `android/app/src/main/assets/update-config.json`. Только эти публичные конфигурации можно публиковать. Без `--auto-check` проверки запускаются вручную. Не изменяйте публичный ключ из недоверенного источника. Скопируйте корневой `update-config.json` в `%LOCALAPPDATA%\TVBridge\update-config.json` на Windows. Android-конфигурация встраивается в APK при его сборке. Первый APK с этой конфигурацией нужно установить вручную.

### 2. Стабильная подпись Android
Если предыдущий APK был собран в Android Studio как debug, используйте тот же `debug.keystore` с того же компьютера для следующего APK (обычно `%USERPROFILE%\.android\debug.keystore`). Не используйте чужой или общедоступный debug-ключ для публичного проекта. Для личного использования на своём ТВ можно сохранить текущий собственный ключ; для публичных релизов предпочтителен отдельный защищённый release-ключ. При переходе на другой ключ Android не позволяет установить APK поверх старого: сначала сохраните нужные параметры и ключ сопряжения, удалите старый APK и выполните привязку заново. Не обещается перенос настроек между разными подписями.

Сборка с тем же ключом: Android Studio → Build → Generate Signed App Bundle or APK → APK → выберите прежний keystore и alias. Либо используйте `TVB_KEYSTORE`, `TVB_STORE_PASSWORD`, `TVB_KEY_ALIAS`, `TVB_KEY_PASSWORD` в окружении Gradle и `gradle :app:assembleRelease` из папки android. Не записывайте пароли в проект. Встроенная GitHub Actions `android-release.yml` собирает подписанный APK при ручном запуске с четырьмя секретами (первый — `TVB_KEYSTORE_B64`, остальные пароли/alias как выше). Публичный файл assets/update-config.json должен быть в репозитории. Debug workflow оставлен для обычного тестирования, не публикуйте его APK как обновление без проверки подписи. Секреты не настроены автоматически.

### 3. Публикация новых версий
Для каждого релиза увеличивайте номер версии в Go, Android versionName и versionCode, и версию Setup. Сборка Windows: `powershell -File .\Build-Windows.ps1` (Go 1.23+). Соберите APK с прежней подписью и проверьте `apksigner verify --print-certs`. Например для будущей версии 1.0.0 с versionCode 24 назовите файлы `TVBridge-Setup.exe` и `TVBridge-Android.apk`. Сгенерируйте подписанный манифест (пример команды в одну строку):
```
python release-tools/release.py sign --key PATH_TO_PRIVATE_KEY --version 1.0.0 --android-code 24 --windows TVBridge-Setup.exe --android TVBridge-Android.apk --windows-url https://github.com/OWNER/REPO/releases/download/v1.0.0/TVBridge-Setup.exe --android-url https://github.com/OWNER/REPO/releases/download/v1.0.0/TVBridge-Android.apk --notes "Описание изменений" --output update.json
```
Загрузите все три файла в один релиз с тегом `v1.0.0` и отметьте его Latest. Можно через веб-интерфейс GitHub Releases или `gh release create v1.0.0 TVBridge-Setup.exe TVBridge-Android.apk update.json --latest --repo OWNER/REPO` после входа в GitHub CLI. Это пример будущего релиза, не опубликованный релиз 1.0.0. Манифест должен точно соответствовать собранным файлам; не заменяйте файлы после подписания. Не публикуйте приватные ключи.

### 4. Использование
Windows: откройте окно через трей, нажмите «Обновления / Updates», прочитайте список изменений, подтвердите загрузку и запуск Setup. При подтверждении хост закрывается. Завершите обычный мастер установки. Если отказались от установки, снова запустите TVBridge. Настройки хранятся отдельно. Скачанный установщик остаётся в каталоге `update-*` под `%LOCALAPPDATA%\TVBridge`, можно удалить после установки.

Android TV: главная страница → «Обновления TVBridge» → «Проверить обновления». Подтвердите загрузку. Если требуется, разрешите установку из TVBridge в системных настройках, вернитесь и выберите «Установить скачанное обновление». Подтвердите системную установку. На некоторых устройствах установщик может быть запрещён администратором или прошивкой; тогда установите проверенный APK вручную. Не отключайте Play Protect.

Проверки работают локально. RSA-подпись защищает подлинность манифеста, SHA-256 — содержимое файла, HTTPS — соединение. Установщик Windows не имеет подписи Authenticode, цифровая подпись манифеста не заменяет её. Нет фоновой тихой установки или автоматического отката. Реальные Windows/TV установки пока не тестировались.
