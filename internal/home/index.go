package home

import (
	"net/http"

	"go.leapkit.dev/core/render"
	"go.leapkit.dev/core/server"
	"go.leapkit.dev/template/internal/system"
)

// Index renders the home page of the application.
func Index(w http.ResponseWriter, r *http.Request) {
	if err := render.OK(w, system.Layout(r, indexPage())); err != nil {
		server.Errorf(w, http.StatusInternalServerError, "rendering page: %v", err)
	}
}
