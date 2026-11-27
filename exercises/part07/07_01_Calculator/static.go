package main

import (
	"embed"
)

// The static folder holds files that are sent to the browser as they are,
// such as stylesheets. routes serves them under /static/.
//
//go:embed static
var staticFiles embed.FS
