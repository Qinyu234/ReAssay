package web

import "embed"

//go:embed index.html style.css *.js views
var FS embed.FS
