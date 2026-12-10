package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// SMART is read-only. smartctl uses a bit mask as its exit status;
// health warnings must not be discarded as ordinary command failures.
func (r *Report) collectSMART() {
	if _, err := exec.LookPath("smartctl"); err != nil {
		return
	}
	paths, _ := filepath.Glob("/sys/block/*")
	for _, p := range paths {
		name := filepath.Base(p)
		if !strings.HasPrefix(name, "sd") && !strings.HasPrefix(name, "nvme") && !strings.HasPrefix(name, "hd") {
			continue
		}
		dev := filepath.Join("/dev", name)
		if _, err := os.Stat(dev); err != nil {
			continue
		}
		x := run(cmd("smartctl", "-j", "-a", dev))
		x.Name = "smart_health"
		if !x.Truncated && x.Status != "timeout" {
			var data map[string]any
			if json.Unmarshal([]byte(x.Output), &data) == nil {
				if info, ok := data["smartctl"].(map[string]any); ok {
					if n, ok := info["exit_status"].(float64); ok && int(n)&7 == 0 {
						x.Status = "ok"
						x.Error = ""
					}
				}
			}
		}
		r.Checks = append(r.Checks, x)
	}
}
func (r *Report) normalizeSMART() {
	disks := []map[string]any{}
	for _, x := range r.Checks {
		if x.Name != "smart_health" {
			continue
		}
		if x.Status != "ok" || x.Truncated {
			r.finding("unknown", "smart_read_failed", fmt.Sprintf("SMART не прочитан: %s (%s)", x.Source, x.Error))
			continue
		}
		var raw map[string]any
		if json.Unmarshal([]byte(x.Output), &raw) != nil {
			continue
		}
		d := map[string]any{"source": x.Source}
		for _, key := range []string{"model_name", "firmware_version", "user_capacity", "power_on_time", "temperature", "smart_status", "nvme_smart_health_information_log", "ata_smart_attributes"} {
			if value, ok := raw[key]; ok {
				d[key] = value
			}
		}
		if state, ok := raw["smart_status"].(map[string]any); ok {
			if passed, ok := state["passed"].(bool); ok && !passed {
				r.finding("critical", "smart_failed", "SMART сообщает о неисправности: "+x.Source)
			}
		}
		if info, ok := raw["smartctl"].(map[string]any); ok {
			if n, ok := info["exit_status"].(float64); ok && int(n)&248 != 0 {
				r.finding("warning", "smart_warning", "SMART сообщает о предупреждениях или зарегистрированных ошибках: "+x.Source)
			}
		}
		disks = append(disks, d)
	}
	if len(disks) > 0 {
		r.Data["smart"] = disks
	} else {
		r.finding("unknown", "smart_health_unverified", "Состояние накопителей по SMART не подтверждено.")
	}
}
