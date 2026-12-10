package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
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

func TestDownloadOptionalSHA256(t *testing.T) {
	payload := []byte("test archive")
	expected := fmt.Sprintf("%x", sha256.Sum256(payload))
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(payload) }))
	defer server.Close()
	e := fakeEngine(t)
	e.HTTPTransport = server.Client().Transport
	for _, tc := range []struct {
		name, pin, override string
		wantErr             bool
	}{
		{"no pinned hash", "", "", false},
		{"known hash", expected, "", false},
		{"incorrect known hash", fmt.Sprintf("%064d", 0), "", true},
		{"optional explicit hash", "", expected, false},
		{"cannot override known hash", expected, fmt.Sprintf("%064d", 0), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := Dependency{Name: "adb", URL: server.URL, SHA256: tc.pin}
			sum, verification, err := e.download(context.Background(), d, filepath.Join(t.TempDir(), "archive"), Options{Hashes: map[string]string{"adb": tc.override}})
			if (err != nil) != tc.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantErr {
				return
			}
			if sum != expected {
				t.Fatalf("unexpected hash: %s", sum)
			}
			want := "pinned SHA-256"
			if tc.pin == "" && tc.override == "" {
				want = "HTTPS; no independently pinned SHA-256"
			}
			if verification != want {
				t.Fatalf("verification: %q, want %q", verification, want)
			}
		})
	}
}
