# Build the Go binary
# Keeps the final container smaller than a full Go image
FROM golang:1.22 AS builder

WORKDIR /app

# Copy project files
# Allows Docker to build the same app used by go run .
COPY . .

RUN go build -o groupie-tracker .

# Run the compiled app
# Keeps only the executable and files needed at runtime
FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /app/groupie-tracker .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

EXPOSE 8080

CMD ["./groupie-tracker"]
