package main

import (
	"context"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// Assets are prepared by build-installer.sh from the canonical repository
// configuration, launchers and freshly compiled diagnostic binaries.
//
//go:embed all:assets
var embedded embed.FS

func engine() (*Engine, error) {
	assets, err := fs.Sub(embedded, "assets")
	if err != nil {
		return nil, err
	}
	return NewEngine(assets)
}
func cli(e *Engine, args []string) error {
	f := flag.NewFlagSet("devcheck-installer", flag.ContinueOnError)
	profile := f.String("profile", "", "Comma-separated profiles")
	systems := f.String("os", "", "Comma-separated operating systems")
	arch := f.String("arch", "", "Comma-separated architectures")
	modules := f.String("modules", "", "Comma-separated modules")
	out := f.String("out", "", "New output directory")
	cache := f.String("cache", DefaultCache(), "Persistent dependency cache")
	plan := f.Bool("plan", false, "Show build plan")
	list := f.Bool("list", false, "List profiles")
	verify := f.String("verify", "", "Verify existing bundle directory")
	offline := f.Bool("offline", false, "Use only cached dependencies")
	partial := f.Bool("allow-incomplete", false, "Save explicitly incomplete bundle")
	language := f.String("lang", "ru", "Message language: ru or en")
	sha := f.String("adb-sha256", "", "Expected SHA-256 for ADB without a pinned hash")
	if err := f.Parse(args); err != nil {
		return err
	}
	if *language != "ru" && *language != "en" {
		return fmt.Errorf("Unknown language: %s (use ru or en)", *language)
	}
	e.Language = languageFrom(*language)
	if *list {
		for _, n := range sortedKeys(e.Catalog.Profiles) {
			fmt.Println(n)
		}
		return nil
	}
	if *verify != "" {
		m, err := Verify(*verify)
		if err != nil {
			return err
		}
		fmt.Print(textf(e.Language, "Проверено %d файлов; ограничений: %d\n", len(m.Files), len(m.Limitations)))
		return nil
	}
	o := Options{Profiles: parseList(*profile), Systems: parseList(*systems), Architectures: parseList(*arch), Modules: parseList(*modules), Out: *out, Cache: *cache, Offline: *offline, AllowIncomplete: *partial, Hashes: map[string]string{"adb": strings.TrimSpace(*sha)}}
	if *plan {
		p, err := e.Plan(o)
		if err != nil {
			return err
		}
		b, err := json.MarshalIndent(p, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(b))
		return nil
	}
	e.Log = func(s string) { fmt.Println(s) }
	_, err := e.Build(context.Background(), o)
	return err
}
func main() {
	e, err := engine()
	if err == nil {
		if len(os.Args) > 1 {
			err = cli(e, os.Args[1:])
		} else {
			err = gui(e)
		}
	}
	if err != nil {
		if e != nil {
			fmt.Fprintln(os.Stderr, errorText(e.Language, err))
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
}
