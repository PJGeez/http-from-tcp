# Distributed Video Streaming Platform (HTTP/3 & GoFr Microservices)

Welcome to **StreamPulse**, an event-driven, microservice-based distributed video streaming platform built in Go.

Evolved from a custom low-level TCP/HTTP server, this repository features **5 specialized microservices**, **HTTP/3 (QUIC) transport**, **multi-bitrate HLS adaptive streaming**, **automated FFmpeg background transcoding**, **RAM manifest caching**, **telemetry analytics**, and an interactive **HTML5 HLS Video Player Web Dashboard**.

---

## 🚀 Key Features

*   **HTTP/3 (QUIC) API Gateway (`cmd/gateway/`):** Dual HTTP/3 (UDP `8443`) and HTTP/HTTPS (`8080`) listener with automatic `Alt-Svc: h3=":8443"` protocol advertisement.
*   **Token Bucket Rate Limiter (`internal/ratelimit/`):** In-memory Token Bucket middleware enforcing per-IP burst limits with $O(1)$ timestamp tracking and automatic background cleanup.
*   **Streaming REST Video Upload (`cmd/upload_service/`):** `POST /api/videos/upload` handling file uploads up to 500MB directly to disk (`assets/raw/`) without RAM saturation.
*   **Background Transcoding Worker (`cmd/transcoder_worker/`):** Asynchronous event-driven worker consuming `video.upload.queued` jobs and invoking FFmpeg to extract poster thumbnails (`assets/thumbnails/`) and generate 1080p, 720p, 480p HLS segments + `master.m3u8` manifests (`assets/hls/`).
*   **HLS Adaptive Streaming & Caching (`cmd/stream_service/`):** Serves master/variant playlists and `.ts` media segments with **HTTP Byte-Range seeking** (`206 Partial Content`), CORS support, and low-latency in-memory/Redis TTL manifest caching (`internal/cache/`).
*   **Analytics & Recommendations (`cmd/analytics_service/`):** Database datastore (`internal/db/`) recording user watch telemetry heartbeats (`POST /api/analytics/watch-progress`) and serving top recommended stream rankings (`GET /api/recommendations`).
*   **Interactive HLS Web Player Dashboard (`cmd/gateway/static/index.html`):** Dark-mode HTML5 video player with adaptive quality selection, connection protocol telemetry, and rate-limit monitoring.
*   **Centralized Test Suite (`tests/`):** Comprehensive unit and integration test suites built with **Testify** (`github.com/stretchr/testify`) covering all 10 package modules with 100% test pass rates.

---

## 🏗️ Platform Architecture

```mermaid
graph TD
    Client[Client / HLS Web Player UI] -->|HTTP/3 QUIC / TLS 1.3| Gateway[1. API Gateway - cmd/gateway :8080 / :8443]
    
    Gateway -->|Rate Limiting & Auth| Router{GoFr Microservice Router}
    
    Router -->|POST /api/videos/upload| UploadSvc[2. Upload Service - cmd/upload_service :8081]
    UploadSvc -->|Save Raw MP4| RawStorage[(assets/raw/)]
    UploadSvc -->|Publish video.upload.queued| EventBus{Event Bus / PubSub}
    
    EventBus -->|Consume Ingestion Job| Worker[3. Transcoder Worker - cmd/transcoder_worker :8082]
    Worker -->|Subprocess Transcode| FFmpeg[FFmpeg Engine]
    FFmpeg -->|HLS Manifests & .ts Chunks| StreamStorage[(assets/hls/ & assets/thumbnails/)]
    Worker -->|Publish video.transcoded.success| EventBus
    
    Router -->|GET /stream/...| StreamSvc[4. Streaming Service - cmd/stream_service :8083]
    StreamSvc -->|Cached Playlists| Cache[(RAM / Redis Cache)]
    Cache -->|Cache Miss| StreamStorage
    
    Router -->|POST /api/analytics/watch-progress| AnalyticsSvc[5. Analytics Service - cmd/analytics_service :8084]
    AnalyticsSvc -->|Store Telemetry & Query Recs| DB[(Database Store)]
```

---

## 📦 Microservices Breakdown

| Microservice | Directory | Port | Responsibilities |
| :--- | :--- | :--- | :--- |
| **API Gateway** | `cmd/gateway/` | `8080` / `8443` (UDP) | HTTP/3 QUIC engine, `Alt-Svc` headers, Token Bucket rate limiter, static HLS player dashboard. |
| **Upload Service** | `cmd/upload_service/` | `8081` | REST multipart ingestion to `assets/raw/`, `video.upload.queued` event emission. |
| **Transcoder Worker** | `cmd/transcoder_worker/` | `8082` | FFmpeg multi-bitrate HLS segmentation (1080p, 720p, 480p) + poster thumbnail extraction. |
| **Streaming Service** | `cmd/stream_service/` | `8083` | `.m3u8` playlist serving, `.ts` chunk streaming with Range header seeking, TTL manifest cache. |
| **Analytics Service** | `cmd/analytics_service/` | `8084` | Watch progress heartbeat telemetry, recommendation ranking, catalog indexing. |

---

## 📂 Repository Directory Layout

```text
httpfromtcp/
├── cmd/
│   ├── gateway/            # 1. API Gateway & HTTP/3 Engine
│   │   ├── main.go
│   │   └── static/         # HLS Web Player UI Dashboard (index.html)
│   ├── upload_service/     # 2. Streaming REST Video Ingestion Microservice
│   │   └── main.go
│   ├── transcoder_worker/  # 3. Background FFmpeg Transcoding Worker
│   │   └── main.go
│   ├── stream_service/     # 4. HLS Adaptive Streaming Microservice
│   │   └── main.go
│   └── analytics_service/  # 5. Telemetry Analytics & Recommendation Microservice
│       └── main.go
├── internal/
│   ├── cert/               # Self-signed ECDSA P-256 TLS/QUIC certificate generator
│   ├── ratelimit/          # Token Bucket rate limiter middleware
│   ├── pubsub/             # Thread-safe in-memory event broker
│   ├── storage/            # Media asset directory abstraction layer
│   ├── ffmpeg/             # FFmpeg transcoding & thumbnail extraction engine
│   ├── cache/              # Manifest TTL cache manager (RAM/Redis)
│   ├── db/                 # Database persistence layer for watch telemetry
│   ├── headers/            # Custom HTTP headers parser
│   ├── request/            # Stateful HTTP request parser
│   ├── response/           # Stateful HTTP response & status line writer
│   ├── router/             # Trie-based HTTP request router
│   └── server/             # TCP socket server engine
├── tests/                  # Centralized Testify Test Suites
│   ├── analytics/          # Analytics DB & endpoint tests
│   ├── gateway/            # Gateway & Alt-Svc tests
│   ├── headers/            # Headers parser tests
│   ├── ratelimit/          # Token Bucket tests
│   ├── request/            # Request parser tests
│   ├── router/             # Router matching tests
│   ├── server/             # TCP server concurrency tests
│   ├── stream/             # HLS streaming & Range seeking tests
│   ├── transcoder/         # Transcoder pipeline & storage tests
│   └── upload/             # Multipart upload & PubSub tests
├── assets/                 # Shared media assets directory (raw, hls, thumbnails)
├── documents/              # Implementation plan, task list, & progress logs
│   ├── implementation_plan.md
│   ├── tasks.md
│   └── progress.md
├── docker-compose.yml      # Multi-container orchestration config
├── go.mod                  # Go module definition
└── README.md
```

---

## 🛠️ Quick Start

### Method 1: Docker Compose (Multi-Container Stack)
To launch all 5 microservices simultaneously:
```bash
docker-compose up --build
```

### Method 2: Running Microservices Locally
Start each microservice in separate terminal windows:
```bash
# 1. API Gateway (Port 8080 & 8443)
go run cmd/gateway/main.go

# 2. Upload Service (Port 8081)
go run cmd/upload_service/main.go

# 3. Transcoder Worker (Port 8082)
go run cmd/transcoder_worker/main.go

# 4. Streaming Service (Port 8083)
go run cmd/stream_service/main.go

# 5. Analytics Service (Port 8084)
go run cmd/analytics_service/main.go
```

Access the HLS Web Player Dashboard in your browser at:
**`http://localhost:8080/`**

---

## 🧪 Running Unit & Integration Tests

Execute the full suite across all 10 test packages:
```bash
go test -count=1 ./tests/...
```

---

## 📄 Documentation & Roadmap

For detailed step-by-step progress logs and architecture designs, refer to:
- [Implementation Plan](documents/implementation_plan.md)
- [Task Tracker](documents/tasks.md)
- [Milestone Progress Log](documents/progress.md)
