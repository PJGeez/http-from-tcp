# --- Stage 1: Build Stage ---
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git ca-certificates

# Cache Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source files
COPY . .

# Build static compiled binaries for microservices
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/bin/gateway ./cmd/gateway/main.go && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/bin/upload_service ./cmd/upload_service/main.go && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/bin/transcoder_worker ./cmd/transcoder_worker/main.go && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/bin/stream_service ./cmd/stream_service/main.go && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/bin/analytics_service ./cmd/analytics_service/main.go

# --- Stage 2: Production Stage ---
FROM alpine:latest AS runner

# Install runtime dependencies (FFmpeg for video transcoding, CA certs for TLS)
RUN apk add --no-cache ca-certificates ffmpeg tzdata

WORKDIR /app

# Copy compiled binaries from builder stage
COPY --from=builder /app/bin/ /app/bin/
COPY cmd/gateway/static/ /app/cmd/gateway/static/

EXPOSE 8080 8443/udp 8081 8082 8083 8084

CMD ["/app/bin/gateway"]
