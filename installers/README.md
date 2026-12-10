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
