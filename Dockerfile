# Build stage
FROM golang:1.26.4-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum* ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o gh-stats-notifier .

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/gh-stats-notifier .

# Create data directory for state file
RUN mkdir -p /data

# Set volume for persistent state
VOLUME /data

# Run the application
CMD ["./gh-stats-notifier"]
