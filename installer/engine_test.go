package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func fakeEngine(t *testing.T) *Engine {
	t.Helper()
	e, err := NewEngine(fstest.MapFS{
		"profiles.json":                {Data: []byte(`{"platforms":{"linux":{"goos":"linux","architectures":["amd64"],"modules":{"system":["busybox"]}}},"profiles":{"full":{"linux":["system","ios"],"windows7":["system"]},"linux":{"linux":["system"]}},"modules":["system","ios"]}`)},
		"dependencies.json":            {Data: []byte(`{"tools":[{"name":"busybox","targets":["linux-amd64"],"method":"deb","binary":"bin/busybox"}]}`)},
		"payload/devcheck-linux-amd64": {Data: []byte("diagnostic payload")},
		"diagnostic.sh":                {Data: []byte("#!/bin/sh\n")},
	})
	if err != nil {
		t.Fatal(err)
	}
	return e
}
func TestGoPlanReportsMissingModules(t *testing.T) {
	e := fakeEngine(t)
	p, err := e.Plan(Options{Profiles: []string{"full"}})
	if err != nil || len(p.Targets) != 1 || len(p.Blockers) != 2 {
		t.Fatalf("%+v %v", p, err)
	}
}
func TestGoBundleOffline(t *testing.T) {
	e := fakeEngine(t)
	root := t.TempDir()
	cache := filepath.Join(root, "cache")
	src := filepath.Join(cache, "linux-amd64", "busybox")
	if err := os.MkdirAll(src, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "busybox"), []byte("tool"), 0700); err != nil {
		t.Fatal(err)
	}
	sum, err := hashFile(filepath.Join(src, "busybox"))
	if err != nil {
		t.Fatal(err)
	}
	if err = writeJSON(filepath.Join(src, "manifest.json"), ToolManifest{Name: "busybox", Target: "linux-amd64", Files: map[string]string{"busybox": sum}}); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "bundle")
	m, err := e.Build(context.Background(), Options{Profiles: []string{"linux"}, Out: out, Cache: cache, Offline: true})
	if err != nil || m.Status != "files-complete" {
		t.Fatalf("%+v %v", m, err)
	}
	if _, err = Verify(out); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(out, "linux", "bin", "devcheck-linux-amd64"), []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Verify(out); err == nil {
		t.Fatal("tampering accepted")
	}
}
func TestMissingCacheDoesNotPublish(t *testing.T) {
	e := fakeEngine(t)
	root := t.TempDir()
	out := filepath.Join(root, "bundle")
	_, err := e.Build(context.Background(), Options{Profiles: []string{"linux"}, Out: out, Cache: filepath.Join(root, "cache"), Offline: true})
	if err == nil {
		t.Fatal("missing tool accepted")
	}
	if _, err = os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("incomplete directory published")
	}
}
