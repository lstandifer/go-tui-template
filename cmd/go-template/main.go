// Command go-template is the entry point for the application.
//
// It stays deliberately thin: everything interesting lives in internal/, which
// keeps the logic importable by tests and impossible to import from outside
// this module.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"charm.land/fang/v2"

	"github.com/lesliestandifer/go-template/internal/buildinfo"
	"github.com/lesliestandifer/go-template/internal/cli"
)

func main() {
	// Cancel the context on interrupt so in-flight work — including the TUI —
	// can unwind rather than being killed mid-render.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := fang.Execute(
		ctx,
		cli.NewRootCmd(),
		fang.WithVersion(buildinfo.Version),
		fang.WithCommit(buildinfo.Commit),
	); err != nil {
		os.Exit(1)
	}
}
