package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

type Platform struct {
	GoOS          string              `json:"goos"`
	Architectures []string            `json:"architectures"`
	Modules       map[string][]string `json:"modules"`
	Reason        string              `json:"reason"`
	Limitations   []string            `json:"limitations"`
}
type Catalog struct {
	Platforms map[string]Platform            `json:"platforms"`
	Profiles  map[string]map[string][]string `json:"profiles"`
	Aliases   map[string]string              `json:"aliases"`
	Modules   []string                       `json:"modules"`
}
type Dependency struct {
	Name       string   `json:"name"`
	Targets    []string `json:"targets"`
	Method     string   `json:"method"`
	Package    string   `json:"package"`
	Version    string   `json:"version"`
	URL        string   `json:"url"`
	SHA256     string   `json:"sha256"`
	MemberRoot string   `json:"member_root"`
	Binary     string   `json:"binary"`
	Extra      []string `json:"extra"`
}
type Target struct {
	Platform      string   `json:"platform"`
	Target        string   `json:"target"`
	Modules       []string `json:"modules"`
	Tools         []string `json:"tools"`
	PreparedTools []string `json:"prepared_tools,omitempty"`
	RequiredFiles []string `json:"required_files,omitempty"`
}
type Plan struct {
	Targets     []Target `json:"targets"`
	Blockers    []string `json:"blockers"`
	Limitations []string `json:"limitations"`
}
type Manifest struct {
	Schema int    `json:"schema"`
	Status string `json:"status"`
	Plan
	Files map[string]string `json:"files"`
}
type ToolManifest struct {
	Name          string            `json:"name"`
	Target        string            `json:"target"`
	Method        string            `json:"method"`
	Source        string            `json:"source"`
	Version       string            `json:"version"`
	ArchiveSHA256 string            `json:"archive_sha256"`
	Verification  string            `json:"verification"`
	Files         map[string]string `json:"files"`
}
type Options struct {
	Profiles, Systems, Architectures, Modules []string
	Out, Cache                                string
	Offline, AllowIncomplete                  bool
	Hashes                                    map[string]string
}
type Engine struct {
	Assets        fs.FS
	Catalog       Catalog
	Dependencies  map[string]Dependency
	Log           func(string)
	HTTPTransport http.RoundTripper
	Language      Language
	LogMessage    func(message)
}

func contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}
func unique(values []string) []string {
	out := []string{}
	for _, v := range values {
		if !contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
func parseList(v string) []string {
	out := []string{}
	for _, x := range strings.Split(v, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return unique(out)
}
func readJSON(path string, value any) error {
	b, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	return json.Unmarshal(b, value)
}
func writeJSON(path string, value any) error {
	b, e := json.MarshalIndent(value, "", "  ")
	if e != nil {
		return e
	}
	return os.WriteFile(path, append(b, '\n'), 0644)
}
func (e *Engine) log(format string, args ...any) {
	m := message{format, args}
	if e.LogMessage != nil {
		e.LogMessage(m)
	}
	if e.Log != nil {
		e.Log(m.render(e.Language))
	}
}
func NewEngine(assets fs.FS) (*Engine, error) {
	e := &Engine{Assets: assets, Dependencies: map[string]Dependency{}}
	b, err := fs.ReadFile(assets, "profiles.json")
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(b, &e.Catalog); err != nil {
		return nil, err
	}
	var d struct {
		Tools []Dependency `json:"tools"`
	}
	b, err = fs.ReadFile(assets, "dependencies.json")
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(b, &d); err != nil {
		return nil, err
	}
	for _, dep := range d.Tools {
		for _, t := range dep.Targets {
			e.Dependencies[t+"/"+dep.Name] = dep
		}
	}
	return e, nil
}
func (e *Engine) canonical(name string) string {
	if a := e.Catalog.Aliases[name]; a != "" {
		return a
	}
	return name
}
func (e *Engine) selection(o Options) (map[string][]string, error) {
	if len(o.Profiles) > 0 && len(o.Systems) > 0 {
		return nil, newError("Выберите либо профили, либо ОС")
	}
	result := map[string][]string{}
	if len(o.Systems) > 0 {
		for _, n := range o.Systems {
			n = e.canonical(n)
			if _, ok := e.Catalog.Platforms[n]; !ok && n != "routers" && n != "rescue" {
				return nil, newError("Неизвестная ОС: %s", n)
			}
			m := []string{"system", "hardware", "network"}
			if n == "android-native" {
				m = []string{"native"}
			} else if n == "routers" || n == "rescue" {
				m = []string{n}
			}
			result[n] = m
		}
	} else {
		profiles := o.Profiles
		if len(profiles) == 0 {
			profiles = []string{"full"}
		}
		for _, n := range profiles {
			p, ok := e.Catalog.Profiles[e.canonical(n)]
			if !ok {
				return nil, newError("Неизвестный профиль: %s", n)
			}
			for s, m := range p {
				result[s] = unique(append(result[s], m...))
			}
		}
	}
	if len(o.Modules) > 0 {
		for _, m := range o.Modules {
			if !contains(e.Catalog.Modules, m) {
				return nil, newError("Неизвестный модуль: %s", m)
			}
		}
		for s := range result {
			result[s] = unique(o.Modules)
		}
	}
	for _, a := range o.Architectures {
		if !contains([]string{"386", "amd64", "arm64", "armv7"}, a) {
			return nil, newError("Неизвестная архитектура: %s", a)
		}
	}
	return result, nil
}
func (e *Engine) Plan(o Options) (Plan, error) {
	p := Plan{Targets: []Target{}, Blockers: []string{}, Limitations: []string{}}
	selected, err := e.selection(o)
	if err != nil {
		return p, err
	}
	for _, name := range sortedKeys(selected) {
		platform, ok := e.Catalog.Platforms[name]
		if !ok || platform.Reason != "" {
			reason := platform.Reason
			if reason == "" {
				reason = "модуль ещё не реализован"
			}
			p.Blockers = append(p.Blockers, name+": "+translate(e.Language, reason))
			continue
		}
		matched := false
		for _, arch := range platform.Architectures {
			if len(o.Architectures) > 0 && !contains(o.Architectures, arch) {
				continue
			}
			matched = true
			t := Target{Platform: name, Target: platform.GoOS + "-" + arch, Modules: []string{}, Tools: []string{}}
			for _, m := range selected[name] {
				deps, ok := platform.Modules[m]
				if !ok {
					p.Blockers = append(p.Blockers, textf(e.Language, "%s/%s: модуль %s не реализован", name, arch, m))
					continue
				}
				missing := []string{}
				for _, d := range deps {
					if _, ok := e.Dependencies[t.Target+"/"+d]; !ok {
						missing = append(missing, d)
					}
				}
				if len(missing) > 0 {
					p.Blockers = append(p.Blockers, textf(e.Language, "%s/%s: %s: отсутствуют %s", name, arch, m, strings.Join(missing, ", ")))
					continue
				}
				t.Modules = append(t.Modules, m)
				t.Tools = unique(append(t.Tools, deps...))
			}
			if len(t.Modules) == 0 {
				continue
			}
			sort.Strings(t.Tools)
			if _, err := fs.Stat(e.Assets, "payload/"+binaryName(t.Target)); err != nil {
				p.Blockers = append(p.Blockers, textf(e.Language, "%s: бинарник не включён в сборщик", t.Target))
				continue
			}
			p.Targets = append(p.Targets, t)
			for _, name := range t.Tools {
				d := e.Dependencies[t.Target+"/"+name]
				if (d.Method == "zip" || d.Method == "nsis") && d.SHA256 == "" && o.Hashes[name] == "" {
					p.Limitations = append(p.Limitations, textf(e.Language, "%s: %s — загрузка по HTTPS; исходная контрольная сумма не задана", t.Target, name))
				}
			}
			for _, name := range t.Tools {
				if e.Dependencies[t.Target+"/"+name].Method == "deb" && name != "busybox" {
					p.Limitations = append(p.Limitations, textf(e.Language, "%s: Debian-утилиты могут требовать совместимые библиотеки", t.Target))
					break
				}
			}
			for _, limitation := range platform.Limitations {
				p.Limitations = append(p.Limitations, translate(e.Language, limitation))
			}
		}
		if !matched {
			p.Blockers = append(p.Blockers, textf(e.Language, "%s: нет выбранной совместимой архитектуры", name))
		}
	}
	p.Limitations = unique(p.Limitations)
	return p, nil
}
func binaryName(t string) string {
	n := "devcheck-" + t
	if strings.HasPrefix(t, "windows-") {
		n += ".exe"
	}
	return n
}
func hashFile(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return "", e
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func safePath(root, rel string) (string, error) {
	if !fs.ValidPath(rel) || strings.ContainsAny(rel, "\\:") || rel == "." {
		return "", newError("Недопустимый путь: %s", rel)
	}
	p := root
	for _, part := range strings.Split(rel, "/") {
		p = filepath.Join(p, part)
		if st, err := os.Lstat(p); err == nil && st.Mode()&os.ModeSymlink != 0 {
			return "", newError("Символическая ссылка: %s", rel)
		}
	}
	return p, nil
}
func inventory(root string) (map[string]string, error) {
	result := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return newError("Необычный файл: %s", p)
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "bundle.json" {
			return nil
		}
		result[rel], err = hashFile(p)
		return err
	})
	return result, err
}
func copyReader(dst string, r io.Reader, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
func copyFile(src, dst string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return newError("Необычный файл: %s", src)
	}
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	return copyReader(dst, f, info.Mode().Perm())
}
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		to := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(to, 0755)
		}
		return copyFile(p, to)
	})
}
func (e *Engine) copyAsset(name, dst string, mode fs.FileMode) error {
	f, err := e.Assets.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	return copyReader(dst, f, mode)
}
func DefaultCache() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return filepath.Join(os.TempDir(), "devcheck-cache", "tools")
	}
	return filepath.Join(dir, "devcheck", "tools")
}
func checkTool(root, target string, d Dependency) error {
	var m ToolManifest
	if err := readJSON(filepath.Join(root, "manifest.json"), &m); err != nil {
		return err
	}
	if m.Name != d.Name || m.Target != target || (d.Version != "" && m.Version != d.Version) || (d.SHA256 != "" && !strings.EqualFold(d.SHA256, m.ArchiveSHA256)) {
		return newError("Манифест утилиты не соответствует каталогу")
	}
	if _, ok := m.Files[filepath.Base(d.Binary)]; !ok {
		return newError("Исполняемый файл отсутствует")
	}
	actual, err := inventory(root)
	if err != nil {
		return err
	}
	delete(actual, "manifest.json")
	if len(actual) != len(m.Files) {
		return newError("Состав кеша изменился")
	}
	for rel, sum := range m.Files {
		if _, err := safePath(root, rel); err != nil {
			return err
		}
		if actual[rel] != sum {
			return newError("Неверная контрольная сумма: %s", rel)
		}
	}
	return nil
}
func (e *Engine) command(ctx context.Context, dir, name string, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	b, err := cmd.CombinedOutput()
	if len(b) > 0 {
		e.log("%s", strings.TrimSpace(string(b)))
	}
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
func (e *Engine) download(ctx context.Context, d Dependency, path string, o Options) (string, string, error) {
	expected := d.SHA256
	if v := o.Hashes[d.Name]; v != "" {
		if expected != "" && !strings.EqualFold(v, expected) {
			return "", "", newError("Нельзя переопределять закреплённый SHA-256")
		}
		expected = v
	}
	if expected != "" {
		if b, err := hex.DecodeString(expected); err != nil || len(b) != 32 {
			return "", "", newError("Некорректный SHA-256")
		}
	}
	if !strings.HasPrefix(d.URL, "https://") {
		return "", "", newError("Разрешён только HTTPS")
	}
	client := &http.Client{Transport: e.HTTPTransport, Timeout: 4 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if r.URL.Scheme != "https" || len(via) > 10 {
			return newError("Небезопасное перенаправление")
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.URL, nil)
	if err != nil {
		return "", "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", "", fmt.Errorf("HTTP %s", resp.Status)
	}
	const max = 256 << 20
	if err = copyReader(path, io.LimitReader(resp.Body, max+1), 0600); err != nil {
		return "", "", err
	}
	st, err := os.Stat(path)
	if err != nil {
		return "", "", err
	}
	if st.Size() > max {
		return "", "", newError("Архив слишком большой")
	}
	got, err := hashFile(path)
	if err != nil {
		return "", "", err
	}
	if expected != "" && !strings.EqualFold(expected, got) {
		return "", "", newError("SHA-256 не совпадает")
	}
	verification := "pinned SHA-256"
	if expected == "" {
		verification = "HTTPS; no independently pinned SHA-256"
		e.log("Предупреждение: %s скачан по HTTPS без заранее известной контрольной суммы; фактический SHA-256 сохранён.", d.Name)
	}
	return got, verification, nil
}
func unpackZip(path, dst string, d Dependency) error {
	z, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer z.Close()
	var total uint64
	for _, f := range z.File {
		prefix := d.MemberRoot + "/"
		if !strings.HasPrefix(f.Name, prefix) || f.FileInfo().IsDir() {
			continue
		}
		if !f.Mode().IsRegular() {
			return newError("Необычный файл ZIP")
		}
		total += f.UncompressedSize64
		if total > 512<<20 {
			return newError("ZIP слишком большой")
		}
		rel := strings.TrimPrefix(f.Name, prefix)
		to, err := safePath(dst, rel)
		if err != nil {
			return err
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		mode := fs.FileMode(0644)
		if f.Mode()&0111 != 0 || rel == d.Binary {
			mode = 0755
		}
		err = copyReader(to, r, mode)
		r.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
func (e *Engine) prepare(ctx context.Context, target string, d Dependency, o Options) (string, error) {
	cache := o.Cache
	if cache == "" {
		cache = DefaultCache()
	}
	dest := filepath.Join(cache, target, d.Name)
	if err := checkTool(dest, target, d); err == nil {
		if sum := o.Hashes[d.Name]; sum != "" {
			var m ToolManifest
			if err := readJSON(filepath.Join(dest, "manifest.json"), &m); err != nil || !strings.EqualFold(sum, m.ArchiveSHA256) {
				return "", newError("Кеш не соответствует заданной SHA-256")
			}
		}
		e.log("Используем ранее скачанную программу: %s/%s", target, d.Name)
		return dest, nil
	}
	if _, err := os.Stat(dest); err == nil {
		return "", newError("Повреждённый или несовместимый кеш: %s (удалите или переместите его вручную)", dest)
	}
	if o.Offline {
		return "", newError("Программа не скачана: %s/%s", target, d.Name)
	}
	e.log("Загрузка: %s/%s", target, d.Name)
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return "", err
	}
	temp, err := os.MkdirTemp(filepath.Dir(dest), ".prepare-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(temp)
	stage := filepath.Join(temp, "stage")
	if err = os.Mkdir(stage, 0755); err != nil {
		return "", err
	}
	m := ToolManifest{Name: d.Name, Target: target, Method: d.Method, Source: d.URL, Version: d.Version}
	switch d.Method {
	case "deb":
		if runtime.GOOS != "linux" {
			return "", newError("Извлечение Debian-пакетов требует Linux, apt-get и dpkg-deb")
		}
		arch := map[string]string{"amd64": "amd64", "386": "i386", "arm64": "arm64", "armv7": "armhf"}[strings.TrimPrefix(target, "linux-")]
		if err = e.command(ctx, temp, "apt-get", "download", d.Package+":"+arch); err != nil {
			return "", err
		}
		packages, err := filepath.Glob(filepath.Join(temp, "*.deb"))
		if err != nil || len(packages) != 1 {
			return "", newError("Ожидался один Debian-пакет")
		}
		pkg := packages[0]
		m.ArchiveSHA256, err = hashFile(pkg)
		if err != nil {
			return "", err
		}
		v, err := exec.CommandContext(ctx, "dpkg-deb", "-f", pkg, "Version").Output()
		if err != nil {
			return "", err
		}
		m.Version = strings.TrimSpace(string(v))
		m.Source = d.Package
		m.Verification = "APT repository metadata"
		unpacked := filepath.Join(temp, "unpacked")
		if err = e.command(ctx, temp, "dpkg-deb", "-x", pkg, unpacked); err != nil {
			return "", err
		}
		src := filepath.Join(unpacked, filepath.FromSlash(d.Binary))
		if _, err = os.Stat(src); err != nil && strings.HasPrefix(d.Binary, "bin/") {
			src = filepath.Join(unpacked, "usr", filepath.FromSlash(d.Binary))
		}
		if err = copyFile(src, filepath.Join(stage, filepath.Base(d.Binary))); err != nil {
			return "", err
		}
		for _, rel := range append(append([]string{}, d.Extra...), "usr/share/doc/"+d.Package+"/copyright") {
			src = filepath.Join(unpacked, filepath.FromSlash(rel))
			if _, err = os.Stat(src); err == nil {
				if err = copyFile(src, filepath.Join(stage, filepath.Base(rel))); err != nil {
					return "", err
				}
			}
		}
	case "zip", "nsis":
		archive := filepath.Join(temp, "archive")
		m.ArchiveSHA256, m.Verification, err = e.download(ctx, d, archive, o)
		if err != nil {
			return "", err
		}
		if d.Method == "zip" {
			if err = unpackZip(archive, stage, d); err != nil {
				return "", err
			}
		} else {
			seven, err := exec.LookPath("7zz")
			if err != nil {
				seven, err = exec.LookPath("7z")
			}
			if err != nil {
				return "", newError("Для NSIS нужен 7-Zip на машине подготовки")
			}
			unpacked := filepath.Join(temp, "unpacked")
			args := []string{"x", archive, d.Binary}
			args = append(args, d.Extra...)
			args = append(args, "-y", "-o"+unpacked)
			if err = e.command(ctx, temp, seven, args...); err != nil {
				return "", err
			}
			for _, rel := range append([]string{d.Binary}, d.Extra...) {
				if err = copyFile(filepath.Join(unpacked, filepath.FromSlash(rel)), filepath.Join(stage, filepath.Base(rel))); err != nil {
					return "", err
				}
			}
		}
	default:
		return "", newError("Неизвестный метод: %s", d.Method)
	}
	m.Files, err = inventory(stage)
	if err != nil {
		return "", err
	}
	if err = writeJSON(filepath.Join(stage, "manifest.json"), m); err != nil {
		return "", err
	}
	if err = checkTool(stage, target, d); err != nil {
		return "", err
	}
	if err = os.Rename(stage, dest); err != nil {
		return "", err
	}
	return dest, nil
}
func within(path, parent string) bool {
	rel, err := filepath.Rel(parent, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}
func (e *Engine) Build(ctx context.Context, o Options) (Manifest, error) {
	p, err := e.Plan(o)
	m := Manifest{Schema: 1, Status: "incomplete", Plan: p}
	if err != nil {
		return m, err
	}
	if len(p.Blockers) > 0 && !o.AllowIncomplete {
		return m, newError("План неполный: %s", strings.Join(p.Blockers, "; "))
	}
	if len(p.Targets) == 0 {
		return m, newError("Нет реализованных целей")
	}
	if strings.TrimSpace(o.Out) == "" {
		return m, newError("Укажите новый каталог комплекта")
	}
	out, err := filepath.Abs(o.Out)
	if err != nil {
		return m, err
	}
	if o.Cache == "" {
		o.Cache = DefaultCache()
	}
	o.Cache, err = filepath.Abs(o.Cache)
	if err != nil {
		return m, err
	}
	if within(out, o.Cache) || within(o.Cache, out) {
		return m, newError("Каталог комплекта пересекается с кешем")
	}
	if _, err = os.Lstat(out); !os.IsNotExist(err) {
		return m, newError("Каталог назначения уже существует")
	}
	if err = os.MkdirAll(filepath.Dir(out), 0755); err != nil {
		return m, err
	}
	temp, err := os.MkdirTemp(filepath.Dir(out), ".devcheck-")
	if err != nil {
		return m, err
	}
	defer os.RemoveAll(temp)
	stage := filepath.Join(temp, "bundle")
	if err = os.Mkdir(stage, 0755); err != nil {
		return m, err
	}
	m.Targets = []Target{}
	for _, t := range p.Targets {
		if err = ctx.Err(); err != nil {
			return m, err
		}
		e.log("Подготовка %s", t.Target)
		base := t.Platform + "/bin/" + binaryName(t.Target)
		t.RequiredFiles = []string{base}
		if err = e.copyAsset("payload/"+binaryName(t.Target), filepath.Join(stage, filepath.FromSlash(base)), 0755); err != nil {
			return m, err
		}
		for _, name := range t.Tools {
			src, err := e.prepare(ctx, t.Target, e.Dependencies[t.Target+"/"+name], o)
			if err != nil {
				m.Blockers = append(m.Blockers, t.Target+"/"+name+": "+errorText(e.Language, err))
				e.log("%s/%s: %s", t.Target, name, err)
				if !o.AllowIncomplete {
					return m, err
				}
				continue
			}
			rel := t.Platform + "/tools/" + t.Target + "/" + name
			dst := filepath.Join(stage, filepath.FromSlash(rel))
			if err = copyTree(src, dst); err != nil {
				return m, err
			}
			files, err := inventory(dst)
			if err != nil {
				return m, err
			}
			for _, f := range sortedKeys(files) {
				t.RequiredFiles = append(t.RequiredFiles, rel+"/"+f)
			}
			t.PreparedTools = append(t.PreparedTools, name)
		}
		m.Targets = append(m.Targets, t)
	}
	platforms := map[string]bool{}
	for _, t := range m.Targets {
		platforms[t.Platform] = platforms[t.Platform] || contains(t.Modules, "android")
	}
	for name, mobile := range platforms {
		names := []string{"diagnostic.sh"}
		if name == "windows-modern" {
			names = []string{"diagnostic.bat", "diagnostic.ps1"}
		}
		if mobile {
			if name == "linux" {
				names = append(names, "android.sh")
			} else {
				names = append(names, "android.bat")
			}
		}
		for _, n := range names {
			rel := name + "/" + n
			if err = e.copyAsset(n, filepath.Join(stage, filepath.FromSlash(rel)), 0755); err != nil {
				return m, err
			}
			for i := range m.Targets {
				if m.Targets[i].Platform == name {
					m.Targets[i].RequiredFiles = append(m.Targets[i].RequiredFiles, rel)
				}
			}
		}
		if err = os.MkdirAll(filepath.Join(stage, name, "reports"), 0700); err != nil {
			return m, err
		}
	}
	readme := translate(e.Language, "Devcheck — автономная диагностика\n\nВыберите каталог своей ОС и запустите diagnostic.sh или diagnostic.bat.\nAndroid: android.sh или android.bat, если включены. Отчёты сохраняются внутри reports/.\nВо время диагностики загрузки зависимостей нет. Ограничения указаны в bundle.json.\nНе повышайте права при запуске с носителя, доступного посторонним на запись.\n")
	if err = os.WriteFile(filepath.Join(stage, "README.txt"), []byte(readme), 0644); err != nil {
		return m, err
	}
	m.Files, err = inventory(stage)
	if err != nil {
		return m, err
	}
	if len(m.Blockers) == 0 {
		m.Status = "files-complete"
	}
	if err = writeJSON(filepath.Join(stage, "bundle.json"), m); err != nil {
		return m, err
	}
	if m.Status == "files-complete" {
		if _, err = Verify(stage); err != nil {
			return m, err
		}
	}
	if _, err = os.Lstat(out); !os.IsNotExist(err) {
		return m, newError("Каталог назначения уже существует")
	}
	if err = os.Rename(stage, out); err != nil {
		return m, err
	}
	if m.Status != "files-complete" {
		return m, newError("Сохранён неполный комплект: %s", out)
	}
	e.log("Комплект создан: %s", out)
	return m, nil
}
func Verify(root string) (Manifest, error) {
	var m Manifest
	if err := readJSON(filepath.Join(root, "bundle.json"), &m); err != nil {
		return m, err
	}
	if m.Schema != 1 || m.Status != "files-complete" || len(m.Blockers) > 0 || len(m.Targets) == 0 || len(m.Files) == 0 {
		return m, newError("Комплект неполный или формат неизвестен")
	}
	for _, t := range m.Targets {
		if len(t.RequiredFiles) == 0 {
			return m, newError("Нет обязательных файлов")
		}
		for _, name := range t.RequiredFiles {
			if _, ok := m.Files[name]; !ok {
				return m, newError("Отсутствует в манифесте: %s", name)
			}
		}
	}
	for rel, sum := range m.Files {
		p, err := safePath(root, rel)
		if err != nil {
			return m, err
		}
		got, err := hashFile(p)
		if err != nil || got != sum {
			return m, newError("Файл отсутствует или изменён: %s", rel)
		}
	}
	return m, nil
}
