package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"go.leapkit.dev/core/env"
	"go.leapkit.dev/template/internal"

	_ "github.com/mattn/go-sqlite3" // sqlite3 driver
)

// main executable for the application server, it calls the internal package to
// create the HTTP server and starts listening for incoming requests
// on the specified address until interrupted.
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := env.Load(); err != nil {
		slog.Error("loading .env file", "error", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := internal.New()
	slog.Info("server started", "addr", app.Addr())

	if err := app.ListenAndServe(ctx); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
