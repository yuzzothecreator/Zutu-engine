// Package main is the Zutu Engine CLI entrypoint.
package main

import (
	"fmt"
	"os"

	"github.com/yuzzothecreator/zutu-engine/cmd/zutu/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
