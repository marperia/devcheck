package main

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
	"unicode"
)

func TestLocalizedPlans(t *testing.T) {
	e, err := NewEngine(fstest.MapFS{
		"profiles.json":                {Data: []byte(`{"platforms":{"linux":{"goos":"linux","architectures":["amd64"],"modules":{"system":["busybox"]},"limitations":["Windows hardware collection currently uses system APIs/commands; individual SMART analysis is not implemented."]},"macos":{"reason":"macOS diagnostic collector and launchers are not implemented"}},"profiles":{"full":{"linux":["system","ios"],"macos":["system"]}},"modules":["system","ios"]}`)},
		"dependencies.json":            {Data: []byte(`{"tools":[{"name":"busybox","targets":["linux-amd64"],"method":"deb","binary":"bin/busybox"}]}`)},
		"payload/devcheck-linux-amd64": {Data: []byte("diagnostic payload")},
	})
	if err != nil {
		t.Fatal(err)
	}
	o := Options{Profiles: []string{"full"}}
	e.Language = English
	en, err := e.Plan(o)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(append(en.Blockers, en.Limitations...), " ")
	if strings.ContainsFunc(joined, func(r rune) bool { return unicode.In(r, unicode.Cyrillic) }) {
		t.Fatalf("Untranslated English plan: %s", joined)
	}
	if !strings.Contains(joined, "module ios is not implemented") {
		t.Fatal(joined)
	}
	e.Language = Russian
	ru, err := e.Plan(o)
	if err != nil {
		t.Fatal(err)
	}
	joined = strings.Join(append(ru.Blockers, ru.Limitations...), " ")
	if !strings.Contains(joined, "Диагностика macOS") || !strings.Contains(joined, "отдельная диагностика SMART") {
		t.Fatal(joined)
	}
	if len(en.Targets) != len(ru.Targets) || en.Targets[0].Target != ru.Targets[0].Target {
		t.Fatal("Language changed build targets")
	}
}

func TestLocalizedErrorAndLog(t *testing.T) {
	e := fakeEngine(t)
	e.Language = English
	_, err := e.Build(context.Background(), Options{Profiles: []string{"linux"}})
	if got := errorText(English, err); got != "Specify a new toolkit folder" {
		t.Fatalf("English error: %q", got)
	}
	if got := errorText(Russian, err); got != "Укажите новый каталог комплекта" {
		t.Fatalf("Russian error: %q", got)
	}
	var event message
	e.LogMessage = func(m message) { event = m }
	e.log("Загрузка: %s/%s", "linux-amd64", "adb")
	if got := event.render(English); got != "Downloading: linux-amd64/adb" {
		t.Fatal(got)
	}
	if got := event.render(Russian); got != "Загрузка: linux-amd64/adb" {
		t.Fatal(got)
	}
}
