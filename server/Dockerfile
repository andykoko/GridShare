FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the server
RUN CGO_ENABLED=0 GOOS=linux go build -o /gridshare-server .

# Final stage
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy binary from builder
COPY --from=builder /gridshare-server /app/gridshare-server

# Copy config
COPY config/config.yaml /app/config/config.yaml

# Copy migrations
COPY migrations/ /app/migrations/

# Expose port
EXPOSE 8080

# Set environment variables
ENV GRIDSHARE_SERVER_PORT=8080
ENV GRIDSHARE_SERVER_HOST=0.0.0.0

# Run the server
CMD ["/app/gridshare-server"]
