// Package internal integrates the app and loads general settings.
package internal

import (
	"cmp"
	"context"
	"embed"
	"net/http"
	"os"

	"go.leapkit.dev/core/db"
	"go.leapkit.dev/core/render"
	"go.leapkit.dev/core/server"
	"go.leapkit.dev/template/internal/home"
	"go.leapkit.dev/template/internal/system/assets"
)

var (
	//go:embed **/*.html **/*.html
	tmpls embed.FS

	// DBFn is the database connection builder function
	// that will be used by the application based on the driver and
	// connection string.
	DBFn = db.ConnectionFn(
		cmp.Or(os.Getenv("DATABASE_URL"), "database.db"),

		db.WithDriver("sqlite3"),
		db.Params(
			"_busy_timeout", "5000",
			"_journal_mode", "WAL",
			"_sync", "1",
			"_cache_size", "8192",
			"_txlock", "deferred",

			// journal_size_limit
			// mmap_size
		),
	)

	// Server configuration variables loaded from
	host          = cmp.Or(os.Getenv("HOST"), "0.0.0.0")
	port          = cmp.Or(os.Getenv("PORT"), "3000")
	sessionSecret = cmp.Or(os.Getenv("SESSION_SECRET"), "d720c059-9664-4980-8169-1158e167ae57")
	sessionName   = cmp.Or(os.Getenv("SESSION_NAME"), "leapkit_session")
)

// App represents the configured HTTP server.
type App interface {
	Addr() string
	Handler() http.Handler
	ListenAndServe(ctx context.Context) error
}

// New creates the application server using the Leapkit server package.
func New() App {
	// Creating a new server instance with the host and port
	// variables read from the environment or default values.
	r := server.New(
		server.WithHost(host),
		server.WithPort(port),
		server.WithSession(sessionSecret, sessionName),

		// Mounting the assets folder in the /assets URL path
		server.WithAssets(assets.Files, "/internal/system/assets"),
	)

	// Using the render middleware to load HTML templates
	// as well as setting a default layout for the application.
	r.Use(render.Middleware(
		render.TemplateFS(tmpls, "internal"),
		render.WithDefaultLayout("system/layout.html"),
	))

	// Defining the routes in the application.
	r.HandleFunc("GET /{$}", home.Index)

	return r
}
