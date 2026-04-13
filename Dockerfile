# Build stage
FROM golang:1.25.1-alpine AS builder

WORKDIR /app

# Install dependencies for downloading and building
RUN apk add --no-cache curl tar

# Download and install golang-migrate
RUN curl -L https://github.com/golang-migrate/migrate/releases/download/v4.18.2/migrate.linux-amd64.tar.gz | tar xvz && \
    mv migrate /usr/local/bin/migrate

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o taskflow cmd/server/main.go

# Runtime stage
FROM alpine:latest

WORKDIR /app

# Install netcat for wait-for-db script
RUN apk add --no-cache ca-certificates

# Copy binary and migrate tool from builder
COPY --from=builder /app/taskflow .
COPY --from=builder /usr/local/bin/migrate /usr/local/bin/migrate

# Copy migrations and entrypoint script
COPY migrations ./migrations
COPY scripts/entrypoint.sh ./scripts/entrypoint.sh

# Make entrypoint script executable
RUN chmod +x ./scripts/entrypoint.sh

# Expose port
EXPOSE 8080

# Run the entrypoint script
ENTRYPOINT ["./scripts/entrypoint.sh"]
