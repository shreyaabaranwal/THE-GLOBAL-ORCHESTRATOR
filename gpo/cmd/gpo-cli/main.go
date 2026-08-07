package main

import (
	"fmt"
	"os"

	"github.com/shreyaabaranwal/gpo/cli/commands"
)

func main() {
	if err := commands.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "gpo-cli error:", err)
		os.Exit(1)
	}
}