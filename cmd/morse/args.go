package main

import (
	"flag"
	"fmt"
	"strings"
)

func rejectExtraArgs(flags *flag.FlagSet) error {
	if flags.NArg() == 0 {
		return nil
	}
	return fmt.Errorf("unexpected positional arguments: %s", strings.Join(flags.Args(), " "))
}
