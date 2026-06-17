# Product Requirements Document — Groupie Tracker

## Overview

Groupie Tracker is a web application that fetches data from an external API about music artists and displays it in a user-friendly website. The backend is written in Go using only standard packages.

---

## API Data Sources

- `https://groupietrackers.herokuapp.com/api/artists` — Artist info (name, image, members, dates)
- `https://groupietrackers.herokuapp.com/api/locations` — Concert locations
- `https://groupietrackers.herokuapp.com/api/dates` — Concert dates
- `https://groupietrackers.herokuapp.com/api/relation` — Links artists to their dates and locations

### Artist Data Structure
```json
{
  "id": 1,
  "name": "Queen",
  "image": "https://...",
  "members": ["Freddie Mercury", "Brian May", ...],
  "creationDate": 1970,
  "firstAlbum": "14-12-1973",
  "locations": "https://.../api/locations/1",
  "concertDates": "https://.../api/dates/1",
  "relations": "https://.../api/relation/1"
}
```

### Relation Data Structure
```json
{
  "id": 1,
  "datesLocations": {
    "london-uk": ["10-02-2020"],
    "los_angeles-usa": ["22-08-2019"]
  }
}
```

---

## Functional Requirements

### Must Have

- Fetch and display data from all 4 API endpoints (artists, locations, dates, relation)
- Display artist information: name, image, members, creation date, first album
- Display concert locations per artist
- Display concert dates per artist
- Display the relation between dates and locations per artist
- Implement at least one client-server event/action (e.g. clicking on an artist card triggers a request to the server for more details)
- Handle all HTTP errors gracefully (404, 500, etc.)
- Server must never crash
- All pages must work correctly
- Use only standard Go packages

---

## Technical Requirements

- Backend: Go (standard packages only)
- Frontend: HTML + CSS + JavaScript
- Communication: HTTP (GET requests to the API)
- Error Handling: HTTP 404 and 500 pages
- Stability: No crashes under any circumstance
- Testing: Unit test files recommended
- Routing: Server must have all necessary handlers and URL patterns for HTTP requests

---

## Client-Server Event

The application must implement at least one event where:
1. The user triggers an action (click, keypress, form submit, etc.)
2. The browser sends a request to the Go server
3. The server responds with data
4. The page updates accordingly

Example: clicking on an artist card → server fetches that artist's relations → page shows concert dates and locations.

---

## Bonus Features (Nice to Have)

- Asynchronous event system using Go routines and channels — all 4 API endpoints fetched concurrently in `cacheAPI()`
- Site deployed and accessible via a DNS — deployed on Render: https://groupie-tracker-z01-athens.onrender.com
- Fast performance (no unnecessary API requests, use of recursion where appropriate) — cache pattern, API fetched once at startup
- Unit tests
- Clean, readable code following Go best practices

---

## Definition of Done

The project passes the audit when:
- All 4 API data sources are used and displayed correctly
- At least one client-server event works as expected
- The server uses the correct HTTP methods
- No page returns a 404
- The server handles 500 errors
- The site never crashes
- Client-server communication is well established

---

## Project Structure

```
groupie-tracker/
├── main.go
├── go.mod
├── handlers/
│   ├── handlers.go
│   ├── template.go
│   ├── handlers_test.go
│   └── template_test.go
├── models/
│   ├── models.go
│   └── models_test.go
├── api/
│   ├── client.go
│   └── client_test.go
├── templates/
│   ├── index.html
│   ├── artist.html
│   ├── 404.html
│   └── 500.html
└── static/
    ├── css/
    │   └── style.css
    ├── js/
    │   └── main.js
    └── images/
```

- `handlers/` — server logic for each route
- `models/` — Go structs for API data
- `api/` — fetching and parsing data from the external API
- `templates/` — HTML pages
- `static/` — CSS, JavaScript, and images
