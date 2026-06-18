# Use the Go image
# Keeps the Docker setup simple and reproducible
FROM golang:1.22

WORKDIR /app

# Copy project files
# Gives the container the files needed to build and run the app
COPY . .

# Build the Go binary
# Runs the compiled app inside the container
RUN go build -o groupie-tracker .

# Expose the server port
# Matches the port used by the local Go application
EXPOSE 8080

# Run the application
# Starts one container with the existing web server
CMD ["./groupie-tracker"]
