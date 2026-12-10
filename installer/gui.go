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
func planText(p Plan) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Варианты запуска: %d\n\n", len(p.Targets))
	for _, t := range p.Targets {
		_, arch, _ := strings.Cut(t.Target, "-")
		tools := strings.Join(t.Tools, ", ")
		if tools == "" {
			tools = "встроенная диагностика и штатные средства ОС"
		}
		fmt.Fprintf(&b, "Где запускается: %s (%s)\n", systemLabels[t.Platform], archLabels[arch])
		fmt.Fprintf(&b, "Что диагностируем: %s\n", strings.Join(labels(t.Modules, moduleLabels), "; "))
		fmt.Fprintf(&b, "Дополнительные программы: %s\n\n", tools)
	}
	if len(p.Blockers) > 0 {
		b.WriteString("НЕ РЕАЛИЗОВАНО / ОТСУТСТВУЕТ\n")
		for _, x := range p.Blockers {
			fmt.Fprintln(&b, "• "+x)
		}
		b.WriteString("\n")
	}
	if len(p.Limitations) > 0 {
		b.WriteString("ОГРАНИЧЕНИЯ\n")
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
	w := a.NewWindow("Devcheck — подготовка диагностической флешки")
	w.Resize(fyne.NewSize(980, 720))
	status := widget.NewLabel("Выберите комплект и место сохранения.")
	status.Wrapping = fyne.TextWrapWord
	out := widget.NewEntry()
	out.SetPlaceHolder("Новый каталог на флешке или диске")
	cache := widget.NewEntry()
	cache.SetText(DefaultCache())
	offline := widget.NewCheck("Не скачивать недостающие программы", nil)
	partial := widget.NewCheck("Разрешить неполный комплект", nil)
	profiles := widget.NewSelect(labels([]string{"desktop", "full", "linux", "windows-modern", "windows7", "macos", "android-native", "windows-mobile", "linux-mobile", "macos-mobile", "routers", "rescue", "custom"}, profileLabels), nil)
	systems := widget.NewCheckGroup(labels([]string{"linux", "windows-modern", "windows7", "macos", "android-native", "routers", "rescue"}, systemLabels), nil)
	modules := widget.NewCheckGroup(labels([]string{"system", "hardware", "network", "android", "ios", "native", "benchmarks", "routers", "rescue"}, moduleLabels), nil)
	arches := widget.NewCheckGroup(labels([]string{"386", "amd64", "arm64", "armv7"}, archLabels), nil)
	arches.SetSelected([]string{archLabels["amd64"]})
	plan := explanation("")
	log := explanation("")
	planScroll := container.NewVScroll(plan)
	logScroll := container.NewVScroll(log)
	tabs := container.NewAppTabs(container.NewTabItem("План и ограничения", planScroll), container.NewTabItem("Журнал", logScroll))
	progress := widget.NewProgressBarInfinite()
	progress.Hide()
	var build, verify *widget.Button
	busy := false
	updating := false
	selectedProfile := func() string {
		v := keys([]string{profiles.Selected}, profileLabels)
		if len(v) > 0 {
			return v[0]
		}
		return "desktop"
	}
	options := func() (Options, error) {
		o := Options{Architectures: keys(arches.Selected, archLabels), Out: strings.TrimSpace(out.Text), Cache: strings.TrimSpace(cache.Text), Offline: offline.Checked, AllowIncomplete: partial.Checked}
		if len(o.Architectures) == 0 {
			return o, fmt.Errorf("Выберите архитектуру устройства запуска")
		}
		if selectedProfile() == "custom" {
			o.Systems = keys(systems.Selected, systemLabels)
			o.Modules = keys(modules.Selected, moduleLabels)
			if len(o.Systems) == 0 || len(o.Modules) == 0 {
				return o, fmt.Errorf("Выберите, где запускается диагностика и что диагностируем")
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
			plan.SetText(err.Error())
			build.Disable()
			return
		}
		p, err := e.Plan(o)
		if err != nil {
			plan.SetText(err.Error())
			build.Disable()
			return
		}
		text := planText(p)
		if o.Offline {
			text += "\nПодготовка без загрузок: все дополнительные программы должны уже быть в папке хранения.\n"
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
		dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil {
				dialog.ShowError(err, w)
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
		}, w).Show()
	}
	outButton := widget.NewButton("Обзор…", func() { choose(out, true) })
	cacheButton := widget.NewButton("Обзор…", func() { choose(cache, false) })
	controls := []fyne.Disableable{profiles, systems, modules, arches, out, cache, offline, partial, outButton, cacheButton}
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
				s = append(s, systemLabels[k])
				for _, v := range e.Catalog.Profiles[name][k] {
					m = append(m, moduleLabels[v])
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
	var lines []string
	e.Log = func(s string) {
		fyne.Do(func() {
			lines = append(lines, s)
			log.SetText(strings.Join(lines, "\n"))
			logScroll.ScrollToBottom()
		})
	}
	build = widget.NewButton("Собрать комплект", func() {
		o, err := options()
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		if o.Out == "" {
			dialog.ShowInformation("Каталог", "Укажите новый каталог комплекта.", w)
			return
		}
		lines = nil
		log.SetText("")
		tabs.SelectIndex(1)
		status.SetText("Подготовка комплекта…")
		setBusy(true)
		go func() {
			m, err := e.Build(context.Background(), o)
			fyne.Do(func() {
				setBusy(false)
				if err != nil {
					status.SetText("Сборка не завершена: " + err.Error())
					dialog.ShowError(err, w)
					return
				}
				status.SetText(fmt.Sprintf("Готово: %d файлов проверены.", len(m.Files)))
				dialog.ShowInformation("Комплект создан", o.Out, w)
			})
		}()
	})
	build.Importance = widget.HighImportance
	verify = widget.NewButton("Проверить комплект", func() {
		path := strings.TrimSpace(out.Text)
		if path == "" {
			dialog.ShowInformation("Каталог", "Укажите каталог готового комплекта.", w)
			return
		}
		setBusy(true)
		status.SetText("Проверка контрольных сумм…")
		go func() {
			m, err := Verify(path)
			fyne.Do(func() {
				setBusy(false)
				if err != nil {
					status.SetText("Проверка не пройдена")
					dialog.ShowError(err, w)
				} else {
					status.SetText(fmt.Sprintf("Проверено файлов: %d", len(m.Files)))
					dialog.ShowInformation("Целостность подтверждена", fmt.Sprintf("%d файлов. Это не гарантия совместимости с каждой ОС.", len(m.Files)), w)
				}
			})
		}()
	})
	profiles.OnChanged = func(string) { apply() }
	systems.OnChanged = func([]string) { refresh() }
	modules.OnChanged = func([]string) { refresh() }
	arches.OnChanged = func([]string) { refresh() }
	out.OnChanged = func(string) { refresh() }
	partial.OnChanged = func(bool) { refresh() }
	offline.OnChanged = func(bool) { refresh() }
	profiles.SetSelected(profileLabels["desktop"])
	title := widget.NewLabelWithStyle("devcheck", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	subtitle := widget.NewLabel("Сейчас вы готовите комплект. Позже запускайте диагностику на выбранных ниже устройствах — интернет для неё не нужен.")
	subtitle.Wrapping = fyne.TextWrapWord
	form := widget.NewForm(
		widget.NewFormItem("Готовый профиль", profiles),
		widget.NewFormItem("Куда сохранить комплект", container.NewBorder(nil, nil, nil, outButton, out)),
		widget.NewFormItem("Папка хранения скачанных программ", container.NewVBox(container.NewBorder(nil, nil, nil, cacheButton, cache), explanation("На компьютере подготовки. Уже скачанные программы повторно не загружаются; нужные копируются в готовый комплект."))),
	)
	heading := func(text string) *widget.Label {
		l := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		l.Wrapping = fyne.TextWrapWord
		return l
	}
	choices := container.NewGridWithColumns(3,
		container.NewVBox(heading("Где запускается диагностика"), systems),
		container.NewVBox(heading("Архитектура устройства запуска"), arches),
		container.NewVBox(heading("Что диагностируем"), modules),
	)
	top := container.NewVBox(title, subtitle, widget.NewSeparator(), form, choices, offline,
		explanation("При включении используются только ранее скачанные программы. Если нужной программы нет, сборка не завершится."),
		partial)

	bottom := container.NewVBox(status, progress, container.NewHBox(layout.NewSpacer(), verify, build))
	configScroll := container.NewVScroll(top)
	split := container.NewVSplit(configScroll, tabs)
	split.SetOffset(0.65)
	w.SetContent(container.NewPadded(container.NewBorder(nil, bottom, nil, nil, split)))
	w.SetCloseIntercept(func() {
		if busy {
			dialog.ShowInformation("Сборка выполняется", "Закройте окно после завершения операции.", w)
			return
		}
		w.SetCloseIntercept(nil)
		w.Close()
	})
	w.ShowAndRun()
	return nil
}
