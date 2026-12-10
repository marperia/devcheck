package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type resolvedTool struct {
	path   string
	prefix []string
}

func toolTarget() string {
	arch := runtime.GOARCH
	if arch == "arm" {
		arch = "armv7"
	}
	return runtime.GOOS + "-" + arch
}

func toolRoots() []string {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	dir := filepath.Dir(exe)
	roots := []string{filepath.Join(dir, "tools")}
	if filepath.Base(dir) == "bin" {
		roots = append(roots, filepath.Join(filepath.Dir(dir), "tools"))
	}
	return roots
}

func localTool(roots []string, name string) []string {
	// Never resolve an explicit user-provided path against the bundle.
	if filepath.Base(name) != name || strings.ContainsAny(name, "/\\") {
		return nil
	}
	stem := strings.TrimSuffix(strings.ToLower(name), ".exe")
	allowed := map[string]bool{"adb": true, "smartctl": true, "busybox": true, "lspci": true, "lsusb": true, "sensors": true, "dmidecode": true, "nvme": true}
	if !allowed[stem] {
		return nil
	}
	binary := stem
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	paths := []string{}
	for _, root := range roots {
		p := filepath.Join(root, toolTarget(), stem, binary)
		if st, e := os.Stat(p); e == nil && st.Mode().IsRegular() {
			paths = append(paths, p)
		}
	}
	return paths
}

func resolveTools(name string) []resolvedTool {
	result := []resolvedTool{}
	for _, p := range localTool(toolRoots(), name) {
		result = append(result, resolvedTool{path: p})
	}
	if p, e := exec.LookPath(name); e == nil {
		duplicate := false
		for _, x := range result {
			if x.path == p {
				duplicate = true
			}
		}
		if !duplicate {
			result = append(result, resolvedTool{path: p})
		}
	}
	// Only use applets compatible with the commands issued by devcheck.
	if runtime.GOOS == "linux" && map[string]bool{"cat": true, "df": true, "uname": true, "id": true, "ifconfig": true}[name] {
		for _, p := range localTool(toolRoots(), "busybox") {
			result = append(result, resolvedTool{path: p, prefix: []string{name}})
		}
	}
	return result
}
