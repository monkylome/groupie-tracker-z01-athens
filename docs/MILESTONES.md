# Project Milestones — Groupie Tracker

Each milestone builds on the previous one. The next person picks up where the last left off.

---

## Milestone 1 — ebimai

**Goal:** Set up the project foundation.

- Initialize the Go project structure following the agreed folder layout (main.go, handlers/, models/, api/, templates/, static/css/, static/js/, static/images/)
- Set up the HTTP server
- Define all URL routes and handlers (artists, locations, dates, relation)
- Serve a basic homepage (even empty)
- Unit tests: test that the server starts and routes respond correctly

---

## Milestone 2 — gxylinas

**Goal:** Connect to the API and bring in all the data.

- Define Go structs for all 4 API responses (artists, locations, dates, relation)
- Fetch data from all 4 API endpoints
- Parse the JSON responses into the Go structs
- Pass the data to the handlers from Milestone 1
- Unit tests: test that the API fetching and JSON parsing work correctly

---

## Milestone 3 — ktallaris

**Goal:** Display the data on the website.

- Create HTML templates for the artist list page
- Create HTML template for the individual artist page (name, image, members, first album, creation date)
- Display concert locations and dates per artist
- Basic CSS styling for a user-friendly look
- Add routes for individual artist data: `/artist/{id}/members`, `/artist/{id}/locations`, `/artist/{id}/dates`, `/artist/{id}/relations`
- Refactor template logic into `handlers/template.go`
- Unit tests: test that the templates render correctly with the data

---

## Milestone 4 — gtzimoka

**Goal:** Add interactivity and finalize the project.

- Implement at least one client-server event/action using JavaScript (e.g. clicking on an artist triggers a fetch request to the server, page updates without full reload) 
- Handle HTTP errors: 404 page, 500 page 
- Make sure the server never crashes
- Final review: all pages work, all data displays correctly
- Unit tests: test the event handling and error pages

**Bonus:**
- Fetch all 4 API endpoints concurrently using goroutines and channels
- Site deployed on Render with public DNS
