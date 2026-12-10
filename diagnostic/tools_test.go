package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLocalToolResolution(t *testing.T) {
	root := t.TempDir()
	name := "adb"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(root, toolTarget(), "adb", name)
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, []byte("test"), 0700); e != nil {
		t.Fatal(e)
	}
	found := localTool([]string{root}, "adb")
	if len(found) != 1 || found[0] != path {
		t.Fatal(found)
	}
	if len(localTool([]string{root}, "../adb")) != 0 {
		t.Fatal("explicit path shadowed")
	}
	if len(localTool([]string{root}, "cmd.exe")) != 0 {
		t.Fatal("unexpected system binary")
	}
}
