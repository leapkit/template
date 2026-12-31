module go.leapkit.dev/template

go 1.27

require (
	github.com/mattn/go-sqlite3 v1.14.55
	go.leapkit.dev/core v0.5.5-0.20261231032803-c53d29626b53
	maragu.dev/gomponents v1.4.0
)

require (
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/lib/pq v1.12.3 // indirect
	go.leapkit.dev/tools v0.2.5 // indirect
	golang.org/x/sys v0.51.0 // indirect
)

tool (
	go.leapkit.dev/tools/db
	go.leapkit.dev/tools/dev
)
