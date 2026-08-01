package main

import (
	"os"

	"github.com/justinwilliams-io/stencil/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
