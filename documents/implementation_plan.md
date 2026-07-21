# Distributed Video Streaming Platform (HTTP/3 & GoFr Microservices) - Implementation Plan

## Goal Description
Evolve our existing custom Go HTTP server into a production-grade, event-driven, distributed video streaming platform using **GoFr** microservice framework (`gofr.dev`) and **HTTP/3 (QUIC)** transport. The project will feature 5 specialized microservices, multi-bitrate HLS adaptive streaming, FFmpeg automated background transcoding, Redis segment caching, PostgreSQL database persistence, event-driven analytics, and a modern HLS video player dashboard.

Development will be executed across dedicated feature branches with git commits at each step and progress tracking updated in `documents/progress.md`.

---

## Architecture & Microservice Layout

```mermaid
graph TD
    Client[Client / HLS Player] -->|HTTP/3 QUIC / TLS 1.3| Gateway[API Gateway - HTTP/3 Router]
    
    Gateway -->|Rate Limiting & Auth| MicroRouter{GoFr Gateway Router}
    
    MicroRouter -->|1. Multipart Video Upload| UploadSvc[Upload Service - GoFr]
    UploadSvc -->|2. Save Raw MP4| RawStorage[(Asset Store / Storage)]
    UploadSvc -->|3. Publish video.upload.queued| EventBus{Event Queue / PubSub}
    
    EventBus -->|4. Consume Ingestion Job| Worker[Transcoder Worker - GoFr]
    Worker -->|5. Subprocess Transcode| FFmpeg[FFmpeg Engine]
    FFmpeg -->|6. HLS Manifests & Chunks| StreamStorage[(HLS Media Assets)]
    Worker -->|7. Publish video.transcoded.success| EventBus
    
    MicroRouter -->|8. GET .m3u8 & .ts Chunks| StreamSvc[Streaming Service - GoFr]
    StreamSvc -->|Cached Playlists| Redis[(Redis Cache)]
    Redis -->|Cache Miss| StreamStorage
    
    MicroRouter -->|9. Telemetry & Progress| AnalyticsSvc[Analytics Service - GoFr]
    AnalyticsSvc -->|10. Store Watch Metrics| DB[(PostgreSQL / SQLite)]
    
    MicroRouter -->|11. Fetch Recommendations| AnalyticsSvc
```

---

## Microservices Breakdown

1. **`cmd/gateway` (API Gateway & HTTP/3 Engine)**:
   - Built with `quic-go/http3` and GoFr HTTP handler wrapping.
   - Handles HTTP/3 (UDP 8443) with `Alt-Svc` headers for seamless client negotiation, and HTTPS (TCP 8080) fallback.
   - Applies Token Bucket Rate Limiting middleware.
   - Serves the frontend web dashboard (`static/index.html`).

2. **`cmd/upload_service` (Ingestion Microservice)**:
   - GoFr microservice running on port 8081.
   - Endpoint: `POST /api/videos/upload` handling multipart streams directly to disk (`assets/raw/`).
   - Publishes upload job events via GoFr PubSub / event bus.

3. **`cmd/transcoder_worker` (Background Transcoding Worker)**:
   - GoFr worker process running on port 8082.
   - Listens to `video.upload.queued` event queue.
   - Runs `ffmpeg` to extract poster thumbnails (`assets/thumbnails/`) and build multi-bitrate HLS playlists (1080p, 720p, 480p) + `.ts` chunk files in `assets/hls/`.
   - Updates database status and publishes `video.transcoded.success`.

4. **`cmd/stream_service` (HLS Adaptive Streaming Service)**:
   - GoFr microservice running on port 8083.
   - Serves HLS master playlist (`/stream/:id/master.m3u8`), variant playlists (`/stream/:id/:res/index.m3u8`), and chunks (`/stream/:id/:res/:segment`).
   - Caches hot `.m3u8` manifests in Redis to achieve low streaming latency.
   - Supports HTTP Byte-Range requests for seeking.

5. **`cmd/analytics_service` (Analytics & Recommendation Service)**:
   - GoFr microservice running on port 8084 with DB datastore bindings.
   - Endpoint: `POST /api/analytics/watch-progress` for heartbeat watch progress telemetry.
   - Endpoint: `GET /api/recommendations` and `GET /api/videos` to list catalog items and top recommended streams.

---

## Feature Branching & Milestone Roadmap

Development will proceed through 5 feature branches, with progress documented step-by-step in `documents/progress.md`:

### Phase 1: `feature/http3-gateway`
- Setup GoFr framework dependencies in `go.mod`.
- Create `cmd/gateway` with HTTP/3 (QUIC) and HTTPS server, self-signed TLS/QUIC certificate generator, reverse proxying, and Token Bucket rate limiter.
- Build modern HLS player dashboard (`cmd/gateway/static/index.html`).

### Phase 2: `feature/upload-service`
- Implement `cmd/upload_service` using GoFr REST capabilities.
- Multipart stream file receiver writing to raw storage without RAM saturation.
- Internal event bus publish model (`video.upload.queued`).

### Phase 3: `feature/transcoder-worker`
- Implement `cmd/transcoder_worker` consuming upload events.
- FFmpeg automated pipeline generating poster thumbnail, 1080p/720p/480p HLS segments, and `master.m3u8`.
- Storage abstraction layer for media assets.

### Phase 4: `feature/hls-streaming`
- Implement `cmd/stream_service` using GoFr handlers.
- Serving `.m3u8` playlists and `.ts` chunk streams over HTTP/3 with Range headers.
- Redis cache integration for high-frequency manifest reads.

### Phase 5: `feature/analytics-recommendations`
- Implement `cmd/analytics_service` with GoFr Datastore bindings (PostgreSQL / SQLite).
- Watch heartbeat tracking, video catalog indexing, and recommendation engine.
- Complete `docker-compose.yml` local orchestration stack.
- Merge to `main` branch with finalized documentation.

---

## User Review Required

> [!IMPORTANT]
> **GoFr Framework & HTTP/3 Transport Integration**
> We will be introducing `gofr.dev/pkg/gofr` as the core microservices framework alongside `github.com/quic-go/quic-go` for native HTTP/3 QUIC protocol support.
> 
> **System Requirements**
> - `ffmpeg` installed on the host or inside Docker containers for video transcoding.

---

## Verification Plan

### Automated Tests
- Unit tests for GoFr microservices handlers, rate limiters, storage abstractions, and event models (`go test ./...`).
- HTTP/3 client check routines verifying `Alt-Svc: h3=":8443"` header and HTTP/3 QUIC connection capability.

### Manual & E2E Verification
- Video Upload E2E: Upload raw `.mp4` file through Web Dashboard.
- Automated Transcoding Verification: Verify generation of 1080p, 720p, 480p `.ts` chunks and `master.m3u8`.
- Adaptive HLS Playback Verification: Play video in HLS player, test quality switching, range seeking, and Redis cache stats.
- Watch Progress Telemetry Verification: Confirm watch heartbeat metrics stored in DB and recommendation list updated.
