# StreamPulse Interview Simulation

Use this as a demanding mock interview. Answer out loud first, then compare with the model answer. Do not overclaim: describe current implementation accurately and distinguish it from the next production milestone.

## Opening pitch

**Interviewer:** Give me a two-minute overview of this project.

**Strong answer:**

“StreamPulse is a video-on-demand platform I built to demonstrate distributed backend design around a realistic media-processing workflow. A React client uploads an MP4 through a Go API gateway. The upload service persists an ingestion job and publishes a durable JetStream event. A separate FFmpeg worker consumes that event asynchronously, generates HLS renditions at 1080p, 720p, and 480p plus a thumbnail, then marks the job ready. A stream service serves HLS playlists and segments, while an analytics service persists playback progress and video metadata in PostgreSQL. The gateway exposes HTTP and HTTP/3-capable QUIC entry points, reverse proxies services, rate-limits traffic, and exports Prometheus metrics. The key design decision is separating fast upload acknowledgement from slow CPU-intensive transcoding.”

## Architecture and system-design questions

### 1. Why did you call this a distributed system?

**Answer:**

“It has independently running services with network communication, durable shared infrastructure, and separate failure domains. The upload service, worker, stream service, analytics service, NATS, PostgreSQL, and gateway are separate Compose services. Upload does not invoke FFmpeg in-process; it writes job state and sends a durable event. A worker can restart and later consume the message. PostgreSQL owns shared state across service instances. I would call it a distributed microservice prototype rather than a fully production-distributed platform because media still uses a shared local volume and cache is local memory. The next step is MinIO/S3 and Redis/CDN.”

### 2. Why use asynchronous transcoding?

**Answer:**

“FFmpeg is CPU-heavy and can take far longer than an HTTP request should remain open. Returning after durable queueing keeps upload latency bounded, prevents gateway threads from being tied up, and lets workers scale independently. It also makes retries and observability possible through persisted job status.”

### 3. What happens if the worker crashes halfway through transcoding?

**Answer:**

“The worker uses a JetStream durable consumer and acknowledges only after successful processing. If it crashes before ACK, JetStream redelivers the message after the configured acknowledgement wait. The job row remains in `processing` or gets marked failed on an observed FFmpeg failure. Because delivery is at least once, transcoding must be treated as retryable and future work includes stricter idempotency and cleanup of partial artifacts.”

### 4. Why NATS JetStream instead of direct HTTP from upload to worker?

**Answer:**

“Direct HTTP tightly couples producer availability to worker availability and loses work if the worker is down unless the producer implements a durable outbox and retry system. JetStream persists the event and consumer cursor, gives durable consumption and redelivery, and lets more consumers subscribe later without changing upload code.”

### 5. Is it exactly-once processing?

**Answer:**

“No. It is at-least-once delivery. A message can be redelivered after an ACK failure or worker crash. The design counters that with stable video IDs, a job table, and retry-safe output paths, but exactly once requires broader idempotency guarantees and usually an outbox/inbox strategy.”

### 6. Why PostgreSQL?

**Answer:**

“The platform needs durable relational state for job lifecycle, video metadata, and watch progress keyed by user and video. PostgreSQL provides transactions, constraints, indexes, and concurrent access across multiple service replicas. The implementation uses a `pgxpool` connection pool and migrations at startup.”

### 7. What does the recommendation algorithm do?

**Answer:**

“Currently it is deliberately simple: stored videos are ordered by score and views. It is a catalog-ranking endpoint, not machine-learning personalization. A next version would derive features from watch completion, recency, tags, and similar-user behavior, likely in a separate offline/online recommendation pipeline.”

### 8. Explain HLS and adaptive bitrate streaming.

**Answer:**

“FFmpeg creates small transport-stream segments and playlists. The master playlist advertises variants at 1080p, 720p, and 480p with bandwidth and resolution metadata. HLS.js measures available bandwidth and buffer health, then requests an appropriate variant playlist and its segments. This adapts quality without a single giant MP4 download.”

### 9. Why HTTP/3, and is the project always using it?

**Answer:**

“HTTP/3 runs HTTP over QUIC on UDP with TLS 1.3. QUIC multiplexes streams without TCP’s connection-level head-of-line blocking after packet loss and supports connection migration. The gateway exposes an HTTP/3 listener and advertises Alt-Svc. However, a browser only uses it when TLS trust, UDP reachability, and client support allow it. Locally we use a self-signed certificate, so I describe it as HTTP/3-capable rather than claiming every UI request is HTTP/3.”

### 10. How is rate limiting implemented?

**Answer:**

“The gateway has an in-memory token bucket limiter. Each bucket has capacity and refill rate; requests consume one token, and over-limit requests receive 429. It protects the demo gateway but is not globally consistent across replicas. A production version would use a shared distributed limiter, such as Redis-based counters or an edge proxy.”

## Low-level implementation questions

### 11. Walk through upload code.

**Answer:**

“The handler permits POST only, wraps the request with `http.MaxBytesReader` for 500 MB, parses multipart input, obtains the `file` field, creates a cryptographically random video ID, streams the file to storage, writes a `video_jobs` row as queued, and publishes `video.upload.queued`. It returns 201 only after queue publication succeeds.”

### 12. How do you avoid a false success on transcoding?

**Answer:**

“The UI polls the persisted job endpoint rather than merely checking whether `master.m3u8` exists. A production-hardening item is to ensure every FFmpeg command error is propagated; that is an identified remaining flaw in the current FFmpeg implementation and should be fixed before claiming perfect failure handling.”

### 13. How do you serve seeking/range requests?

**Answer:**

“The stream service uses Go’s `http.ServeFile` for HLS segments. It understands the Range header and can return `206 Partial Content`, which allows seeking and resumable segment reads.”

### 14. How is manifest caching implemented?

**Answer:**

“Master and variant playlists use an in-memory map with an RWMutex and five-minute TTL. It avoids repeated disk reads for hot manifests. It is not Redis today, so each stream service replica has its own cache; moving it to Redis is on the roadmap.”

### 15. What data model supports watch progress?

**Answer:**

“`watch_progress` has composite primary key `(user_id, video_id)`, current watch time, duration, computed completion percentage, and last-seen time. A heartbeat upserts this record. The implementation increments a video’s view count only when that user-video record first appears, avoiding artificial view inflation from recurring heartbeats.”

## Security and production challenge questions

### 16. What are the biggest security gaps?

**Answer:**

“There is no authN/authZ yet, CORS is permissive, media URLs are public, and upload validation relies mainly on extension/client content type. I would add OIDC/JWT validation at the gateway, role checks for upload, file signature/probe validation, quotas, signed URLs or cookies for HLS, TLS with trusted certs, and secrets outside Compose.”

### 17. How would you scale transcoding?

**Answer:**

“Run multiple worker replicas under the same durable consumer group, cap FFmpeg concurrency per worker, and use queue depth and CPU metrics to autoscale. For very long videos, split work by rendition or chunks, but that requires careful manifest assembly and segment boundary control.”

### 18. How would you remove the shared filesystem?

**Answer:**

“Use S3-compatible storage such as MinIO or AWS S3. Upload streams raw media to an object key; the worker downloads to temporary disk only to run FFmpeg and uploads output playlists, segments, and thumbnail; stream service reads from object storage, preferably behind a CDN. This removes the host-volume coupling and enables replicas on different nodes.”

### 19. How would you observe an upload end-to-end?

**Answer:**

“Use a correlation ID/video ID in structured logs and event headers, Prometheus metrics for queue depth, job duration, FFmpeg failures, request latency, cache ratio, and stream errors, plus OpenTelemetry tracing from gateway through upload, NATS publish/consume, worker, and database.”

### 20. What would you change first if users report uploads stuck in processing?

**Answer:**

“Inspect job status timestamps, worker logs, JetStream consumer pending/ack state, and FFmpeg exit codes. Then add bounded retries with backoff, a maximum delivery count and dead-letter stream, alerts for job age, and an operator retry endpoint. I would also fix the FFmpeg error propagation so a failed rendition cannot appear ready.”

## Rapid-fire questions

| Question | Short answer |
|---|---|
| Why a gateway? | Single public entry point, routing, rate limit, static UI, protocol handling, and observability. |
| Why not synchronous RPC for upload-to-worker? | Transcoding latency and availability should not block upload acknowledgement. |
| What consistency model for job state? | PostgreSQL is the durable source of truth; event delivery is at least once. |
| Why HLS instead of serving MP4? | Segmenting enables adaptive bitrate, better buffering, and CDN-friendly delivery. |
| Does HTTP/3 eliminate all HOL blocking? | It avoids TCP connection-level HOL between independent QUIC streams; loss still affects packets within the affected stream. |
| Does Postgres make everything distributed? | No. It provides shared durable state; distributed behavior comes from the overall multi-process design and communication. |
| Biggest remaining architecture gap? | Shared local media storage; move to MinIO/S3. |
| Biggest correctness gap? | FFmpeg command errors need strict propagation and output validation. |
| Biggest UI gap? | Real upload byte progress, richer status/error/retry UX, and lazy loading of player dependencies. |

## Closing question: what are you most proud of?

“I am proud that the project is not only a UI around FFmpeg. I separated the upload request from long-running work, added durable events and job state, and made the frontend consume the same durable state operators would inspect. I also understand where the architecture stops being production-grade today, especially object storage, distributed cache, security, and robust retry semantics.”

