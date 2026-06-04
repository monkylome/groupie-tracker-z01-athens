package handlers

import (
	"html/template"
	"net/http"
)

// RegisterRoutes connects project URLs to their handlers.
// main.go calls this once when the server is created.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/artists", artistsHandler)
	mux.HandleFunc("/locations", locationsHandler)
	mux.HandleFunc("/dates", datesHandler)
	mux.HandleFunc("/relation", relationHandler)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
}

// homeHandler serves the homepage template.
// It confirms that the web server and template path are working.
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, nil)
}

// artistsHandler returns a simple placeholder page.
// API data will be added in a later milestone.
func artistsHandler(w http.ResponseWriter, r *http.Request) {
	writeHTML(w, "Artists page")
}

// locationsHandler returns a simple placeholder page.
// API data will be added in a later milestone.
func locationsHandler(w http.ResponseWriter, r *http.Request) {
	writeHTML(w, "Locations page")
}

// datesHandler returns a simple placeholder page.
// API data will be added in a later milestone.
func datesHandler(w http.ResponseWriter, r *http.Request) {
	writeHTML(w, "Dates page")
}

// relationHandler returns a simple placeholder page.
// API data will be added in a later milestone.
func relationHandler(w http.ResponseWriter, r *http.Request) {
	writeHTML(w, "Relation page")
}

// writeHTML sends a small HTML response with status 200.
// It keeps placeholder handlers short and consistent.
func writeHTML(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(message))
}
