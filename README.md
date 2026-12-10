# Devcheck

[🇬🇧 English](#english) | [🇷🇺 Русский](#russian)

---

<a id="english"></a>

## English

Portable diagnostics for PCs, laptops, Android and Android TV.
Prepare the toolkit once on a disk or USB drive. Diagnostics do not download dependencies, install packages or automatically elevate privileges.
The graphical toolkit builder is written in Go + Fyne.

### Preparing the toolkit

```sh
./start.sh
```

On Windows, double-click `start.bat`; on macOS, use `start.command`. The launcher selects a prebuilt executable from [installers/](installers/README.md).

The installer embeds seven diagnostic binaries, profiles and launcher scripts.
Neither Python nor Go is required to run it.
In the GUI, select a profile, operating systems, architectures, modules, the destination directory and, optionally, the tool cache. To use the existing project cache, select `tools/`.
The builder does not format USB drives or overwrite existing directories.

Use the RU / EN selector in the window header to switch the interface language. The selected language is remembered. The CLI uses the same Go engine; add `--lang en` or `--lang ru` to choose the message language:

```sh
./start.sh --list
./start.sh --profile full --plan
./start.sh --profile linux --arch amd64 --out /media/usb/devcheck
./start.sh --profile desktop --arch amd64 --cache "$PWD/tools" --offline --out dist/desktop
./start.sh --verify dist/desktop
```

The installer can also be run directly with the same arguments.
On Windows, pass the same arguments to `start.bat`.
Use `--os linux,windows10,windows11 --modules system,hardware,network` to specify a custom combination.
`--offline` disables tool downloads.
`--allow-incomplete` saves an explicitly marked partial toolkit and returns a nonzero exit code. Verification of an incomplete toolkit fails.

### Diagnostics

Run from the relevant OS directory inside the prepared toolkit:

- Linux: `sh diagnostic.sh`; x86, x64, ARM64, ARMv7.
- Windows 10/11: `diagnostic.bat` or `diagnostic.ps1`; x86, x64, ARM64.
- Android via ADB: `sh android.sh` or `android.bat`; use `-serial SERIAL` for multiple devices and `-adb PATH` if needed. USB debugging must be authorized.
- `-raw` includes additional logs; for a full Android dump, run `adb bugreport report.zip` separately.
- Elevated privileges enable additional checks. Do not elevate privileges when running from media writable by untrusted users.

Results: `reports/<run>/report.json`, `report.txt`, `report.html`, and original dumps in `raw/`.
The `ok` status means successful data collection, not healthy hardware.
Reports may contain personal information. The SH/BAT fallback produces TXT only.

### Components and compatibility

`installer/assets/profiles.json` defines profiles and supported combinations.
`installer/assets/dependencies.json` lists portable tool sources.
The builder records versions, sources and SHA-256 file hashes in manifests.
Debian packages are downloaded with apt-get and extracted with dpkg-deb;
preparing Windows smartctl requires 7-Zip. Known archive hashes are checked automatically. If no pinned hash is available, the builder downloads over HTTPS and records the actual SHA-256, without independently verifying the archive against a known hash. `--adb-sha256 HASH` is optional in the CLI.
Comply with third-party licenses when distributing components.

Portable tools are searched for alongside the toolkit, then in PATH.
BusyBox replaces some missing Linux commands. Dynamically linked Debian packages
may require compatible libraries. SHA-256 verification confirms file integrity,
but does not guarantee compatibility with every PC.

Linux has been tested on real hardware. Windows binaries have been compiled
but not tested at runtime; individual SMART checks on Windows are not implemented.
Windows 7, macOS, iOS, routers, bootable images and stress tests are not yet complete.
The dependency catalog provides ADB for Linux and Windows x64.
Modules determine toolkit contents but do not yet restrict the checks performed.

### Development

```sh
go test ./...
(cd installer && go test -tags cli ./...)
./scripts/build-diagnostics.sh  # local diagnostic toolkit in dist/diagnostics/
./scripts/build-installer.sh --cli-only
./scripts/build-installer.sh    # GUI in installers/
./scripts/build-all.sh          # all desktop targets with available toolchains
```

Building the Linux GUI requires a C compiler and OpenGL/X11 headers.
Windows requires MinGW. See https://docs.fyne.io/started/quick/.
The current Debian development environment uses a local sysroot in
`.installer-build/sysroot/` without installing system packages.
The Linux GUI depends on system graphics libraries. For cross-builds, specify `--target OS-ARCH` and provide a suitable C compiler through `CC`. The macOS workflow builds both Intel and Apple Silicon versions. See [installer availability](installers/README.md).

APK sources are in `android/`. JDK 17, Gradle 8.9 and Android SDK 35 are required.
From the `android` directory, run `gradle :app:assembleDebug`.
The APK has not been built and API 19+ compatibility has not been tested.

GUI executables in `installers/` are tracked in Git. `dist/`, `tools/`, `reports/` and generated diagnostic payloads are excluded from Git. A license for the project's own code has not been selected yet.

---

<a id="russian"></a>

## Русский

Переносимая диагностика ПК, ноутбуков, Android и Android TV.
Комплект подготавливается один раз на диске или флешке; диагностика
не скачивает зависимости, не устанавливает пакеты и не повышает права автоматически.
Отдельный графический сборщик написан на Go + Fyne.

### Подготовка комплекта

```sh
./start.sh
```

В Windows запустите `start.bat`, в macOS — `start.command`. Скрипт автоматически выбирает готовый бинарник из [installers/](installers/README.md).

В готовом установщике уже находятся семь диагностических бинарников,
профили и скрипты запуска. Python и Go для его запуска не нужны.
В GUI выберите профиль, ОС, архитектуры, модули, каталог комплекта
и при необходимости папку хранения скачанных программ. Для уже скачанных программ проекта укажите `tools/`.
Сборщик не форматирует флешку и не перезаписывает существующий каталог.

Переключатель RU / EN в шапке окна меняет язык интерфейса и запоминает выбор. Тот же Go-движок используется в CLI; язык сообщений можно задать флагом `--lang en` или `--lang ru`:

```sh
./start.sh --list
./start.sh --profile full --plan
./start.sh --profile linux --arch amd64 --out /media/usb/devcheck
./start.sh --profile desktop --arch amd64 --cache "$PWD/tools" --offline --out dist/desktop
./start.sh --verify dist/desktop
```

Можно запускать установщик напрямую с теми же аргументами.
В Windows те же аргументы принимает `start.bat`.
`--os linux,windows10,windows11 --modules system,hardware,network`
задаёт собственную комбинацию. `--offline` запрещает загрузку утилит.
`--allow-incomplete` сохраняет частичный комплект с явной пометкой
и ненулевым кодом выхода. Проверка неполного комплекта не проходит.

### Диагностика

Из каталога соответствующей ОС внутри готового комплекта:

- Linux: `sh diagnostic.sh`; x86, x64, ARM64, ARMv7.
- Windows 10/11: `diagnostic.bat` или `diagnostic.ps1`; x86, x64, ARM64.
- Android через ADB: `sh android.sh` или `android.bat`, при нескольких
  устройствах — `-serial SERIAL`, при необходимости — `-adb PATH`.
  USB-отладка должна быть разрешена.
- `-raw` включает дополнительные журналы; для полного дампа Android
  можно отдельно выполнить `adb bugreport report.zip`.
- С повышенными правами доступны дополнительные проверки.
  Не повышайте права при запуске с носителя, доступного посторонним на запись.

Результаты: `reports/<запуск>/report.json`, `report.txt`, `report.html`,
исходные дампы в `raw/`. Статус `ok` означает успешный сбор данных,
а не исправность оборудования. Отчёты могут содержать персональные сведения.
SH/BAT-резерв формирует только TXT.

### Состав и совместимость

`installer/assets/profiles.json` — профили и поддерживаемые комбинации.
`installer/assets/dependencies.json` — источники переносимых утилит.
Сборщик сохраняет версии, источники и SHA-256 файлов в манифестах.
Debian-пакеты загружаются через apt-get и извлекаются через dpkg-deb;
Windows smartctl при подготовке требует 7-Zip. Известные контрольные суммы проверяются автоматически. Если эталонная сумма не задана, архив скачивается по HTTPS, а фактический SHA-256 сохраняется без независимой сверки с эталоном. В CLI можно дополнительно указать `--adb-sha256 HASH`.
При распространении сторонних компонентов соблюдайте их лицензии.

Переносимые утилиты ищутся рядом с комплектом, затем в PATH.
Некоторые отсутствующие команды Linux заменяет BusyBox. Динамические
Debian-пакеты могут требовать совместимые библиотеки. Проверка SHA-256
подтверждает целостность файлов, но не гарантирует работу на каждом ПК.

Linux проверен на реальном ПК. Windows-бинарники проверены компиляцией;
индивидуальный SMART Windows ещё не реализован. Windows 7, macOS, iOS,
роутеры, загрузочные образы и нагрузочные тесты пока не завершены.
ADB в каталоге зависимостей доступен для Linux и Windows x64.
Модули определяют состав комплекта, но пока не ограничивают выполняемые проверки.

### Разработка

```sh
go test ./...
(cd installer && go test -tags cli ./...)
./scripts/build-diagnostics.sh  # локальная диагностика в dist/diagnostics/
./scripts/build-installer.sh --cli-only
./scripts/build-installer.sh    # GUI в installers/
./scripts/build-all.sh          # все цели с доступными компиляторами
```

Для компиляции GUI на Linux нужны C-компилятор и заголовки OpenGL/X11.
Для Windows — MinGW. См. https://docs.fyne.io/started/quick/.
На текущем Debian используется локальный sysroot в `.installer-build/sysroot/`
без установки системных пакетов. Готовый Linux GUI зависит от системных
графических библиотек. Для кросс-компиляции укажите `--target OS-ARCH` и подходящий компилятор в `CC`. Для macOS есть отдельный процесс сборки Intel и Apple Silicon. См. [готовые установщики](installers/README.md).

APK: исходники в `android/`. Требуются JDK 17, Gradle 8.9, Android SDK 35.
Из каталога `android`: `gradle :app:assembleDebug`.
APK пока не собран и совместимость API 19+ не проверена.

Готовые GUI-бинарники в `installers/` хранятся в Git. `dist/`, `tools/`, `reports/` и сгенерированные диагностические бинарники исключены из Git. Лицензия на собственный код пока не выбрана.
