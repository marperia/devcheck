package main

import (
	"fmt"
	"strings"
)

// Language controls Devcheck's own user-facing text. Platform identifiers,
// dependency names, paths, raw command output and manifest keys are unchanged.
type Language string

const (
	Russian Language = "ru"
	English Language = "en"
)

func languageFrom(value string) Language {
	if strings.EqualFold(value, "en") {
		return English
	}
	return Russian
}

// Russian source messages are paired with English translations. Keep formatting
// verbs and argument ordering identical in both languages.
var english = map[string]string{
	"ПК и ноутбуки с Linux или Windows 10/11":         "Linux or Windows 10/11 PCs and laptops",
	"Все платформы и устройства":                      "All platforms and devices",
	"ПК и ноутбуки с Linux":                           "Linux PCs and laptops",
	"ПК и ноутбуки с Windows 10/11":                   "Windows 10/11 PCs and laptops",
	"ПК и ноутбуки с Windows 7":                       "Windows 7 PCs and laptops",
	"Компьютеры Mac с macOS":                          "Mac computers running macOS",
	"Android и TV — запуск прямо на устройстве (APK)": "Android and TV — run directly on the device (APK)",
	"Android и iPhone через ПК с Windows":             "Android and iPhone via a Windows PC",
	"Android и iPhone через ПК с Linux":               "Android and iPhone via a Linux PC",
	"Android и iPhone через Mac":                      "Android and iPhone via a Mac",
	"Роутеры — способ запуска ещё не реализован":      "Routers — launch method not implemented yet",
	"ПК без работающей ОС — загрузочная диагностика":  "PCs without a working OS — bootable diagnostics",
	"Выбрать платформы и задачи вручную":              "Choose platforms and tasks manually",
	"Linux на ПК":          "Linux on a PC",
	"Windows 10/11 на ПК":  "Windows 10/11 on a PC",
	"Windows 7 на ПК":      "Windows 7 on a PC",
	"macOS на Mac":         "macOS on a Mac",
	"Android / TV (APK)":   "Android / TV (APK)",
	"Роутер (планируется)": "Router (planned)",
	"Загрузка с флешки (планируется)":                           "Boot from USB (planned)",
	"ОС самого устройства запуска":                              "Operating system of the host device",
	"Оборудование устройства запуска":                           "Hardware of the host device",
	"Сеть устройства запуска":                                   "Network of the host device",
	"Подключённый Android (ADB)":                                "Connected Android device (ADB)",
	"Подключённый iPhone / iPad (USB)":                          "Connected iPhone / iPad (USB)",
	"Сам Android / TV (APK)":                                    "Android / TV device itself (APK)",
	"Нагрузочные тесты":                                         "Stress tests",
	"Роутеры":                                                   "Routers",
	"ПК без работающей ОС":                                      "PCs without a working OS",
	"x86 (32 бита)":                                             "x86 (32-bit)",
	"Варианты запуска: %d\n\n":                                  "Launch targets: %d\n\n",
	"встроенная диагностика и штатные средства ОС":              "built-in diagnostics and OS tools",
	"Где запускается: %s (%s)\n":                                "Runs on: %s (%s)\n",
	"Что диагностируем: %s\n":                                   "Diagnoses: %s\n",
	"Дополнительные программы: %s\n\n":                          "Additional tools: %s\n\n",
	"НЕ РЕАЛИЗОВАНО / ОТСУТСТВУЕТ\n":                            "NOT IMPLEMENTED / MISSING\n",
	"ОГРАНИЧЕНИЯ\n":                                             "LIMITATIONS\n",
	"Devcheck — подготовка диагностической флешки":              "Devcheck — prepare a diagnostic USB toolkit",
	"Выберите комплект и место сохранения.":                     "Choose a toolkit and destination.",
	"Новый каталог на флешке или диске":                         "New folder on a USB drive or disk",
	"Не скачивать недостающие программы":                        "Do not download missing tools",
	"Разрешить неполный комплект":                               "Allow an incomplete toolkit",
	"План и ограничения":                                        "Plan and limitations",
	"Журнал":                                                    "Log",
	"Выберите архитектуру устройства запуска":                   "Select the architecture of the device running diagnostics",
	"Выберите, где запускается диагностика и что диагностируем": "Choose where diagnostics run and what to diagnose",
	"\nПодготовка без загрузок: все дополнительные программы должны уже быть в папке хранения.\n": "\nNo downloads: all additional tools must already be in the storage folder.\n",
	"Обзор…":           "Browse…",
	"Собрать комплект": "Build toolkit",
	"Каталог":          "Folder",
	"Укажите новый каталог комплекта.":                      "Specify a new toolkit folder.",
	"Подготовка комплекта…":                                 "Building toolkit…",
	"Сборка не завершена: %s":                               "Build did not complete: %s",
	"Готово: %d файлов проверены.":                          "Done: %d files verified.",
	"Комплект создан":                                       "Toolkit created",
	"Проверить комплект":                                    "Verify toolkit",
	"Укажите каталог готового комплекта.":                   "Specify an existing toolkit folder.",
	"Проверка контрольных сумм…":                            "Verifying checksums…",
	"Проверка не пройдена":                                  "Verification failed",
	"Проверено файлов: %d":                                  "Files verified: %d",
	"Целостность подтверждена":                              "Integrity verified",
	"%d файлов. Это не гарантия совместимости с каждой ОС.": "%d files. This does not guarantee compatibility with every OS.",
	"Сейчас вы готовите комплект. Позже запускайте диагностику на выбранных ниже устройствах — интернет для неё не нужен.": "Prepare a toolkit now. Later, run diagnostics on the devices selected below — no internet connection is needed.",
	"Готовый профиль":                   "Preset",
	"Куда сохранить комплект":           "Toolkit destination",
	"Папка хранения скачанных программ": "Downloaded tools folder",
	"На компьютере подготовки. Уже скачанные программы повторно не загружаются; нужные копируются в готовый комплект.": "On the preparation computer. Previously downloaded tools are reused; the required tools are copied into the toolkit.",
	"Где запускается диагностика":    "Where diagnostics run",
	"Архитектура устройства запуска": "Host device architecture",
	"Что диагностируем":              "What to diagnose",
	"При включении используются только ранее скачанные программы. Если нужной программы нет, сборка не завершится.": "When enabled, only previously downloaded tools are used. Missing tools prevent the build from completing.",
	"Сборка выполняется":                       "Build in progress",
	"Закройте окно после завершения операции.": "Close the window after the operation finishes.",
	"Ошибка":        "Error",
	"Закрыть":       "Close",
	"Выбрать папку": "Select folder",
	"Выбрать":       "Select",
	"Отмена":        "Cancel",
	"Выберите либо профили, либо ОС":                                   "Choose either profiles or operating systems",
	"Неизвестная ОС: %s":                                               "Unknown operating system: %s",
	"Неизвестный профиль: %s":                                          "Unknown profile: %s",
	"Неизвестный модуль: %s":                                           "Unknown module: %s",
	"Неизвестная архитектура: %s":                                      "Unknown architecture: %s",
	"модуль ещё не реализован":                                         "module not implemented yet",
	"%s/%s: модуль %s не реализован":                                   "%s/%s: module %s is not implemented",
	"%s/%s: %s: отсутствуют %s":                                        "%s/%s: %s: missing %s",
	"%s: бинарник не включён в сборщик":                                "%s: executable is not embedded in the builder",
	"%s: %s — загрузка по HTTPS; исходная контрольная сумма не задана": "%s: %s — HTTPS download; no independently pinned checksum",
	"%s: Debian-утилиты могут требовать совместимые библиотеки":        "%s: Debian tools may require compatible libraries",
	"%s: нет выбранной совместимой архитектуры":                        "%s: no compatible architecture selected",
	"Недопустимый путь: %s":                                            "Invalid path: %s",
	"Символическая ссылка: %s":                                         "Symbolic link: %s",
	"Необычный файл: %s":                                               "Unsupported file type: %s",
	"Манифест утилиты не соответствует каталогу":                       "Tool manifest does not match the catalog",
	"Исполняемый файл отсутствует":                                     "Executable is missing",
	"Состав кеша изменился":                                            "Cached tool contents have changed",
	"Неверная контрольная сумма: %s":                                   "Incorrect checksum: %s",
	"Нельзя переопределять закреплённый SHA-256":                       "Cannot override a pinned SHA-256",
	"Некорректный SHA-256":                                             "Invalid SHA-256",
	"Разрешён только HTTPS":                                            "Only HTTPS is allowed",
	"Небезопасное перенаправление":                                     "Unsafe redirect",
	"Архив слишком большой":                                            "Archive is too large",
	"SHA-256 не совпадает":                                             "SHA-256 mismatch",
	"Предупреждение: %s скачан по HTTPS без заранее известной контрольной суммы; фактический SHA-256 сохранён.": "Warning: %s downloaded over HTTPS without a pinned checksum; the actual SHA-256 was recorded.",
	"Необычный файл ZIP":                          "Unsupported ZIP file type",
	"ZIP слишком большой":                         "ZIP archive is too large",
	"Кеш не соответствует заданной SHA-256":       "Cached tool does not match the specified SHA-256",
	"Используем ранее скачанную программу: %s/%s": "Reusing downloaded tool: %s/%s",
	"Повреждённый или несовместимый кеш: %s (удалите или переместите его вручную)": "Damaged or incompatible cached tool: %s (remove or move it manually)",
	"Программа не скачана: %s/%s": "Tool has not been downloaded: %s/%s",
	"Загрузка: %s/%s":             "Downloading: %s/%s",
	"Извлечение Debian-пакетов требует Linux, apt-get и dpkg-deb": "Extracting Debian packages requires Linux, apt-get and dpkg-deb",
	"Ожидался один Debian-пакет":                                  "Expected exactly one Debian package",
	"Для NSIS нужен 7-Zip на машине подготовки":                   "NSIS extraction requires 7-Zip on the preparation computer",
	"Неизвестный метод: %s":                                       "Unknown method: %s",
	"План неполный: %s":                                           "Incomplete plan: %s",
	"Нет реализованных целей":                                     "No implemented targets",
	"Укажите новый каталог комплекта":                             "Specify a new toolkit folder",
	"Каталог комплекта пересекается с кешем":                      "Toolkit destination overlaps the downloaded tools folder",
	"Каталог назначения уже существует":                           "Destination folder already exists",
	"Подготовка %s":                                               "Preparing %s",
	"Сохранён неполный комплект: %s":                              "Incomplete toolkit saved: %s",
	"Комплект создан: %s":                                         "Toolkit created: %s",
	"Комплект неполный или формат неизвестен":                     "Incomplete toolkit or unknown format",
	"Нет обязательных файлов":                                     "Required files are missing",
	"Отсутствует в манифесте: %s":                                 "Missing from manifest: %s",
	"Файл отсутствует или изменён: %s":                            "File missing or modified: %s",
	"Проверено %d файлов; ограничений: %d\n":                      "Verified %d files; limitations: %d\n",
	"Devcheck — автономная диагностика\n\nВыберите каталог своей ОС и запустите diagnostic.sh или diagnostic.bat.\nAndroid: android.sh или android.bat, если включены. Отчёты сохраняются внутри reports/.\nВо время диагностики загрузки зависимостей нет. Ограничения указаны в bundle.json.\nНе повышайте права при запуске с носителя, доступного посторонним на запись.\n": "Devcheck — offline diagnostics\n\nOpen the folder for your OS and run diagnostic.sh or diagnostic.bat.\nAndroid: run android.sh or android.bat if included. Reports are saved in reports/.\nNo dependencies are downloaded during diagnostics. See bundle.json for limitations.\nDo not elevate privileges on media writable by untrusted users.\n",
}

// The configuration catalog uses English strings. Translate only known
// descriptions, not arbitrary paths or external error messages.
var catalogRussian = map[string]string{
	"Windows 7 requires a separate compatible Go 1.20 toolchain and compatible third-party tools; not implemented":   "Windows 7 требует совместимого компилятора Go 1.20 и сторонних утилит; пока не реализовано",
	"Windows hardware collection currently uses system APIs/commands; individual SMART analysis is not implemented.": "Windows использует штатные API и команды для сбора сведений об оборудовании; отдельная диагностика SMART пока не реализована.",
	"macOS diagnostic collector and launchers are not implemented":                                                   "Диагностика macOS и скрипты запуска пока не реализованы",
	"APK source exists but no built and verified installable APK is available":                                       "Исходники APK есть, но готовое проверенное приложение ещё не собрано",
}

func translate(lang Language, source string) string {
	if lang == English {
		if text, ok := english[source]; ok {
			return text
		}
	} else if text, ok := catalogRussian[source]; ok {
		return text
	}
	return source
}

type message struct {
	Source string
	Args   []any
}

func (m message) render(lang Language) string {
	source := translate(lang, m.Source)
	if len(m.Args) == 0 {
		return source
	}
	args := append([]any(nil), m.Args...)
	for i, arg := range args {
		if err, ok := arg.(error); ok {
			args[i] = errorText(lang, err)
		}
	}
	return fmt.Sprintf(source, args...)
}
func textf(lang Language, source string, args ...any) string {
	return (message{source, args}).render(lang)
}

type messageError struct{ message }

func (e messageError) Error() string            { return e.render(Russian) }
func newError(source string, args ...any) error { return messageError{message{source, args}} }
func errorText(lang Language, err error) string {
	if err == nil {
		return ""
	}
	if e, ok := err.(messageError); ok {
		return e.render(lang)
	}
	return err.Error()
}

func translatedLabels(lang Language, sources map[string]string) map[string]string {
	result := make(map[string]string, len(sources))
	for key, value := range sources {
		result[key] = translate(lang, value)
	}
	return result
}
