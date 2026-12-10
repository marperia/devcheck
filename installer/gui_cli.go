//go:build cli

package main

import "fmt"

func gui(e *Engine) error { return fmt.Errorf("CLI-only build: use --help") }
