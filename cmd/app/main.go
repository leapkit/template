package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"go.leapkit.dev/template/internal"

	_ "github.com/mattn/go-sqlite3"       // sqlite3 driver
	_ "go.leapkit.dev/core/tools/envload" // Load environment variables
)

// main executable for the application server, it calls the internal package to
// create the HTTP server and starts listening for incoming requests
// on the specified address until interrupted.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := internal.New()
	slog.Info("server started", "addr", app.Addr())

	if err := app.ListenAndServe(ctx); err != nil {
		slog.Error("server stopped", "error", err)
	}
}
