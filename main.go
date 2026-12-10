package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"
)

type Check struct {
	Executable string `json:"executable,omitempty"`
	Name       string `json:"name"`
	Source     string `json:"source"`
	Status     string `json:"status"`
	Output     string `json:"-"`
	RawFile    string `json:"raw_file,omitempty"`
	Truncated  bool   `json:"truncated,omitempty"`
	Error      string `json:"error,omitempty"`
}
type Report struct {
	Schema       int            `json:"schema"`
	Platform     string         `json:"platform"`
	Architecture string         `json:"architecture"`
	Time         string         `json:"time"`
	Version      string         `json:"version"`
	Checks       []Check        `json:"checks"`
	Data         map[string]any `json:"data"`
	Findings     []Finding      `json:"findings"`
}
type candidate struct {
	name string
	args []string
}

func cmd(n string, a ...string) candidate { return candidate{n, a} }
func run(c candidate) Check {
	r := Check{Source: strings.Join(append([]string{c.name}, c.args...), " "), Status: "unavailable"}
	resolved := resolveTools(c.name)
	if len(resolved) == 0 {
		r.Error = "executable not found in portable tools or PATH"
		return r
	}
	attempts := []string{}
	for _, tool := range resolved {
		r.Executable = tool.path
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		args := append(append([]string{}, tool.prefix...), c.args...)
		if filepath.Base(c.name) == "smartctl" && filepath.IsAbs(tool.path) {
			db := filepath.Join(filepath.Dir(tool.path), "drivedb.h")
			if _, err := os.Stat(db); err == nil {
				args = append([]string{"-B", db}, args...)
			}
		}
		command := exec.CommandContext(ctx, tool.path, args...)
		command.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")
		b, err := command.CombinedOutput()
		timedOut := ctx.Err() != nil
		cancel()
		r.Output = strings.ToValidUTF8(string(b), "�")
		r.Truncated = false
		if len(r.Output) > 1024*1024 {
			r.Output = r.Output[:1024*1024]
			for !utf8.ValidString(r.Output) {
				r.Output = r.Output[:len(r.Output)-1]
			}
			r.Output += "\n[truncated]"
			r.Truncated = true
		}
		if timedOut {
			r.Status = "timeout"
			r.Error = "command timed out"
			return r
		}
		if err == nil {
			r.Status = "ok"
			r.Error = ""
			return r
		}
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || (exitErr.ExitCode() == 127 && strings.Contains(r.Output, "error while loading shared libraries")) {
			attempts = append(attempts, tool.path+": "+err.Error()+" "+strings.TrimSpace(r.Output))
			continue
		}
		r.Status = "failed"
		r.Error = err.Error()
		return r
	}
	r.Error = strings.Join(attempts, "; ")
	return r
}
func (r *Report) add(n string, cs ...candidate) {
	for _, c := range cs {
		x := run(c)
		x.Name = n
		r.Checks = append(r.Checks, x)
		if x.Status == "ok" && strings.TrimSpace(x.Output) != "" {
			return
		}
	}
}
func (r *Report) file(n, p string) {
	x := Check{Name: n, Source: p, Status: "ok"}
	f, e := os.Open(p)
	if e != nil {
		x.Status = "unavailable"
		x.Error = e.Error()
	} else {
		defer f.Close()
		b, e := io.ReadAll(io.LimitReader(f, 1024*1024+1))
		if len(b) > 1024*1024 {
			b = b[:1024*1024]
			x.Truncated = true
		}
		x.Output = strings.ToValidUTF8(string(b), "�")
		if e != nil {
			x.Status = "failed"
			x.Error = e.Error()
		}
	}
	r.Checks = append(r.Checks, x)
}
func (r *Report) linux(raw bool) {
	for _, p := range []string{"/etc/os-release", "/proc/cpuinfo", "/proc/meminfo", "/proc/uptime", "/proc/loadavg", "/sys/class/dmi/id/board_name", "/sys/class/dmi/id/product_name", "/sys/class/dmi/id/bios_version"} {
		r.file("system", p)
	}
	r.add("kernel", cmd("uname", "-a"))
	r.add("privileges", cmd("id"))
	r.add("storage", cmd("lsblk", "-o", "NAME,SIZE,TYPE,FSTYPE,MODEL,ROTA"), cmd("cat", "/proc/partitions"))
	r.add("free_space", cmd("df", "-h"))
	r.add("pci", cmd("lspci", "-nn"))
	r.add("usb", cmd("lsusb"))
	r.add("network", cmd("ip", "-br", "link"), cmd("ifconfig", "-a"), cmd("cat", "/proc/net/dev"))
	r.add("temperatures", cmd("sensors"))
	r.add("smart_devices", cmd("smartctl", "--scan-open"))
	r.collectSMART()
	r.add("processes", cmd("ps", "-eo", "pid,rss,comm", "--sort=-rss"))
	r.file("memory_pressure", "/proc/pressure/memory")
	r.file("vmstat", "/proc/vmstat")
	for _, pattern := range []string{"/sys/class/thermal/thermal_zone*/type", "/sys/class/thermal/thermal_zone*/temp", "/sys/class/hwmon/hwmon*/name", "/sys/class/hwmon/hwmon*/temp*_label", "/sys/class/hwmon/hwmon*/temp*_input", "/sys/class/hwmon/hwmon*/temp*_crit", "/sys/class/power_supply/*/type", "/sys/class/power_supply/*/capacity", "/sys/class/power_supply/*/status", "/sys/class/power_supply/*/energy_full*", "/sys/class/power_supply/*/charge_full*", "/sys/class/power_supply/*/cycle_count"} {
		paths, _ := filepath.Glob(pattern)
		for _, p := range paths {
			r.file("sensor", p)
		}
	}
	if raw {
		r.add("kernel_log", cmd("dmesg", "--level=err,warn"), cmd("journalctl", "-k", "-p", "warning", "-n", "200", "--no-pager"))
		r.add("system_log", cmd("journalctl", "-p", "warning", "-n", "200", "--no-pager"))
	}
}
func ps(s string) candidate {
	return cmd("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", s)
}
func (r *Report) windows(raw bool) {
	r.add("system", cmd("systeminfo.exe"), cmd("cmd.exe", "/d", "/c", "ver"))
	r.add("cpu", ps("Get-CimInstance Win32_Processor | Format-List Name,NumberOfCores,NumberOfLogicalProcessors,MaxClockSpeed"), cmd("wmic.exe", "cpu", "get", "Name,NumberOfCores,MaxClockSpeed"), cmd("reg.exe", "query", `HKLM\HARDWARE\DESCRIPTION\System\CentralProcessor\0`))
	r.add("memory", ps("Get-CimInstance Win32_PhysicalMemory | Format-List Capacity,Speed,Manufacturer"), cmd("wmic.exe", "memorychip", "get", "Capacity,Speed"))
	r.add("board", ps("Get-CimInstance Win32_BaseBoard | Format-List Manufacturer,Product"), cmd("wmic.exe", "baseboard", "get", "Manufacturer,Product"))
	r.add("storage", ps("Get-CimInstance Win32_DiskDrive | Format-List Model,Size,Status"), cmd("wmic.exe", "diskdrive", "get", "Model,Size,Status"))
	r.add("volumes", ps("Get-Volume | Format-Table DriveLetter,FileSystem,Size,SizeRemaining,HealthStatus"), cmd("wmic.exe", "logicaldisk", "get", "DeviceID,Size,FreeSpace"))
	r.add("graphics", ps("Get-CimInstance Win32_VideoController | Format-List Name,DriverVersion,AdapterRAM,VideoModeDescription"), cmd("wmic.exe", "path", "Win32_VideoController", "get", "Name,DriverVersion"))
	r.add("battery", ps("Get-CimInstance Win32_Battery | Format-List Name,EstimatedChargeRemaining,BatteryStatus"), cmd("wmic.exe", "path", "Win32_Battery", "get", "Name,EstimatedChargeRemaining"))
	r.add("drivers", cmd("driverquery.exe", "/fo", "csv"))
	r.add("network", cmd("ipconfig.exe", "/all"))
	r.add("disk_health", ps("Get-PhysicalDisk | Format-Table FriendlyName,MediaType,HealthStatus,OperationalStatus,Size"))
	if raw {
		r.add("system_errors", cmd("wevtutil.exe", "qe", "System", "/q:*[System[(Level=1 or Level=2 or Level=3)]]", "/c:100", "/rd:true", "/f:text"))
		r.add("application_errors", cmd("wevtutil.exe", "qe", "Application", "/q:*[System[(Level=1 or Level=2)]]", "/c:100", "/rd:true", "/f:text"))
	}
}
func (r *Report) android(adb, serial string, raw bool) {
	base := []string{}
	if serial != "" {
		base = append(base, "-s", serial)
	}
	a := func(v ...string) candidate { return cmd(adb, append(append([]string{}, base...), v...)...) }
	r.Platform = "android-adb"
	r.Architecture = "unknown"
	r.add("connection", a("get-state"))
	if r.Checks[len(r.Checks)-1].Status != "ok" {
		return
	}
	for _, v := range [][]string{{"cpu", "cat", "/proc/cpuinfo"}, {"memory", "cat", "/proc/meminfo"}, {"storage", "df", "-h"}, {"battery", "dumpsys", "battery"}, {"thermal", "dumpsys", "thermalservice"}, {"display", "dumpsys", "display"}, {"codecs", "dumpsys", "media.codec"}, {"gpu", "dumpsys", "SurfaceFlinger"}, {"android_version", "getprop", "ro.build.version.release"}, {"model", "getprop", "ro.product.model"}, {"architecture", "getprop", "ro.product.cpu.abi"}, {"boot_reason", "getprop", "ro.boot.bootreason"}, {"uptime", "uptime"}} {
		r.add(v[0], a(append([]string{"shell"}, v[1:]...)...))
	}
	if raw {
		r.add("properties", a("shell", "getprop"))
		r.add("logcat", a("logcat", "-d", "-t", "1000"))
	}
}
func main() {
	out := flag.String("out", "reports", "report directory")
	android := flag.Bool("android", false, "collect via authorized ADB")
	adb := flag.String("adb", "adb", "path to ADB executable")
	serial := flag.String("serial", "", "ADB serial")
	raw := flag.Bool("raw", false, "include logs that may contain personal data")
	flag.Parse()
	r := Report{Schema: 2, Version: version, Platform: runtime.GOOS, Architecture: runtime.GOARCH, Time: time.Now().UTC().Format(time.RFC3339), Checks: []Check{}}
	if *android {
		r.android(*adb, *serial, *raw)
	} else {
		switch runtime.GOOS {
		case "linux":
			r.linux(*raw)
		case "windows":
			r.windows(*raw)
		default:
			r.add("system", cmd("uname", "-a"))
		}
	}
	if e := os.MkdirAll(*out, 0700); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	dir, e := os.MkdirTemp(*out, r.Platform+"-"+time.Now().Format("20060102-150405")+"-")
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	if e = writeReport(dir, &r); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	fmt.Println(dir)
}
