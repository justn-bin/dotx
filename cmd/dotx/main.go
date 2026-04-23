package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Println("dotx manages reusable profiles for AI coding agents.")
		return nil
	}
	return fmt.Errorf("command %q is not implemented yet", args[0])
}
