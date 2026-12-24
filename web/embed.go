package web

import "embed"

//go:embed index.html app.js app.css logo.svg
var Assets embed.FS
