//go:build !windows

package main

import "errors"

func runWails(_, _, _ string, _ bool, _, _ string) error {
	return errors.New("the Wails shell is currently Windows-only; use 'morse serve' on this platform")
}
