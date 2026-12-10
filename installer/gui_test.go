//go:build !cli

package main

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func walkObjects(obj fyne.CanvasObject, visit func(fyne.CanvasObject)) {
	if obj == nil {
		return
	}
	visit(obj)
	switch v := obj.(type) {
	case *fyne.Container:
		for _, child := range v.Objects {
			walkObjects(child, visit)
		}
	case *container.Split:
		walkObjects(v.Leading, visit)
		walkObjects(v.Trailing, visit)
	case *container.Scroll:
		walkObjects(v.Content, visit)
	case *widget.Form:
		for _, item := range v.Items {
			walkObjects(item.Widget, visit)
		}
	case *container.AppTabs:
		for _, item := range v.Items {
			walkObjects(item.Content, visit)
		}
	}
}

func TestSwitchLanguagePreservesSelection(t *testing.T) {
	a := test.NewApp()
	a.Preferences().SetString("language", "ru")
	assets := fstest.MapFS{}
	for _, name := range []string{"profiles.json", "dependencies.json"} {
		data, err := fs.ReadFile(embedded, "assets/"+name)
		if err != nil {
			t.Fatal(err)
		}
		assets[name] = &fstest.MapFile{Data: data}
	}
	for _, name := range []string{"devcheck-linux-amd64", "devcheck-windows-amd64.exe"} {
		assets["payload/"+name] = &fstest.MapFile{Data: []byte("test diagnostic payload")}
	}
	e, err := NewEngine(assets)
	if err != nil {
		t.Fatal(err)
	}
	w := newInstallerWindow(a, e)
	defer w.Close()
	var selector, profiles *widget.Select
	var hosts, modules, arches *widget.CheckGroup
	var dest *widget.Entry
	var offline *widget.Check
	var form *widget.Form
	var tabs *container.AppTabs
	var plan *widget.Label
	walkObjects(w.Content(), func(obj fyne.CanvasObject) {
		switch v := obj.(type) {
		case *widget.Select:
			if contains(v.Options, "RU") && contains(v.Options, "EN") {
				selector = v
			} else {
				profiles = v
			}
		case *widget.CheckGroup:
			if contains(v.Options, systemLabels["linux"]) {
				hosts = v
			}
			if contains(v.Options, moduleLabels["android"]) {
				modules = v
			}
			if contains(v.Options, archLabels["amd64"]) {
				arches = v
			}
		case *widget.Entry:
			if v.PlaceHolder != "" {
				dest = v
			}
		case *widget.Check:
			if v.Text == "Не скачивать недостающие программы" {
				offline = v
			}
		case *widget.Form:
			form = v
		case *container.AppTabs:
			tabs = v
		case *widget.Label:
			if strings.Contains(v.Text, "Варианты запуска:") {
				plan = v
			}
		}
	})
	if selector == nil || profiles == nil || hosts == nil || modules == nil || arches == nil || dest == nil || offline == nil || form == nil || tabs == nil || plan == nil {
		t.Fatal("Installer widgets not found")
	}
	profiles.SetSelected(profileLabels["custom"])
	hosts.SetSelected([]string{systemLabels["linux"]})
	modules.SetSelected([]string{moduleLabels["android"]})
	arches.SetSelected([]string{archLabels["amd64"]})
	dest.SetText("/tmp/devcheck-test")
	offline.SetChecked(true)
	selector.SetSelected("EN")
	if e.Language != English || a.Preferences().String("language") != "en" {
		t.Fatal("English preference was not applied")
	}
	if profiles.Selected != translate(English, profileLabels["custom"]) || !contains(hosts.Selected, translate(English, systemLabels["linux"])) || !contains(modules.Selected, translate(English, moduleLabels["android"])) || !contains(arches.Selected, archLabels["amd64"]) {
		t.Fatal("Selections were not preserved")
	}
	if dest.Text != "/tmp/devcheck-test" || !offline.Checked {
		t.Fatal("Destination or offline mode was reset")
	}
	if form.Items[0].Text != "Preset" || tabs.Items[0].Text != "Plan and limitations" || !strings.Contains(plan.Text, "Runs on: Linux on a PC") || !strings.Contains(plan.Text, "Connected Android device (ADB)") || !strings.Contains(plan.Text, "No downloads:") {
		t.Fatalf("English plan or labels not updated: %s", plan.Text)
	}
	selector.SetSelected("RU")
	if e.Language != Russian || profiles.Selected != profileLabels["custom"] || !contains(modules.Selected, moduleLabels["android"]) || !strings.Contains(plan.Text, "Где запускается: Linux на ПК") {
		t.Fatalf("Russian selection not restored: %s", plan.Text)
	}
}
