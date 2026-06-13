package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"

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
	mux.HandleFunc("/artist/{id}", artistHandler)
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

// artistHandler returns a single artist by ID as JSON.
func artistHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	for _, artist := range cache.Artists {
		if artist.ID == id {
			writeJSON(w, artist)
			return
		}
	}

	http.NotFound(w, r)
}

// locationsHandler returns all locations from cache as JSON.
func locationsHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, cache.Locations)
}

// datesHandler returns all dates from cache as JSON.
func datesHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, cache.Dates)
}

// relationHandler returns all relations from cache as JSON.
func relationHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, cache.Relations)
}

// writeJSON encodes data as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
