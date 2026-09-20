# StreamPulse Architecture: HLD and LLD

## 1. Scope and purpose

StreamPulse is a video-on-demand platform. It accepts an MP4 upload, processes it asynchronously into adaptive HLS renditions, serves playlists and transport-stream segments, and captures watch telemetry.

The design deliberately separates synchronous user-facing work from slow CPU-bound transcoding work.

## 2. High-Level Design

```text
                         ┌────────────────────────────┐
                         │ Browser / React + HLS.js    │
                         └──────────────┬─────────────┘
                                        │ HTTP / HTTP/3
                         ┌──────────────▼─────────────┐
                         │ API Gateway                │
                         │ HTTP :8080, QUIC :8443     │
                         │ rate limiting, proxying    │
                         └──┬──────────┬───────────┬──┘
                            │          │           │
                 upload API │     stream API   analytics API
               ┌────────────▼─┐ ┌──────▼─────┐ ┌────▼──────────────┐
               │ Upload :8081 │ │ Stream:8083│ │ Analytics :8084   │
               └──────┬───────┘ └──────┬─────┘ └────┬──────────────┘
                      │                │            │
                      │ event          │ files      │ durable data
              ┌───────▼────────┐       │       ┌────▼───────────┐
              │ NATS JetStream │       └──────►│ PostgreSQL      │
              │ VIDEO_EVENTS   │               │ videos/jobs/    │
              └───────┬────────┘               │ watch progress  │
                      │ durable job             └────────────────┘
              ┌───────▼──────────┐
              │ Worker :8082     │
              │ FFmpeg           │
              └───────┬──────────┘
                      │
              ┌───────▼──────────────────┐
              │ Shared media volume       │
              │ raw / thumbnails / hls    │
              └───────────────────────────┘
```

### Components and responsibility

| Component | Responsibility |
|---|---|
| React frontend | Browse catalog, upload video, show job state, play HLS, send watch heartbeats. |
| Gateway | Entry point; reverse proxy, rate limit, static frontend/assets, health, metrics, HTTP/3 endpoint. |
| Upload service | Validates multipart request size, streams to disk, records a job, publishes durable queue event. |
| NATS JetStream | Persists upload events and consumer acknowledgement state. |
| Transcoder worker | Consumes a job, creates thumbnail and HLS variants with FFmpeg, publishes completion, updates job status. |
| Stream service | Serves master playlists, variant playlists, and segments; caches manifests in local memory. |
| Analytics service | Persists watch progress, video catalog and transcoding job state in PostgreSQL. |
| PostgreSQL | Durable source of truth for metadata, watch history and job lifecycle. |
| Prometheus | Pulls metrics from each service. |

## 3. Why this is distributed

It is distributed because independently running processes communicate over network and durable infrastructure boundaries. The upload service does not call FFmpeg directly or share its in-process memory with the worker. It writes state to PostgreSQL and publishes a message to JetStream; the worker can be restarted or scaled independently and consumes the event later.

It is not fully cloud-scale yet because HLS files remain on a shared local volume and cache is process-local. A production next step is MinIO/S3 plus Redis/CDN.

## 4. Main runtime flow

### Upload and processing

1. Browser calls gateway `POST /api/videos/upload` with multipart field `file`.
2. Gateway proxies unchanged to upload service.
3. Upload service accepts up to 500 MB, writes raw MP4 to `assets/raw/`, creates a PostgreSQL `video_jobs` row with `queued` status, and publishes `video.upload.queued` to JetStream.
4. Upload service returns `201 Created` with `video_id` and `queued` status.
5. Worker durable consumer receives the event, marks the job `processing`, extracts thumbnail, generates 1080p/720p/480p HLS playlists and segments.
6. Worker publishes `video.transcoded.success`, marks the job `ready`, and acknowledges the JetStream delivery.
7. Browser polls job status. On `ready`, it requests the HLS master playlist and opens HLS.js player.

### Playback and telemetry

1. Player requests `GET /stream/{id}/master.m3u8`.
2. Stream service returns a cached manifest when available, otherwise reads it from storage and caches it for five minutes.
3. HLS.js reads a variant playlist, selects bitrate according to network conditions, and fetches `.ts` segments.
4. `http.ServeFile` supports HTTP byte ranges for media segment seeking.
5. The player sends an analytics heartbeat every five seconds while playing.
6. Analytics upserts progress keyed by `(user_id, video_id)` in PostgreSQL.

## 5. Endpoint catalogue

All client endpoints are normally accessed through the gateway at `http://localhost:8000` in the local stack.

| Method | Gateway route | Internal destination | Purpose |
|---|---|---|---|
| `POST` | `/api/videos/upload` | Upload `:8081` | Upload MP4 and queue a transcode job. |
| `GET` | `/api/videos/{id}/status` | Analytics `:8084` | Fetch queued/processing/ready/failed job state. |
| `GET` | `/api/videos` | Analytics `:8084` | Compatibility route for catalog/recommendations. |
| `GET` | `/api/recommendations` | Analytics `:8084` | Return stored video metadata ordered by score/views. |
| `POST` | `/api/analytics/watch-progress` | Analytics `:8084` | Persist playback progress. |
| `GET` | `/stream/{id}/master.m3u8` | Stream `:8083` | Master adaptive HLS manifest. |
| `GET` | `/stream/{id}/{res}/index.m3u8` | Stream `:8083` | Variant manifest, e.g. `720p`. |
| `GET` | `/stream/{id}/{res}/{segment}.ts` | Stream `:8083` | HLS segment, including byte-range support. |
| `GET` | `/api/gateway/health` | Gateway | Gateway liveness and request protocol information. |
| `GET` | `/metrics` | Gateway | Gateway Prometheus exposition. |
| `GET` | `/swagger/` | Gateway | Swagger UI. |

### Key request and response contracts

#### Upload

```http
POST /api/videos/upload
Content-Type: multipart/form-data

file=<mp4 binary>
```

```json
{
  "video_id": "vid_4c6f38e1c6f27a56",
  "filename": "demo.mp4",
  "raw_path": "assets/raw/vid_4c6f38e1c6f27a56.mp4",
  "size_bytes": 20183615,
  "status": "queued"
}
```

#### Job status

```json
{
  "video_id": "vid_4c6f38e1c6f27a56",
  "filename": "demo.mp4",
  "status": "processing",
  "created_at": "2026-09-21T10:00:00Z",
  "started_at": "2026-09-21T10:00:01Z"
}
```

Terminal states are `ready` and `failed`; a failed job includes `error_message`.

#### Watch heartbeat

```json
{
  "video_id": "vid_4c6f38e1c6f27a56",
  "user_id": "user_react_player",
  "watch_time_seconds": 90.2,
  "duration_seconds": 240.0
}
```

## 6. Low-Level Design

### Event contract

Subject: `video.upload.queued`

```json
{
  "id": "vid_4c6f38e1c6f27a56",
  "filename": "demo.mp4",
  "raw_path": "assets/raw/vid_4c6f38e1c6f27a56.mp4",
  "size_bytes": 20183615,
  "uploaded_at": "2026-09-21T10:00:00Z",
  "status": "queued"
}
```

JetStream stream: `VIDEO_EVENTS`; subject wildcard: `video.>`; storage: file-backed; retention window: seven days. The publisher uses the video ID plus status as a NATS message ID for broker-side deduplication.

### PostgreSQL schema

```text
videos
  video_id PK, title, views, score, thumbnail, created_at, updated_at

watch_progress
  (user_id, video_id) PK, watch_time_seconds, duration_seconds,
  completion_percentage, last_seen

video_jobs
  video_id PK/FK, filename, raw_path, size_bytes, status,
  error_message, created_at, started_at, completed_at
```

### Concurrency and failure handling

- Go HTTP servers process requests concurrently.
- Upload handler uses `http.MaxBytesReader` and a 500 MB upper bound.
- NATS durable consumer gives at-least-once delivery; worker processing must therefore be safe to retry.
- Job status is persisted before message publishing, so a job has an audit trail even if publishing fails.
- Worker marks failures in PostgreSQL. It withholds JetStream acknowledgement on processing errors, allowing redelivery.
- Local manifest cache is guarded by `sync.RWMutex` and has TTL cleanup.

### HTTP/3 detail

The gateway runs a QUIC/HTTP/3 listener on UDP 8443 using `quic-go/http3`, and an HTTP listener on TCP 8080 mapped to host port 8000. It emits `Alt-Svc: h3=":8443"`. HTTP/3 requires TLS and browser/client support; a self-signed local certificate means the development UI must not claim every request has already upgraded to HTTP/3.

