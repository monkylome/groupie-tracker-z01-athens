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
	mux.HandleFunc("/artist/{id}/members", artistMembersHandler)
	mux.HandleFunc("/artist/{id}/locations", artistLocationsHandler)
	mux.HandleFunc("/artist/{id}/dates", artistDatesHandler)
	mux.HandleFunc("/artist/{id}/relations", artistRelationsHandler)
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

// artistHandler serves the artist page template for a single artist.
func artistHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	for _, artist := range cache.Artists {
		if artist.ID == id {
			tmpl, err := template.ParseFiles("templates/artist.html")
			if err != nil {
				http.Error(w, "Template error", http.StatusInternalServerError)
				return
			}
			tmpl.Execute(w, artist)
			return
		}
	}

	http.NotFound(w, r)
}

// artistMembersHandler returns the members of a single artist as JSON.
func artistMembersHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	for _, artist := range cache.Artists {
		if artist.ID == id {
			writeJSON(w, artist.Members)
			return
		}
	}
	http.NotFound(w, r)
}

// artistLocationsHandler returns the locations of a single artist as JSON.
func artistLocationsHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	for _, loc := range cache.Locations.Index {
		if loc.ID == id {
			writeJSON(w, loc.Locations)
			return
		}
	}
	http.NotFound(w, r)
}

// artistDatesHandler returns the concert dates of a single artist as JSON.
func artistDatesHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	for _, d := range cache.Dates.Index {
		if d.ID == id {
			writeJSON(w, d.Dates)
			return
		}
	}
	http.NotFound(w, r)
}

// artistRelationsHandler returns the date-location relations of a single artist as JSON.
func artistRelationsHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	for _, rel := range cache.Relations.Index {
		if rel.ID == id {
			writeJSON(w, rel.DatesLocations)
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
