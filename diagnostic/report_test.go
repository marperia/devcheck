package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadWholeFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "data")
	want := strings.Repeat("data\n", 5000)
	if e := os.WriteFile(p, []byte(want), 0600); e != nil {
		t.Fatal(e)
	}
	r := Report{}
	r.file("test", p)
	if r.Checks[0].Output != want {
		t.Fatal("incomplete read")
	}
}
func TestNormalizeLinux(t *testing.T) {
	r := Report{Platform: "linux", Checks: []Check{
		{Source: "/proc/cpuinfo", Status: "ok", Output: "processor: 0\nmodel name: CPU\nphysical id: 0\ncore id: 0\n\nprocessor: 1\nphysical id: 0\ncore id: 0\n"},
		{Source: "/proc/meminfo", Status: "ok", Output: "MemTotal: 1000 kB\nMemAvailable: 250 kB\nSwapTotal: 100 kB\nSwapFree: 20 kB"},
		{Source: "/sys/class/power_supply/BAT1/type", Status: "ok", Output: "Battery"},
		{Source: "/sys/class/power_supply/BAT1/charge_full", Status: "ok", Output: "2525000"},
		{Source: "/sys/class/power_supply/BAT1/charge_full_design", Status: "ok", Output: "3440000"},
		{Source: "/sys/class/hwmon/hwmon0/name", Status: "ok", Output: "k10temp"},
		{Source: "/sys/class/hwmon/hwmon0/temp1_input", Status: "ok", Output: "61000"},
	}}
	r.normalize()
	if r.Data["cpu"].(map[string]any)["logical_processors_observed"] != 2 {
		t.Fatal(r.Data)
	}
	if r.Data["memory"].(map[string]any)["used_percent"] != float64(75) {
		t.Fatal(r.Data)
	}
	b := r.Data["batteries"].([]map[string]any)[0]
	if b["full_mah"] != float64(2525) {
		t.Fatal(b)
	}
	if len(r.Findings) < 2 {
		t.Fatal(r.Findings)
	}
	dir := t.TempDir()
	if e := writeReport(dir, &r); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"report.json", "report.txt", "report.html", "raw/001.txt"} {
		if _, e := os.Stat(filepath.Join(dir, name)); e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile(filepath.Join(dir, "report.json"))
	if e != nil {
		t.Fatal(e)
	}
	var output map[string]any
	if e = json.Unmarshal(raw, &output); e != nil {
		t.Fatal(e)
	}
	c := output["checks"].([]any)[0].(map[string]any)
	if _, ok := c["output"]; ok {
		t.Fatal("raw output embedded")
	}
}
