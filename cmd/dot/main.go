package main

import (
	"errors"
	"os"

	"github.com/enes-ea/dot/internal/cli"
	"github.com/enes-ea/dot/internal/ui"
)

func main() {
	if err := cli.Execute(); err != nil {
		if !errors.Is(err, cli.ErrInterrupted) && !errors.Is(err, cli.ErrDrift) {
			ui.New(os.Stderr).Errorf("dot: %v", err)
		}
		os.Exit(1)
	}
}
