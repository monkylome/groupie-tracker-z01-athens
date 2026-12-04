# Use the Go image
# Keeps the Docker setup simple and reproducible
FROM golang:1.22

WORKDIR /app

# Copy project files
# Includes templates and static assets needed at runtime
COPY go.mod .
RUN go mod download


COPY api ./api
COPY handlers ./handlers
COPY models ./models
COPY templates ./templates
COPY static ./static

COPY main.go .

# Build the Go binary
# Compiles the application before container startup
RUN go build -o groupie-tracker .

# Expose the server port
# Matches the port used by the local Go application
EXPOSE 8080

# Run the application
# Starts one container with the existing web server
CMD ["./groupie-tracker"]
