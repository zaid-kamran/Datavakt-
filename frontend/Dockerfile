# Use the official Go image for building
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum first to leverage Docker's caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o /datavakt-app .

# Use a minimal alpine image for the final stage
FROM alpine:latest
WORKDIR /app

# Copy the built binary from the builder stage
COPY --from=builder /datavakt-app .

# Expose the port your app runs on
EXPOSE 8080

# Command to run the executable
CMD ["/datavakt-app"]