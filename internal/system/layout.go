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
		HTMLAttrs: []g.Node{
			h.Class("h-full"),
		},
		Head: []g.Node{
			h.Link(h.Rel("stylesheet"), h.Href(assets.Path(r.Context(), "application.css"))),
			h.Script(h.Src("https://unpkg.com/htmx.org@2.0.0")),
			h.Link(h.Rel("preconnect"), h.Href("https://fonts.googleapis.com")),
			h.Link(h.Rel("preconnect"), h.Href("https://fonts.gstatic.com"), h.CrossOrigin("")),
			h.Link(h.Rel("stylesheet"), h.Href("https://fonts.googleapis.com/css2?family=Dancing+Script:wght@500&display=swap")),
		},
		Body: []g.Node{
			h.Class("h-full flex flex-row min-h-full relative"),
			h.Section(
				h.Class("flex flex-col gap-4 min-h-full w-full"),
				h.Main(
					h.Class("overflow-scroll min-h-full p-8 py-10 flex flex-col gap-5 bg-gray-100"),
					g.Group(children),
				),
			),
		},
	})
}
