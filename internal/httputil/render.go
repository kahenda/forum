package httputil

import (
	"html/template"
	"net/http"
	"path/filepath"
)

// RenderTemplate parses base.html plus the named page template and executes it.
func RenderTemplate(w http.ResponseWriter, page string, data interface{}) {
	base := filepath.Join("web", "templates", "base.html")
	target := filepath.Join("web", "templates", page)

	tmpl, err := template.ParseFiles(base, target)
	if err != nil {
		InternalError(w, "failed to load template: "+err.Error())
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		InternalError(w, "failed to render template: "+err.Error())
	}
}
