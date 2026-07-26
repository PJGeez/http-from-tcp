# Task List: Distributed Video Streaming Platform (HTTP/3 & GoFr Microservices)

- [x] **Phase 1: HTTP/3 API Gateway (`feature/http3-gateway`)**
  - [x] Initialize GoFr & HTTP/3 dependencies in `go.mod`
  - [x] Create HTTP/3 & TLS server gateway in `cmd/gateway/`
  - [x] Implement Token Bucket Rate Limiting middleware
  - [x] Build interactive HTML5 HLS Video Player web dashboard (`cmd/gateway/static/index.html`)
  - [x] Commit changes and update `documents/progress.md`

- [ ] **Phase 2: Video Ingestion Service (`feature/upload-service`)**
  - [ ] Create GoFr REST microservice `cmd/upload_service/`
  - [ ] Implement streaming `POST /api/videos/upload` multipart file ingestion to `assets/raw/`
  - [ ] Implement PubSub event publishing (`video.upload.queued`)
  - [ ] Write unit/integration tests
  - [ ] Commit changes and update `documents/progress.md`

- [ ] **Phase 3: Background Transcoding Worker (`feature/transcoder-worker`)**
  - [ ] Create GoFr worker service `cmd/transcoder_worker/`
  - [ ] Implement FFmpeg pipeline (Poster image extraction + 1080p/720p/480p HLS segments)
  - [ ] Implement event handler consuming `video.upload.queued` and emitting `video.transcoded.success`
  - [ ] Implement storage abstraction layer
  - [ ] Commit changes and update `documents/progress.md`

- [ ] **Phase 4: HLS Adaptive Streaming & Caching Service (`feature/hls-streaming`)**
  - [ ] Create GoFr microservice `cmd/stream_service/`
  - [ ] Implement HLS routes serving `.m3u8` master/child playlists and `.ts` media segments with HTTP Range headers
  - [ ] Integrate Redis caching for `.m3u8` playlists to minimize disk I/O
  - [ ] Write streaming tests
  - [ ] Commit changes and update `documents/progress.md`

- [ ] **Phase 5: Analytics & Recommendation Service + Containerization (`feature/analytics-recommendations`)**
  - [ ] Create GoFr microservice `cmd/analytics_service/` with PostgreSQL/SQLite datastore
  - [ ] Implement watch progress heartbeat endpoint `POST /api/analytics/watch-progress`
  - [ ] Implement recommendation & catalog query API `GET /api/recommendations`
  - [ ] Update `docker-compose.yml` and microservices configuration
  - [ ] Final integration testing and merge all feature branches into `main`
  - [ ] Create final `walkthrough.md` artifact
