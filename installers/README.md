# Prebuilt GUI installers / Готовые графические установщики

Start from the repository root / Запускайте из корня репозитория:

- Linux: `./start.sh`
- Windows: `start.bat`
- macOS: `start.command` or `./start.sh`

The launchers select a binary by the host OS and architecture. They never
download or compile an installer. A missing executable means that the target
has not been built yet.

Скрипты выбирают бинарник по ОС и архитектуре устройства запуска. Они ничего
не скачивают и не компилируют. Если нужного файла нет, сборка для этой платформы
ещё не готова.

Each installer contains the same diagnostic payload, regardless of the host.
The installer host platform and supported diagnostic targets are different concepts.
Linux requires compatible system graphics libraries. Windows builds target
Windows 10/11, not Windows 7. macOS executables may require normal system
approval for software without Developer ID notarization.

Каждый установщик содержит одинаковый набор диагностических бинарников.
ОС компьютера подготовки и ОС диагностируемого устройства — разные вещи.
Linux требует совместимых графических библиотек. Windows-установщики рассчитаны
на Windows 10/11, а не Windows 7. Для macOS может потребоваться штатное разрешение
на запуск приложения без нотариального заверения Developer ID.

Build one target / Сборка одной платформы:

```sh
sh scripts/build-installer.sh --target linux-amd64
```

Build all targets with available toolchains / Все цели с доступными компиляторами:

```sh
sh scripts/build-all.sh
```

For macOS, use the manual **Build macOS installers** GitHub Actions workflow
or a Mac with Xcode command-line tools. Cross-compiling other platforms
requires the corresponding C compiler and graphics development libraries.

## Available binaries / Готовые бинарники
| OS / ОС | CPU | File / Файл | Size / Размер |
|---|---|---|---:|
| Linux | x86 | [`devcheck-installer-linux-386`](devcheck-installer-linux-386) | 49.2 MiB |
| Linux | x64 | [`devcheck-installer-linux-amd64`](devcheck-installer-linux-amd64) | 48.3 MiB |
| Linux | ARM64 | [`devcheck-installer-linux-arm64`](devcheck-installer-linux-arm64) | 48.8 MiB |
| Linux | ARMv7 | [`devcheck-installer-linux-armv7`](devcheck-installer-linux-armv7) | 47.9 MiB |
| Windows 10/11 | x86 | [`devcheck-installer-windows-386.exe`](devcheck-installer-windows-386.exe) | 47.7 MiB |
| Windows 10/11 | x64 | [`devcheck-installer-windows-amd64.exe`](devcheck-installer-windows-amd64.exe) | 48.0 MiB |
| Windows 10/11 | ARM64 | [`devcheck-installer-windows-arm64.exe`](devcheck-installer-windows-arm64.exe) | 46.7 MiB |
| macOS | Intel x64 | [`devcheck-installer-darwin-amd64`](devcheck-installer-darwin-amd64) | 48.0 MiB |
| macOS | Apple Silicon | [`devcheck-installer-darwin-arm64`](devcheck-installer-darwin-arm64) | 47.1 MiB |

Total / Всего: 431.8 MiB. Verify file integrity with `sha256sum -c SHA256SUMS` from this directory.

Linux x64: tested locally through the root launcher and an offline diagnostic bundle. macOS: both binaries built, ad-hoc signed and CLI-tested on native GitHub-hosted runners. All other targets: cross-compiled; GUI operation on physical target devices has not yet been verified.

Linux x64: проверен локальный запуск и сборка автономного комплекта. macOS: обе сборки с подписью ad-hoc и проверкой CLI на нативных раннерах GitHub. Остальные цели проверены компиляцией; работа GUI на реальных устройствах пока не проверена.

Third-party licenses / Лицензии сторонних компонентов: [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt).
