# groupie-tracker

Groupie Tracker is a small Go web application that displays music artist data from the Groupie Tracker API.
It shows artist information through HTML pages and also exposes simple JSON routes for the loaded data.

## Requirements

- Go 1.22 or newer

## Run Locally

Start the server:

```sh
go run .
```

Open the app in your browser:

```sh
http://localhost:8080
```

## Tests

Run all tests with:

```sh
go test ./...
```

## Optional Docker Usage

Docker is optional and only provides another way to run the project locally:

```sh
docker build -t groupie-tracker .
docker run -p 8080:8080 groupie-tracker
```
