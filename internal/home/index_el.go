package home

import (
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func indexPage() g.Node {
	return h.Div(
		h.Class("welcome"),
		h.P(h.Class("welcome-icon"), g.Text("👋")),
		h.H1(g.Text("Welcome to 🎒🚀 LeapKit")),
		h.P(g.Text("This is LeapKit template project, its designed to accelerate your development process using Go. We're excited to see what you create!")),
	)
}
