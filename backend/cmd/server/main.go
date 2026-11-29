// SPDX-License-Identifier: GPL-3.0-or-later

// Command server runs the Mastermind web application. All logic lives in
// internal/app so it can be tested; this file only adapts the process.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/projector22/symmetrical-spoon/backend/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	environ := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			environ[k] = v
		}
	}

	if err := app.Main(ctx, os.Args[1:], environ, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		stop()
		os.Exit(1) //nolint:gocritic // stop() is called explicitly above
	}
}
