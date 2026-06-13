package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"

	"groupie-tracker/api"
	"groupie-tracker/models"
)

var cache models.Cache

// cacheAPI fetches all data from the API once and stores it in memory.
func cacheAPI() error {
	var err error
	cache.Artists, err = api.GetArtists()
	if err != nil {
		return err
	}
	cache.Locations, err = api.GetLocations()
	if err != nil {
		return err
	}
	cache.Dates, err = api.GetDates()
	if err != nil {
		return err
	}
	cache.Relations, err = api.GetRelations()
	return err
}

// RegisterRoutes connects project URLs to their handlers.
// main.go calls this once when the server is created.
func RegisterRoutes(mux *http.ServeMux) {
	if err := cacheAPI(); err != nil {
		fmt.Println("Error caching API", err)
		return
	}

	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/artists", artistsHandler)
	mux.HandleFunc("/locations", locationsHandler)
	mux.HandleFunc("/dates", datesHandler)
	mux.HandleFunc("/relation", relationHandler)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
}

// homeHandler serves the homepage template with artist data.
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, cache.Artists)
}

// artistsHandler returns all artists as JSON.
func artistsHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/artists" {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, cache.Artists)
}

// locationsHandler fetches all locations from the API and returns them as JSON.
func locationsHandler(w http.ResponseWriter, r *http.Request) {
	locations, err := api.GetLocations()
	if err != nil {
		http.Error(w, "failed to fetch locations", http.StatusInternalServerError)
		return
	}
	writeJSON(w, locations)
}

// datesHandler fetches all dates from the API and returns them as JSON.
func datesHandler(w http.ResponseWriter, r *http.Request) {
	dates, err := api.GetDates()
	if err != nil {
		http.Error(w, "failed to fetch dates", http.StatusInternalServerError)
		return
	}
	writeJSON(w, dates)
}

// relationHandler fetches all relations from the API and returns them as JSON.
func relationHandler(w http.ResponseWriter, r *http.Request) {
	relations, err := api.GetRelations()
	if err != nil {
		http.Error(w, "failed to fetch relations", http.StatusInternalServerError)
		return
	}
	writeJSON(w, relations)
}

// writeJSON encodes data as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
