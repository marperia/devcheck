//go:build !cli

package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

var profileLabels = map[string]string{
	"desktop":        "ПК и ноутбуки с Linux или Windows 10/11",
	"full":           "Все платформы и устройства",
	"linux":          "ПК и ноутбуки с Linux",
	"windows-modern": "ПК и ноутбуки с Windows 10/11",
	"windows7":       "ПК и ноутбуки с Windows 7",
	"macos":          "Компьютеры Mac с macOS",
	"android-native": "Android и TV — запуск прямо на устройстве (APK)",
	"windows-mobile": "Android и iPhone через ПК с Windows",
	"linux-mobile":   "Android и iPhone через ПК с Linux",
	"macos-mobile":   "Android и iPhone через Mac",
	"routers":        "Роутеры — способ запуска ещё не реализован",
	"rescue":         "ПК без работающей ОС — загрузочная диагностика",
	"custom":         "Выбрать платформы и задачи вручную",
}
var systemLabels = map[string]string{
	"linux": "Linux на ПК", "windows-modern": "Windows 10/11 на ПК", "windows7": "Windows 7 на ПК",
	"macos": "macOS на Mac", "android-native": "Android / TV (APK)",
	"routers": "Роутер (планируется)", "rescue": "Загрузка с флешки (планируется)",
}
var moduleLabels = map[string]string{
	"system": "ОС самого устройства запуска", "hardware": "Оборудование устройства запуска",
	"network": "Сеть устройства запуска", "android": "Подключённый Android (ADB)",
	"ios": "Подключённый iPhone / iPad (USB)", "native": "Сам Android / TV (APK)",
	"benchmarks": "Нагрузочные тесты", "routers": "Роутеры", "rescue": "ПК без работающей ОС",
}
var archLabels = map[string]string{"386": "x86 (32 бита)", "amd64": "x64", "arm64": "ARM64", "armv7": "ARMv7"}

func labels(keys []string, m map[string]string) []string {
	r := []string{}
	for _, k := range keys {
		r = append(r, m[k])
	}
	return r
}
func keys(values []string, m map[string]string) []string {
	r := []string{}
	for _, v := range values {
		for k, l := range m {
			if v == l {
				r = append(r, k)
				break
			}
		}
	}
	return r
}
func planText(language Language, p Plan) string {
	t := func(source string) string { return translate(language, source) }
	platforms := translatedLabels(language, systemLabels)
	modules := translatedLabels(language, moduleLabels)
	arches := translatedLabels(language, archLabels)
	var b strings.Builder
	fmt.Fprintf(&b, t("Варианты запуска: %d\n\n"), len(p.Targets))
	for _, t := range p.Targets {
		_, arch, _ := strings.Cut(t.Target, "-")
		tools := strings.Join(t.Tools, ", ")
		if tools == "" {
			tools = translate(language, "встроенная диагностика и штатные средства ОС")
		}
		fmt.Fprintf(&b, translate(language, "Где запускается: %s (%s)\n"), platforms[t.Platform], arches[arch])
		fmt.Fprintf(&b, translate(language, "Что диагностируем: %s\n"), strings.Join(labels(t.Modules, modules), "; "))
		fmt.Fprintf(&b, translate(language, "Дополнительные программы: %s\n\n"), tools)
	}
	if len(p.Blockers) > 0 {
		b.WriteString(t("НЕ РЕАЛИЗОВАНО / ОТСУТСТВУЕТ\n"))
		for _, x := range p.Blockers {
			fmt.Fprintln(&b, "• "+x)
		}
		b.WriteString("\n")
	}
	if len(p.Limitations) > 0 {
		b.WriteString(t("ОГРАНИЧЕНИЯ\n"))
		for _, x := range p.Limitations {
			fmt.Fprintln(&b, "• "+x)
		}
	}
	return b.String()
}
func explanation(s string) *widget.Label {
	l := widget.NewLabel(s)
	l.Wrapping = fyne.TextWrapWord
	return l
}
func gui(e *Engine) error {
	a := app.NewWithID("org.devcheck.installer")
	w := newInstallerWindow(a, e)
	w.ShowAndRun()
	return nil
}

func newInstallerWindow(a fyne.App, e *Engine) fyne.Window {
	language := languageFrom(a.Preferences().StringWithFallback("language", "ru"))
	e.Language = language
	t := func(source string) string { return translate(language, source) }
	tf := func(source string, args ...any) string { return textf(language, source, args...) }
	currentProfiles := translatedLabels(language, profileLabels)
	currentSystems := translatedLabels(language, systemLabels)
	currentModules := translatedLabels(language, moduleLabels)
	currentArches := translatedLabels(language, archLabels)
	profileOrder := []string{"desktop", "full", "linux", "windows-modern", "windows7", "macos", "android-native", "windows-mobile", "linux-mobile", "macos-mobile", "routers", "rescue", "custom"}
	systemOrder := []string{"linux", "windows-modern", "windows7", "macos", "android-native", "routers", "rescue"}
	moduleOrder := []string{"system", "hardware", "network", "android", "ios", "native", "benchmarks", "routers", "rescue"}
	archOrder := []string{"386", "amd64", "arm64", "armv7"}

	w := a.NewWindow(t("Devcheck — подготовка диагностической флешки"))
	w.Resize(fyne.NewSize(980, 720))
	statusMessage := message{Source: "Выберите комплект и место сохранения."}
	status := widget.NewLabel(statusMessage.render(language))
	setStatus := func(source string, args ...any) {
		statusMessage = message{source, args}
		status.SetText(statusMessage.render(language))
	}
	showInfo := func(title, body string) {
		d := dialog.NewInformation(t(title), body, w)
		d.SetDismissText(t("Закрыть"))
		d.Show()
	}
	showError := func(err error) {
		d := dialog.NewCustom(t("Ошибка"), t("Закрыть"), explanation(errorText(language, err)), w)
		d.Show()
	}

	status.Wrapping = fyne.TextWrapWord
	out := widget.NewEntry()
	out.SetPlaceHolder(t("Новый каталог на флешке или диске"))
	cache := widget.NewEntry()
	cache.SetText(DefaultCache())
	offline := widget.NewCheck(t("Не скачивать недостающие программы"), nil)
	partial := widget.NewCheck(t("Разрешить неполный комплект"), nil)
	profiles := widget.NewSelect(labels(profileOrder, currentProfiles), nil)
	systems := widget.NewCheckGroup(labels(systemOrder, currentSystems), nil)
	modules := widget.NewCheckGroup(labels(moduleOrder, currentModules), nil)
	arches := widget.NewCheckGroup(labels(archOrder, currentArches), nil)
	arches.SetSelected([]string{currentArches["amd64"]})
	plan := explanation("")
	log := explanation("")
	planScroll := container.NewVScroll(plan)
	logScroll := container.NewVScroll(log)
	tabs := container.NewAppTabs(container.NewTabItem(t("План и ограничения"), planScroll), container.NewTabItem(t("Журнал"), logScroll))
	progress := widget.NewProgressBarInfinite()
	progress.Hide()
	var build, verify *widget.Button
	busy := false
	updating := false
	selectedProfile := func() string {
		v := keys([]string{profiles.Selected}, currentProfiles)
		if len(v) > 0 {
			return v[0]
		}
		return "desktop"
	}
	options := func() (Options, error) {
		o := Options{Architectures: keys(arches.Selected, currentArches), Out: strings.TrimSpace(out.Text), Cache: strings.TrimSpace(cache.Text), Offline: offline.Checked, AllowIncomplete: partial.Checked}
		if len(o.Architectures) == 0 {
			return o, newError("Выберите архитектуру устройства запуска")
		}
		if selectedProfile() == "custom" {
			o.Systems = keys(systems.Selected, currentSystems)
			o.Modules = keys(modules.Selected, currentModules)
			if len(o.Systems) == 0 || len(o.Modules) == 0 {
				return o, newError("Выберите, где запускается диагностика и что диагностируем")
			}
		} else {
			o.Profiles = []string{selectedProfile()}
		}
		return o, nil
	}
	refresh := func() {
		if updating || busy {
			return
		}
		o, err := options()
		if err != nil {
			plan.SetText(errorText(language, err))
			build.Disable()
			return
		}
		p, err := e.Plan(o)
		if err != nil {
			plan.SetText(errorText(language, err))
			build.Disable()
			return
		}
		text := planText(language, p)
		if o.Offline {
			text += t("\nПодготовка без загрузок: все дополнительные программы должны уже быть в папке хранения.\n")
		}
		plan.SetText(text)
		planScroll.ScrollToTop()
		if len(p.Targets) == 0 || (len(p.Blockers) > 0 && !o.AllowIncomplete) || o.Out == "" {
			build.Disable()
		} else {
			build.Enable()
		}
	}
	choose := func(entry *widget.Entry, appendName bool) {
		d := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil {
				showError(err)
				return
			}
			if uri == nil {
				return
			}
			path := uri.Path()
			if appendName {
				path = filepath.Join(path, "devcheck")
			}
			entry.SetText(path)
			refresh()
		}, w)
		d.SetTitleText(t("Выбрать папку"))
		d.SetConfirmText(t("Выбрать"))
		d.SetDismissText(t("Отмена"))
		d.Show()
	}
	outButton := widget.NewButton(t("Обзор…"), func() { choose(out, true) })
	cacheButton := widget.NewButton(t("Обзор…"), func() { choose(cache, false) })
	languageSelect := widget.NewSelect([]string{"RU", "EN"}, nil)
	languageSelect.SetSelected(strings.ToUpper(string(language)))
	controls := []fyne.Disableable{languageSelect, profiles, systems, modules, arches, out, cache, offline, partial, outButton, cacheButton}
	apply := func() {
		updating = true
		name := selectedProfile()
		if name == "custom" {
			systems.Enable()
			modules.Enable()
		} else {
			s := []string{}
			m := []string{}
			for _, k := range sortedKeys(e.Catalog.Profiles[name]) {
				s = append(s, currentSystems[k])
				for _, v := range e.Catalog.Profiles[name][k] {
					m = append(m, currentModules[v])
				}
			}
			systems.SetSelected(s)
			modules.SetSelected(unique(m))
			systems.Disable()
			modules.Disable()
		}
		updating = false
		refresh()
	}
	setBusy := func(v bool) {
		busy = v
		if v {
			for _, c := range controls {
				c.Disable()
			}
			build.Disable()
			verify.Disable()
			progress.Show()
			progress.Start()
		} else {
			progress.Stop()
			progress.Hide()
			for _, c := range controls {
				c.Enable()
			}
			verify.Enable()
			apply()
		}
	}
	var lines []message
	renderLog := func() {
		rendered := make([]string, 0, len(lines))
		for _, line := range lines {
			rendered = append(rendered, line.render(language))
		}
		log.SetText(strings.Join(rendered, "\n"))
		logScroll.ScrollToBottom()
	}
	e.LogMessage = func(m message) { fyne.Do(func() { lines = append(lines, m); renderLog() }) }

	build = widget.NewButton(t("Собрать комплект"), func() {
		o, err := options()
		if err != nil {
			showError(err)
			return
		}
		if o.Out == "" {
			showInfo("Каталог", t("Укажите новый каталог комплекта."))
			return
		}
		lines = nil
		log.SetText("")
		tabs.SelectIndex(1)
		setStatus("Подготовка комплекта…")
		setBusy(true)
		go func() {
			m, err := e.Build(context.Background(), o)
			fyne.Do(func() {
				setBusy(false)
				if err != nil {
					setStatus("Сборка не завершена: %s", err)
					showError(err)
					return
				}
				setStatus("Готово: %d файлов проверены.", len(m.Files))
				showInfo("Комплект создан", o.Out)
			})
		}()
	})
	build.Importance = widget.HighImportance
	verify = widget.NewButton(t("Проверить комплект"), func() {
		path := strings.TrimSpace(out.Text)
		if path == "" {
			showInfo("Каталог", t("Укажите каталог готового комплекта."))
			return
		}
		setBusy(true)
		setStatus("Проверка контрольных сумм…")
		go func() {
			m, err := Verify(path)
			fyne.Do(func() {
				setBusy(false)
				if err != nil {
					setStatus("Проверка не пройдена")
					showError(err)
				} else {
					setStatus("Проверено файлов: %d", len(m.Files))
					showInfo("Целостность подтверждена", tf("%d файлов. Это не гарантия совместимости с каждой ОС.", len(m.Files)))
				}
			})
		}()
	})
	profiles.OnChanged = func(string) {
		if !updating {
			apply()
		}
	}
	systems.OnChanged = func([]string) { refresh() }
	modules.OnChanged = func([]string) { refresh() }
	arches.OnChanged = func([]string) { refresh() }
	out.OnChanged = func(string) { refresh() }
	partial.OnChanged = func(bool) { refresh() }
	offline.OnChanged = func(bool) { refresh() }
	profiles.SetSelected(currentProfiles["desktop"])
	title := widget.NewLabelWithStyle("devcheck", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	subtitle := explanation(t("Сейчас вы готовите комплект. Позже запускайте диагностику на выбранных ниже устройствах — интернет для неё не нужен."))
	cacheHint := explanation(t("На компьютере подготовки. Уже скачанные программы повторно не загружаются; нужные копируются в готовый комплект."))
	offlineHint := explanation(t("При включении используются только ранее скачанные программы. Если нужной программы нет, сборка не завершится."))
	formItems := []*widget.FormItem{
		widget.NewFormItem(t("Готовый профиль"), profiles),
		widget.NewFormItem(t("Куда сохранить комплект"), container.NewBorder(nil, nil, nil, outButton, out)),
		widget.NewFormItem(t("Папка хранения скачанных программ"), container.NewVBox(container.NewBorder(nil, nil, nil, cacheButton, cache), cacheHint)),
	}
	form := widget.NewForm(formItems...)
	heading := func(text string) *widget.Label {
		l := widget.NewLabelWithStyle(t(text), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		l.Wrapping = fyne.TextWrapWord
		return l
	}
	hostHeading := heading("Где запускается диагностика")
	archHeading := heading("Архитектура устройства запуска")
	moduleHeading := heading("Что диагностируем")
	choices := container.NewGridWithColumns(3, container.NewVBox(hostHeading, systems), container.NewVBox(archHeading, arches), container.NewVBox(moduleHeading, modules))
	top := container.NewVBox(container.NewBorder(nil, nil, title, languageSelect), subtitle, widget.NewSeparator(), form, choices, offline, offlineHint, partial)
	languageSelect.OnChanged = func(value string) {
		next := languageFrom(value)
		if busy || next == language {
			return
		}
		updating = true
		// Save stable identifiers before replacing visible labels.
		profile := selectedProfile()
		hostKeys := keys(systems.Selected, currentSystems)
		moduleKeys := keys(modules.Selected, currentModules)
		archKeys := keys(arches.Selected, currentArches)
		selectedTab := tabs.SelectedIndex()
		language = next
		e.Language = next
		a.Preferences().SetString("language", string(next))
		currentProfiles = translatedLabels(next, profileLabels)
		currentSystems = translatedLabels(next, systemLabels)
		currentModules = translatedLabels(next, moduleLabels)
		currentArches = translatedLabels(next, archLabels)
		profiles.SetOptions(labels(profileOrder, currentProfiles))
		profiles.SetSelected(currentProfiles[profile])
		systems.Options = labels(systemOrder, currentSystems)
		systems.SetSelected(labels(hostKeys, currentSystems))
		modules.Options = labels(moduleOrder, currentModules)
		modules.SetSelected(labels(moduleKeys, currentModules))
		arches.Options = labels(archOrder, currentArches)
		arches.SetSelected(labels(archKeys, currentArches))
		w.SetTitle(t("Devcheck — подготовка диагностической флешки"))
		out.SetPlaceHolder(t("Новый каталог на флешке или диске"))
		outButton.SetText(t("Обзор…"))
		cacheButton.SetText(t("Обзор…"))
		offline.SetText(t("Не скачивать недостающие программы"))
		partial.SetText(t("Разрешить неполный комплект"))
		build.SetText(t("Собрать комплект"))
		verify.SetText(t("Проверить комплект"))
		subtitle.SetText(t("Сейчас вы готовите комплект. Позже запускайте диагностику на выбранных ниже устройствах — интернет для неё не нужен."))
		cacheHint.SetText(t("На компьютере подготовки. Уже скачанные программы повторно не загружаются; нужные копируются в готовый комплект."))
		offlineHint.SetText(t("При включении используются только ранее скачанные программы. Если нужной программы нет, сборка не завершится."))
		formItems[0].Text = t("Готовый профиль")
		formItems[1].Text = t("Куда сохранить комплект")
		formItems[2].Text = t("Папка хранения скачанных программ")
		form.Refresh()
		hostHeading.SetText(t("Где запускается диагностика"))
		archHeading.SetText(t("Архитектура устройства запуска"))
		moduleHeading.SetText(t("Что диагностируем"))
		tabs.SetItems([]*container.TabItem{container.NewTabItem(t("План и ограничения"), planScroll), container.NewTabItem(t("Журнал"), logScroll)})
		tabs.SelectIndex(selectedTab)
		status.SetText(statusMessage.render(language))
		renderLog()
		updating = false
		apply()
		top.Refresh()
	}

	bottom := container.NewVBox(status, progress, container.NewHBox(layout.NewSpacer(), verify, build))
	configScroll := container.NewVScroll(top)
	split := container.NewVSplit(configScroll, tabs)
	split.SetOffset(0.65)
	w.SetContent(container.NewPadded(container.NewBorder(nil, bottom, nil, nil, split)))
	w.SetCloseIntercept(func() {
		if busy {
			showInfo("Сборка выполняется", t("Закройте окно после завершения операции."))
			return
		}
		w.SetCloseIntercept(nil)
		w.Close()
	})
	return w
}
