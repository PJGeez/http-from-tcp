# --- Stage 1: Build Stage ---
FROM golang:alpine AS builder

WORKDIR /app

ENV GOPROXY=https://proxy.golang.org,direct

RUN apk add --no-cache git ca-certificates

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/bin/gateway ./cmd/gateway/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/bin/upload_service ./cmd/upload_service/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/bin/transcoder_worker ./cmd/transcoder_worker/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/bin/stream_service ./cmd/stream_service/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/bin/analytics_service ./cmd/analytics_service/main.go

# --- Stage 2: Production Stage ---
FROM alpine:latest AS runner

RUN apk add --no-cache ca-certificates ffmpeg tzdata

WORKDIR /app

COPY --from=builder /app/bin/ /app/bin/
COPY cmd/gateway/static/ /app/cmd/gateway/static/

EXPOSE 8080 8443/udp 8081 8082 8083 8084

CMD ["/app/bin/gateway"]
