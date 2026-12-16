package main

import (
	"log/slog"

	"go.leapkit.dev/core/db"
	"go.leapkit.dev/core/env"
	"go.leapkit.dev/template/internal"
	"go.leapkit.dev/template/internal/migrations"

	_ "github.com/mattn/go-sqlite3" // sqlite3 driver
)

// The migrate command is used to ship our application
// with the latest database schema migrator. which can be invoked
// by running `migrate`.
func main() {
	if err := env.Load(); err != nil {
		slog.Error("loading .env file", "error", err)
	}

	conn, err := internal.DBFn()
	if err != nil {
		slog.Error("connecting to the database", "error", err)
	}

	err = db.RunMigrations(migrations.All, conn)
	if err != nil {
		slog.Error("running migrations", "error", err)
	}
}
