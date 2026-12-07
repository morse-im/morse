//go:build !windows

package main

import "errors"

func runWails(_, _, _ string, _ bool) error {
	return errors.New("the Wails shell is currently Windows-only; use 'morse serve' on this platform")
}
