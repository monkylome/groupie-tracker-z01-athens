package handlers

import (
	"net/http/httptest"
	"strings"
	"testing"

	"groupie-tracker/models"
)

// TestHomeTemplateRendersArtists checks that the homepage renders with artist data.
func TestHomeTemplateRendersArtists(t *testing.T) {
	cache.Artists = []models.Artist{
		{ID: 1, Name: "Queen", Image: "queen.jpg", CreationDate: 1970},
	}

	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()

	homeHandler(rec, req)

	if rec.Code != 200 {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Queen") {
		t.Fatal("expected 'Queen' in response body")
	}
}

// TestArtistTemplateRendersArtist checks that the artist page renders with artist data.
func TestArtistTemplateRendersArtist(t *testing.T) {
	cache.Artists = []models.Artist{
		{ID: 1, Name: "Queen", Image: "queen.jpg", CreationDate: 1970, FirstAlbum: "14-12-1973"},
	}

	req := httptest.NewRequest("GET", "/artist/1", nil)
	req.SetPathValue("id", "1")
	rec := httptest.NewRecorder()

	artistHandler(rec, req)

	if rec.Code != 200 {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Queen") {
		t.Fatal("expected 'Queen' in response body")
	}
}
