package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"groupie-tracker/api"
	"groupie-tracker/models"
)

var artistsCache []models.Artist

// Cache APIs in var
func cacheAPI() error {
	var err error

	artistsCache, err = api.GetArtists()
	if err != nil {
		return err
	}
	return nil
}

// RegisterRoutes connects project URLs to their handlers.
// main.go calls this once when the server is created.
func RegisterRoutes(mux *http.ServeMux) {
	// cacheAPI()
	if err := cacheAPI(); err != nil {
		fmt.Println("Erron caching API", err)
		return
	}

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
	// artists, err := api.GetArtists()

	// if err != nil {
	// 	http.Error(w, "Failed to fetch artists", http.StatusInternalServerError)
	// 	return
	// }
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, artistsCache)
}

// artistsHandler fetches all artists from the API and returns them as JSON.
// Templates will be added in Milestone 3.
func artistsHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/artists" {
		http.NotFound(w, r)
		return
	}
	// artists, err := api.GetArtists()
	// if err != nil {
	// 	http.Error(w, "Failed to fetch artists", http.StatusInternalServerError)
	// 	return
	// }

	// tmpl.Execute(w, artists)
	path := r.URL.Path
	id := strings.TrimPrefix(path, "/artist/")
	id = strconv.Atoi(id)

	writeJSON(w, artistsCache)
}

// func membersHandler(w http.ResponseWriter, r *http.Request) {
// 	if r.URL.Path != "/artists" {
// 		http.NotFound(w, r)
// 		return
// 	}
// 	parts := strings.Split(r.URL.Path, "/")

// }

// locationsHandler fetches all locations from the API and returns them as JSON.
// Templates will be added in Milestone 3.
func locationsHandler(w http.ResponseWriter, r *http.Request) {
	locations, err := api.GetLocations()
	if err != nil {
		http.Error(w, "failed to fetch locations", http.StatusInternalServerError)
		return
	}
	writeJSON(w, locations)
}

// datesHandler fetches all dates from the API and returns them as JSON.
// Templates will be added in Milestone 3.
func datesHandler(w http.ResponseWriter, r *http.Request) {
	dates, err := api.GetDates()
	if err != nil {
		http.Error(w, "failed to fetch dates", http.StatusInternalServerError)
		return
	}
	writeJSON(w, dates)
}

// relationHandler fetches all relations from the API and returns them as JSON.
// Templates will be added in Milestone 3.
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
