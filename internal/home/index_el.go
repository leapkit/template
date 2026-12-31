package home

import (
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func indexPage() g.Node {
	return h.Div(
		h.Class("text-center max-w-md mx-auto"),
		h.P(h.Class("text-4xl"), g.Text("👋")),
		h.H1(h.Class("font-bold text-2xl pb-2"), g.Text("Welcome to 🎒🚀 LeapKit")),
		h.P(g.Text("This is LeapKit template project, its designed to accelerate your development process using Go. We're excited to see what you create!")),
	)
}
