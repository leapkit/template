package system

import (
	"net/http"

	g "maragu.dev/gomponents"
	c "maragu.dev/gomponents/components"
	h "maragu.dev/gomponents/html"

	"go.leapkit.dev/core/assets"
)

// Layout wraps page content in the application HTML document shell.
func Layout(r *http.Request, children ...g.Node) g.Node {
	return c.HTML5(c.HTML5Props{
		Title:    "LeapKit",
		Language: "en",
		Head: []g.Node{
			h.Link(h.Rel("stylesheet"), h.Href(assets.Path(r.Context(), "application.css"))),
			h.Script(h.Src("https://unpkg.com/htmx.org@2.0.0")),
		},
		Body: []g.Node{
			h.Main(g.Group(children)),
		},
	})
}
