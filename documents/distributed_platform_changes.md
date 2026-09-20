# Distributed Platform Changes

This document records the changes made after the initial architecture review. It is useful both as an implementation log and as a concise explanation of the current system state.

## Why the changes were necessary

The original repository ran multiple containers, but important boundaries were local-only:

- The upload service notified the worker with a fire-and-forget HTTP request.
- `internal/pubsub` was an in-memory event bus and could not communicate across containers.
- The PostgreSQL container existed, but the running analytics service used Go maps and lost data on restart.
- The frontend inferred successful transcoding by polling for a generated file and animated parts of the pipeline with fixed timers.

The changes below establish durable messaging, durable state, and a truthful UI status flow.

## Change 1: Durable event delivery with NATS JetStream

Commit: `db01d0a feat(events): use durable NATS JetStream transcoding jobs`

Implemented:

- Added NATS with JetStream and persistent volume storage to `docker-compose.yml`.
- Added `backend/internal/eventbus`, a NATS JetStream integration.
- The upload service publishes `video.upload.queued` to the `VIDEO_EVENTS` stream only after the uploaded media is accepted.
- The transcoder has a durable `transcoder-worker` consumer.
- A job is acknowledged only when processing succeeds. If the worker crashes or returns an error before acknowledgement, JetStream can redeliver the job.
- Completion is published as `video.transcoded.success`.

Why this matters:

An in-memory Go channel is useful within one process but is not a distributed message broker. JetStream persists messages to the NATS volume and keeps consumer delivery state, so a worker restart does not automatically lose queued work.

Current limitation:

The event stream has durable delivery and redelivery, but it does not yet have a dead-letter policy, retry backoff policy, monitoring dashboard, or an idempotency record separate from the job table.

## Change 2: PostgreSQL-backed analytics and catalog

Commit: `8a8dd7c feat(analytics): persist video telemetry in PostgreSQL`

Implemented:

- Added `pgx` connection pooling.
- The analytics service now connects using `DATABASE_URL` or `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, and `DB_NAME`.
- Startup migration creates `videos` and `watch_progress` tables and a recommendation index.
- `POST /api/analytics/watch-progress` persists watch state.
- `GET /api/recommendations` reads recommendations from PostgreSQL instead of a process-local map.
- A view is incremented only when a user creates their first watch-progress record for a video, not for every five-second heartbeat.

Why this matters:

State now survives service restarts and can be accessed by multiple analytics service instances sharing the same database.

## Change 3: Persistent transcoding job state

Commit: `7e89f45 feat(jobs): persist transcoding status across services`

Implemented:

- Added a `video_jobs` PostgreSQL table.
- The upload service creates a job before publishing it to JetStream.
- The transcoder changes status to `processing`, then `ready` after successful HLS output and success-event publication.
- A transcoding failure is stored as `failed` with an error message.
- Added `GET /api/videos/{id}/status`, routed by the gateway to analytics/job-state service.
- Upload and worker services now depend on both PostgreSQL and NATS in Compose.

Job-state model:

```text
Upload completed
  → queued
  → processing
  → ready

Any processing failure
  → failed
```

Why this matters:

The frontend and operators now have a durable source of truth. A browser no longer has to guess whether the existence of a file means a successful transcode.

## Change 4: Frontend reflects real backend state

Commit: `801a276 feat(frontend): reflect durable transcoding job status`

Implemented:

- Added a typed `VideoJobStatus` client model.
- Upload workflows poll `GET /api/videos/{id}/status`.
- The UI distinguishes worker processing, successful readiness, and an explicit failed job.
- The event step says a job was durably queued in JetStream rather than claiming a timer proves worker pickup.
- Reworded the player transport label: HTTP/3 is available through the gateway, but the UI no longer falsely guarantees that this particular browser connection negotiated it.

## Change 5: Dependency metadata cleanup

Commit: `b609b91 chore(deps): mark PostgreSQL driver as direct`

This makes `pgx` a direct dependency in `go.mod`, accurately reflecting the production PostgreSQL implementation.

## Current distributed-system status

Implemented distributed boundaries:

- API gateway to independently running services over HTTP.
- Durable asynchronous command/event delivery through NATS JetStream.
- Shared persistent relational state in PostgreSQL.
- Independent failure domains for gateway, upload, worker, stream, and analytics services.
- Prometheus scraping across service boundaries.

Not yet distributed:

- Media is still stored in a shared local `assets/` volume. The next major milestone is MinIO/S3 object storage.
- The manifest cache is local process memory, not Redis.
- Authentication, authorization, signed media access, DLQ/retry policy, tracing, and autoscaling are not yet implemented.

