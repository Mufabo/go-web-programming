package main

import (
	"embed"
	"mime"
)

// The static folder holds files that are sent to the browser as they are,
// such as stylesheets and scripts. routes serves them under /static/.
//
//go:embed static
var staticFiles embed.FS

// The file server chooses the Content-Type of a file by its extension, and
// Go reads part of its table of extensions from the operating system. This
// line makes sure that scripts are sent as JavaScript on every machine.
func init() {
	mime.AddExtensionType(".js", "text/javascript; charset=utf-8")
}
