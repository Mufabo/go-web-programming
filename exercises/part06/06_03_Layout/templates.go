package main

import (
	"bytes"
	"embed"
	"html/template"
	"log"
	"net/http"
)

// The templates folder is embedded into the program when it is compiled,
// so the program finds its pages no matter which directory it runs in.
//
//go:embed templates
var templateFiles embed.FS

// templates holds every page in the templates folder, parsed once at startup.
var templates = template.Must(template.ParseFS(templateFiles, "templates/*.html"))

// render executes the template called name (for example "index.html") with
// data and writes the result as an HTML response. If executing the template
// fails, the user gets a 500 error instead of half a page.
func render(w http.ResponseWriter, name string, data any) {
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, name, data); err != nil {
		log.Printf("rendering %s: %v", name, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}
