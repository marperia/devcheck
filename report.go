package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const version = "0.2.0"

type Finding struct {
	Severity string `json:"severity"`
	Code     string `json:"code"`
	Message  string `json:"message"`
}

func fields(s string) map[string]string {
	m := map[string]string{}
	for _, line := range strings.Split(s, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if ok {
			m[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return m
}
func number(s string) (float64, bool) {
	f := strings.Fields(s)
	if len(f) == 0 {
		return 0, false
	}
	n, e := strconv.ParseFloat(f[0], 64)
	return n, e == nil
}
func (r *Report) finding(severity, code, message string) {
	r.Findings = append(r.Findings, Finding{severity, code, message})
}
func (r *Report) normalize() {
	r.Data = map[string]any{}
	r.Findings = []Finding{}
	sources := map[string]string{}
	for _, x := range r.Checks {
		if x.Status == "ok" && !x.Truncated {
			sources[x.Source] = strings.TrimSpace(x.Output)
		}
	}
	if r.Platform == "linux" || r.Platform == "android-adb" {
		cpuSource, memSource := "/proc/cpuinfo", "/proc/meminfo"
		if r.Platform == "android-adb" {
			for _, x := range r.Checks {
				if x.Status == "ok" {
					switch x.Name {
					case "cpu":
						cpuSource = x.Source
					case "memory":
						memSource = x.Source
					case "architecture":
						r.Architecture = strings.TrimSpace(x.Output)
					}
				}
			}
		}
		if s := sources[cpuSource]; s != "" {
			cpu := map[string]any{}
			var logical int
			cores := map[string]bool{}
			for _, block := range strings.Split(s, "\n\n") {
				f := fields(block)
				if _, ok := f["processor"]; !ok {
					continue
				}
				logical++
				if p, c := f["physical id"], f["core id"]; p != "" && c != "" {
					cores[p+":"+c] = true
				}
				if _, ok := cpu["model"]; !ok {
					if v := f["model name"]; v != "" {
						cpu["model"] = v
					}
				}
			}
			if logical > 0 {
				cpu["logical_processors_observed"] = logical
			}
			if len(cores) > 0 {
				cpu["physical_cores_observed"] = len(cores)
			}
			if len(cpu) > 0 {
				r.Data["cpu"] = cpu
			}
		}
		if s := sources[memSource]; s != "" {
			f := fields(s)
			m := map[string]any{}
			for k, v := range map[string]string{"MemTotal": "total_bytes", "MemAvailable": "available_bytes", "MemFree": "free_bytes", "SwapTotal": "swap_total_bytes", "SwapFree": "swap_free_bytes", "HardwareCorrupted": "hardware_corrupted_bytes"} {
				if n, ok := number(f[k]); ok {
					m[v] = int64(n * 1024)
				}
			}
			total, tok := number(f["MemTotal"])
			avail, aok := number(f["MemAvailable"])
			if tok && aok && total > 0 {
				m["used_percent"] = 100 * (total - avail) / total
			}
			st, stok := number(f["SwapTotal"])
			sf, sfok := number(f["SwapFree"])
			if stok && sfok && st > 0 {
				m["swap_used_percent"] = 100 * (st - sf) / st
				if (st-sf)/st > 0.5 {
					r.finding("info", "swap_used", "Занято более половины swap; это не доказывает активную подкачку.")
				}
			}
			if n, ok := number(f["HardwareCorrupted"]); ok && n > 0 {
				r.finding("warning", "memory_corruption", "Ядро сообщает о повреждённых страницах памяти.")
			}
			r.Data["memory"] = m
		}
	}
	if r.Platform == "linux" {
		system := map[string]any{}
		for k, p := range map[string]string{"board": "/sys/class/dmi/id/board_name", "model": "/sys/class/dmi/id/product_name", "bios": "/sys/class/dmi/id/bios_version"} {
			if v := sources[p]; v != "" {
				system[k] = v
			}
		}
		for _, line := range strings.Split(sources["/etc/os-release"], "\n") {
			k, v, ok := strings.Cut(line, "=")
			if ok && k == "PRETTY_NAME" {
				system["os"] = strings.Trim(v, "\"")
			}
		}
		if n, ok := number(sources["/proc/uptime"]); ok {
			system["uptime_seconds"] = n
		}
		r.Data["system"] = system
		paths := make([]string, 0, len(sources))
		for p := range sources {
			paths = append(paths, p)
		}
		sort.Strings(paths)
		batteries := []map[string]any{}
		for _, p := range paths {
			if !strings.HasPrefix(p, "/sys/class/power_supply/") || filepath.Base(p) != "type" || sources[p] != "Battery" {
				continue
			}
			base := filepath.Dir(p)
			b := map[string]any{"name": filepath.Base(base)}
			if n, ok := number(sources[base+"/capacity"]); ok {
				b["charge_percent"] = n
			}
			if v := sources[base+"/status"]; v != "" {
				b["status"] = v
			}
			for _, kind := range []string{"energy", "charge"} {
				full, ok := number(sources[base+"/"+kind+"_full"])
				design, dok := number(sources[base+"/"+kind+"_full_design"])
				if ok && dok && design > 0 && full >= 0 {
					unit := "mah"
					if kind == "energy" {
						unit = "mwh"
					}
					b["full_"+unit] = full / 1000
					b["design_"+unit] = design / 1000
					b["health_percent"] = 100 * full / design
					b["wear_percent"] = 100 * (1 - full/design)
					if full/design < 0.8 {
						r.finding("warning", "battery_wear", fmt.Sprintf("%s: остаточная ёмкость %.1f%% от проектной.", filepath.Base(base), 100*full/design))
					}
					break
				}
			}
			if n, ok := number(sources[base+"/cycle_count"]); ok {
				b["cycle_count_reported"] = n
			}
			batteries = append(batteries, b)
		}
		r.Data["batteries"] = batteries
		temperatures := []map[string]any{}
		for _, p := range paths {
			if !strings.HasPrefix(p, "/sys/class/hwmon/") || !strings.HasSuffix(p, "_input") || !strings.HasPrefix(filepath.Base(p), "temp") {
				continue
			}
			n, ok := number(sources[p])
			if !ok {
				continue
			}
			base := filepath.Dir(p)
			prefix := strings.TrimSuffix(p, "_input")
			sensor := map[string]any{"source": p, "device": sources[base+"/name"], "label": sources[prefix+"_label"], "temperature_c": n / 1000}
			if crit, ok := number(sources[prefix+"_crit"]); ok && crit > 0 {
				sensor["critical_c"] = crit / 1000
				if n >= crit {
					r.finding("critical", "temperature_critical", fmt.Sprintf("%s: достигнут критический порог.", p))
				}
			}
			temperatures = append(temperatures, sensor)
		}
		if len(temperatures) == 0 {
			for _, p := range paths {
				if strings.HasPrefix(p, "/sys/class/thermal/") && filepath.Base(p) == "temp" {
					if n, ok := number(sources[p]); ok {
						temperatures = append(temperatures, map[string]any{"source": p, "device": sources[filepath.Dir(p)+"/type"], "temperature_c": n / 1000})
					}
				}
			}
		}
		r.Data["temperatures"] = temperatures
		for _, x := range r.Checks {
			if x.Name == "smart_devices" && x.Status != "ok" {
				r.finding("unknown", "smart_unavailable", "SMART не проверен: "+x.Error)
			}
		}
		for _, x := range r.Checks {
			if x.Name == "processes" && x.Status == "ok" && !x.Truncated {
				rows := []map[string]any{}
				for i, line := range strings.Split(x.Output, "\n") {
					if i == 0 {
						continue
					}
					f := strings.Fields(line)
					if len(f) < 3 {
						continue
					}
					pid, e := strconv.Atoi(f[0])
					rss, e2 := strconv.ParseInt(f[1], 10, 64)
					if e != nil || e2 != nil {
						continue
					}
					rows = append(rows, map[string]any{"pid": pid, "rss_bytes": rss * 1024, "name": strings.Join(f[2:], " ")})
					if len(rows) == 10 {
						break
					}
				}
				r.Data["top_memory_processes"] = rows
			}
		}
	}
	if r.Platform == "linux" {
		r.normalizeSMART()
	}
	if len(r.Data) == 0 {
		r.finding("unknown", "normalization_unavailable", "Для этой платформы пока доступен только исходный сбор данных.")
	}
}

func writeReport(dir string, r *Report) error {
	r.normalize()
	raw := filepath.Join(dir, "raw")
	if err := os.MkdirAll(raw, 0700); err != nil {
		return err
	}
	var txt strings.Builder
	fmt.Fprintf(&txt, "devcheck %s | %s %s | %s\n\n", r.Version, r.Platform, r.Architecture, r.Time)
	for _, f := range r.Findings {
		fmt.Fprintf(&txt, "[%s] %s\n", f.Severity, f.Message)
	}
	data, err := json.MarshalIndent(r.Data, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintf(&txt, "\n%s\n\nИсточники данных (ok означает успешный сбор, а не исправность):\n", data)
	for i := range r.Checks {
		x := &r.Checks[i]
		if x.Output != "" {
			name := fmt.Sprintf("%03d.txt", i+1)
			if err := os.WriteFile(filepath.Join(raw, name), []byte(x.Output), 0600); err != nil {
				return err
			}
			x.RawFile = "raw/" + name
		}
		fmt.Fprintf(&txt, "[%s] %s: %s %s %s\n", x.Status, x.Name, x.Source, x.RawFile, x.Error)
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(dir, "report.json"), b, 0600); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(dir, "report.txt"), []byte(txt.String()), 0600); err != nil {
		return err
	}
	t, err := template.New("report").Parse(`<!doctype html><html lang="ru"><meta charset="utf-8"><title>devcheck</title><style>body{font:16px system-ui;max-width:1000px;margin:2em auto;padding:0 1em}pre{white-space:pre-wrap;overflow-wrap:anywhere;background:#eee;padding:1em}td{padding:.35em;border-bottom:1px solid #ccc}table{width:100%;border-collapse:collapse}</style><h1>devcheck {{.Report.Version}}</h1><p>{{.Report.Platform}} {{.Report.Architecture}} · {{.Report.Time}}</p><h2>Заключение</h2>{{range .Report.Findings}}<p><b>{{.Severity}}</b> — {{.Message}}</p>{{else}}<p>Автоматических замечаний нет. Это не гарантия исправности.</p>{{end}}<h2>Данные</h2><pre>{{.Data}}</pre><h2>Источники</h2><table>{{range .Report.Checks}}<tr><td>{{.Name}}</td><td>{{.Status}}</td><td>{{.Source}} {{.Error}}</td><td>{{if .RawFile}}<a href="{{.RawFile}}">Дамп</a>{{end}}</td></tr>{{end}}</table></html>`)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(filepath.Join(dir, "report.html"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer file.Close()
	return t.Execute(file, struct {
		Report *Report
		Data   string
	}{r, string(data)})
}
