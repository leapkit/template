package home

import (
	"net/http"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"

	"go.leapkit.dev/core/render"
	"go.leapkit.dev/core/server"
	"go.leapkit.dev/template/internal/system"
)

// Index renders the home page of the application.
func Index(w http.ResponseWriter, r *http.Request) {
	page := system.Layout(r,
		h.Div(
			h.Class("text-center max-w-md mx-auto"),
			h.P(h.Class("text-4xl"), g.Text("👋")),
			h.H1(h.Class("font-bold text-2xl pb-2"), g.Text("Welcome to 🎒🚀 LeapKit")),
			h.P(g.Text("This is LeapKit template project, its designed to accelerate your development process using Go. We're excited to see what you create!")),
		),
	)

	if err := render.OK(w, page); err != nil {
		server.Errorf(w, http.StatusInternalServerError, "rendering page: %v", err)
	}
}
