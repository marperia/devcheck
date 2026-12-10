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
	"desktop":        "Компьютеры — Linux + Windows 10/11",
	"full":           "Полный комплект",
	"linux":          "Linux",
	"windows-modern": "Windows 10/11",
	"windows7":       "Windows 7",
	"macos":          "macOS",
	"android-native": "Android / Android TV — APK",
	"windows-mobile": "Телефоны из Windows",
	"linux-mobile":   "Телефоны из Linux",
	"macos-mobile":   "Телефоны из macOS",
	"routers":        "Роутеры",
	"rescue":         "Загрузочная диагностика",
	"custom":         "Свой набор",
}
var systemLabels = map[string]string{"linux": "Linux", "windows-modern": "Windows 10/11", "windows7": "Windows 7", "macos": "macOS", "android-native": "Android / TV", "routers": "Роутеры", "rescue": "Загрузочная диагностика"}
var moduleLabels = map[string]string{"system": "Система", "hardware": "Оборудование", "network": "Сеть", "android": "Android через ADB", "ios": "iOS через USB", "native": "Приложение APK", "benchmarks": "Нагрузочные тесты", "routers": "Роутеры", "rescue": "Загрузочные образы"}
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
	fmt.Fprintf(&b, "Цели сборки: %d\n\n", len(p.Targets))
	for _, t := range p.Targets {
		fmt.Fprintf(&b, "%s · %s\nМодули: %s\nУтилиты: %s\n\n", t.Platform, t.Target, strings.Join(t.Modules, ", "), strings.Join(t.Tools, ", "))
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
	sha := widget.NewEntry()
	sha.SetPlaceHolder("SHA-256 для ADB без закреплённой суммы")
	offline := widget.NewCheck("Без сети (из кеша)", nil)
	partial := widget.NewCheck("Разрешить неполный комплект", nil)
	unpinned := widget.NewCheck("Разрешить HTTPS без закреплённого SHA-256", nil)
	profiles := widget.NewSelect(labels([]string{"desktop", "full", "linux", "windows-modern", "windows7", "macos", "android-native", "windows-mobile", "linux-mobile", "macos-mobile", "routers", "rescue", "custom"}, profileLabels), nil)
	systems := widget.NewCheckGroup(labels([]string{"linux", "windows-modern", "windows7", "macos", "android-native", "routers", "rescue"}, systemLabels), nil)
	modules := widget.NewCheckGroup(labels([]string{"system", "hardware", "network", "android", "ios", "native", "benchmarks", "routers", "rescue"}, moduleLabels), nil)
	arches := widget.NewCheckGroup(labels([]string{"386", "amd64", "arm64", "armv7"}, archLabels), nil)
	arches.SetSelected([]string{archLabels["amd64"]})
	plan := widget.NewMultiLineEntry()
	plan.Wrapping = fyne.TextWrapWord
	plan.Disable()
	log := widget.NewMultiLineEntry()
	log.Wrapping = fyne.TextWrapWord
	log.Disable()
	tabs := container.NewAppTabs(container.NewTabItem("План и ограничения", plan), container.NewTabItem("Журнал", log))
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
		o := Options{Architectures: keys(arches.Selected, archLabels), Out: strings.TrimSpace(out.Text), Cache: strings.TrimSpace(cache.Text), Offline: offline.Checked, AllowIncomplete: partial.Checked, AllowUnpinned: unpinned.Checked, Hashes: map[string]string{"adb": strings.TrimSpace(sha.Text)}}
		if len(o.Architectures) == 0 {
			return o, fmt.Errorf("Выберите архитектуру")
		}
		if selectedProfile() == "custom" {
			o.Systems = keys(systems.Selected, systemLabels)
			o.Modules = keys(modules.Selected, moduleLabels)
			if len(o.Systems) == 0 || len(o.Modules) == 0 {
				return o, fmt.Errorf("Выберите ОС и модули")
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
		plan.SetText(planText(p))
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
	controls := []fyne.Disableable{profiles, systems, modules, arches, out, cache, sha, offline, partial, unpinned, outButton, cacheButton}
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
			log.CursorRow = len(strings.Split(log.Text, "\n")) - 1
			log.Refresh()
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
	profiles.SetSelected(profileLabels["desktop"])
	title := widget.NewLabelWithStyle("devcheck", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	subtitle := widget.NewLabel("Один раз подготовьте комплект, затем диагностируйте устройства без загрузки зависимостей.")
	subtitle.Wrapping = fyne.TextWrapWord
	form := widget.NewForm(widget.NewFormItem("Профиль", profiles), widget.NewFormItem("Каталог комплекта", container.NewBorder(nil, nil, nil, outButton, out)), widget.NewFormItem("Кеш утилит", container.NewBorder(nil, nil, nil, cacheButton, cache)), widget.NewFormItem("SHA-256 ADB", sha))
	choices := container.NewGridWithColumns(3, container.NewVBox(widget.NewLabelWithStyle("ОС запуска", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), systems), container.NewVBox(widget.NewLabelWithStyle("Архитектуры", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), arches), container.NewVBox(widget.NewLabelWithStyle("Модули", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), modules))
	top := container.NewVBox(title, subtitle, widget.NewSeparator(), form, choices, container.NewHBox(offline, partial), unpinned)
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
