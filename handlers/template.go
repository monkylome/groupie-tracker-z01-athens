package handlers

import (
	"html/template"
	"net/http"
)

// renderTemplate loads and executes an HTML template with the given data.
func renderTemplate(w http.ResponseWriter, tmplFile string, data any) {
	tmpl, err := template.ParseFiles(tmplFile)
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}
