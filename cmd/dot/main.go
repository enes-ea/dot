package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/enes-ea/dot/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		if !errors.Is(err, cli.ErrInterrupted) {
			fmt.Fprintf(os.Stderr, "dot: %v\n", err)
		}
		os.Exit(1)
	}
}
