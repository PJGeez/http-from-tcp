# Architecture & Ingestion Plan: Distributed Video Streaming Platform

This document lays out the system design, API specifications, event flow, and execution milestones for evolving our custom Go web server into a distributed, event-driven video streaming platform.

---

## 📐 System Architecture

Below is the microservice and event-driven data flow of the proposed platform.

```mermaid
graph TD
    Client[Client / Web Browser] -->|1. Upload MP4 / Watch Video| Gateway[API Gateway - Custom Go HTTP Server]
    Gateway -->|Rate Limiting / Auth| Router[Trie Router]
    
    %% Video Upload & Transcoding Flow
    Router -->|2. Multipart Upload| UploadSvc[Upload Service]
    UploadSvc -->|3. Store raw MP4| TempStorage[(Temporary Storage)]
    UploadSvc -->|4. Publish Ingestion Job| Kafka{Event Bus: Kafka / Redis Streams}
    UploadSvc -->|5. Return 202 Accepted| Client
    
    Kafka -->|6. Trigger Ingestion Job| Worker[Transcoding Worker]
    Worker -->|7. Exec ffmpeg| Transcoder[FFmpeg Engine]
    Transcoder -->|8. HLS Segments & Thumbnails| ObjectStorage[(Distributed Object Storage: S3/MinIO)]
    Worker -->|9. Publish Ingestion Finished| Kafka
    
    %% Streaming Flow
    Router -->|10. Stream Playlist / Chunks| StreamSvc[HLS / DASH Streaming Service]
    StreamSvc -->|Read hot files| RedisCache[(Redis Cache)]
    RedisCache -->|Cache Miss| ObjectStorage
    StreamSvc -->|11. Send Adaptive Chunks| Client
    
    %% Analytics & History Flow
    Router -->|12. Event: Watch Progress| AnalyticsSvc[Analytics Service]
    AnalyticsSvc -->|13. Push Events| Kafka
    Kafka -->|14. Aggregate & Index| AnalyticsWorker[Analytics Worker]
    AnalyticsWorker -->|15. Store Metrics| DB[(PostgreSQL / SQLite)]
    AnalyticsWorker -->|16. Cache Recommendation Data| RedisCache
    
    %% Recommendation Flow
    Router -->|17. Get Recommendations| RecSvc[Recommendation API]
    RecSvc -->|18. Query Profiles| DB
```

---

## 📂 Component & Directory Layout

We will structure the platform as monorepo-friendly packages under `cmd/` and `internal/`:

```text
httpfromtcp/
├── cmd/
│   ├── gateway/            # API Gateway & Reverse Proxy (custom HTTP/TLS server)
│   ├── upload_service/     # Multipart Form Upload receiver
│   ├── transcoder_worker/  # FFmpeg-based transcoding background worker
│   └── analytics_worker/   # Consumes watch history, computes analytics
├── internal/
│   ├── db/                 # DB schema (SQLite/PostgreSQL) & query bindings
│   ├── eventbus/           # Event Bus drivers (Go Channels, Redis Streams, or Kafka)
│   ├── storage/            # Storage abstractions (Local S3 / Minio client wrapper)
│   ├── rate_limiter/       # Token bucket rate-limiting middleware
│   ├── router/             # Our Trie router (supports routing to microservices)
│   └── response/           # Stateful response writer
├── assets/                 # Ignored local media storage (mock object storage)
├── Dockerfile
├── docker-compose.yml
└── README.md
```

---

## 📡 API Interface Definitions

We will define structured HTTP endpoints to handle upload, streaming, analytics, and recommendations.

### 1. Ingestion & Upload
*   **`POST /api/videos/upload`**
    *   **Description:** Uploads a raw video file using multipart forms.
    *   **Headers:** `Content-Type: multipart/form-data`
    *   **Response:** `202 Accepted`
    *   **Payload:**
        ```json
        {
          "job_id": "job-8971239-abc",
          "status": "queued",
          "message": "Video uploaded successfully. Transcoding started in background."
        }
        ```

### 2. Adaptive Bitrate Streaming
*   **`GET /stream/:video_id/master.m3u8`**
    *   **Description:** Returns the HLS master playlist file containing available resolutions (e.g., 1080p, 720p, 480p).
    *   **Content-Type:** `application/x-mpegURL`
*   **`GET /stream/:video_id/:resolution/index.m3u8`**
    *   **Description:** Returns the index playlist listing individual `.ts` transport stream chunks.
*   **`GET /stream/:video_id/:resolution/segment_:chunk_id.ts`**
    *   **Description:** Streams a raw 5-second video transport stream segment.
    *   **Content-Type:** `video/MP2T`

### 3. Recommendations & Analytics
*   **`POST /api/analytics/watch-progress`**
    *   **Description:** Heartbeat endpoint tracking watch times, seek actions, and video dropoffs.
    *   **Payload:**
        ```json
        {
          "video_id": "vid-101",
          "user_id": "usr-987",
          "watched_seconds": 45.2,
          "completed": false
        }
        ```
    *   **Response:** `200 OK`
*   **`GET /api/recommendations`**
    *   **Description:** Fetches personalized content recommendations based on watch history.
    *   **Response:** `200 OK` (JSON array of video meta)

---

## ⚡ Data & Event Flow Schema

### Ingestion Event (`video.upload.queued`)
Pushed when an MP4 upload completes:
```json
{
  "event_id": "evt-772183",
  "job_id": "job-8971239-abc",
  "file_path": "assets/temp/raw-video.mp4",
  "video_id": "vid-101",
  "user_id": "usr-987",
  "timestamp": 1784545658
}
```

### Transcoding Completed Event (`video.transcoded.success`)
Pushed when background HLS compilation and thumbnail creation complete:
```json
{
  "event_id": "evt-772212",
  "video_id": "vid-101",
  "master_playlist_url": "/stream/vid-101/master.m3u8",
  "resolutions": ["1080p", "720p", "480p"],
  "thumbnail_url": "/assets/thumbnails/vid-101.jpg",
  "duration_seconds": 124.5
}
```

---

## 📅 Roadmap & Execution Phases

We will build the distributed platform incrementally over 5 execution milestones.

### Milestone 1: Multipart Parser & Upload Pipeline
*   Extend our custom HTTP server request parsing to support `multipart/form-data` parsing.
*   Stream raw file parts directly to a temporary directory on the disk without loading the whole file into RAM.
*   Build an internal job queue (Go-native channel-based event bus) to signal background workers.

### Milestone 2: Background Transcoding Worker (HLS & Thumbnails)
*   Install and bind `ffmpeg` inside the application container.
*   Write the transcoding worker consuming raw video jobs, running subprocess ffmpeg instructions to:
    1.  Extract a thumbnail image from the middle of the video.
    2.  Transcode the input MP4 into HLS segments (`.ts`) and manifests (`.m3u8`) in three qualities (480p, 720p, 1080p).
*   Add S3 storage abstractions to upload files to Object Storage (simulated locally using directories or a local MinIO bucket).

### Milestone 3: HLS Streaming Server & Redis Caching
*   Implement routes in our Trie router to serve master and child `.m3u8` playlists and `.ts` chunks.
*   Integrate Redis to cache hot playlist segments, bypassing disk read overhead on high concurrent viewers.
*   Verify dynamic resolution adaptation by embedding a simple HTML5 video player (using HLS.js) on the landing page (`/`).

### Milestone 4: Event-Driven Analytics & Database Tier
*   Implement a relational database schema (SQLite or PostgreSQL) to persist user watch data and video metadata.
*   Configure the telemetry watch progress heartbeat endpoint to publish events to our event bus.
*   Write the analytics worker consuming heartbeat events and updating the database metrics asynchronously.

### Milestone 5: Rate Limiting & Recommendations
*   Add a Token Bucket rate-limiting middleware in our HTTP gateway to guard endpoints.
*   Write a basic collaborative filtering or tag-based recommendation logic serving personalization profiles.
*   Verify the entire distributed network locally via a single `docker-compose` stack (Gateway, Transcoder, Redis, MinIO, Postgres).
