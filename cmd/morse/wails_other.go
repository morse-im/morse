//go:build !windows

package main

import "fmt"

func runWails(_, _, _ string) error {
	return fmt.Errorf("the Wails shell is currently Windows-only; use 'morse serve' on this platform")
}
