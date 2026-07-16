package api

import "embed"

// webFiles embeds the compiled frontend (HTML/CSS/JS) into the binary, so
// the app ships as a single executable with no external files to install.
//
//go:embed web
var webFiles embed.FS
