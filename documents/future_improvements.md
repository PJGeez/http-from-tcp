# Future Architectural Improvements & Roadmap

Here are the recommended areas of improvement to scale the StreamPulse platform for production workloads:

---

## 1. Distributed PubSub Event Broker (RabbitMQ / Kafka)
* **Current State:** Cross-container notification uses direct HTTP webhooks. If the transcoder worker container crashes, events are lost.
* **Proposed State:** Replace in-memory PubSub with an AMQP broker like **RabbitMQ** or **Apache Kafka**.
* **Benefit:** Ensures task persistence, event retries, dead-letter exchanges (DLX) for failed jobs, and load balancing across multiple worker instances.

---

## 2. Distributed Object Storage (MinIO / AWS S3)
* **Current State:** Media files are saved to a shared local filesystem directory (`assets/`).
* **Proposed State:** Integrate Go S3 SDKs and upload ingested raw videos and transcoded HLS chunks directly to **AWS S3** or self-hosted **MinIO**.
* **Benefit:** Decouples storage from container lifecycles, enables edge delivery, and guarantees horizontal storage scaling.

---

## 3. Parallelized Chunk-based Transcoding
* **Current State:** A single worker transcodes the entire video sequentially.
* **Proposed State:** Segment the raw uploaded `.mp4` into 10-second chunks using `ffmpeg`, distribute these chunks to multiple transcoder worker pods to transcode in parallel, and merge the HLS manifests at the end.
* **Benefit:** Decreases transcoding times for 1-hour videos from 15 minutes to under 60 seconds.

---

## 4. Playback State Synchronization & Local Resume
* **Current State:** Watch progress is recorded in the PostgreSQL database every 5 seconds.
* **Proposed State:** Synchronize the watch progress state with browser local storage. When a user returns to a video, prompt them to resume from their last recorded position.
* **Benefit:** Premium user experience mirroring Netflix's behavior.

---

## 5. Security, OAuth2 / OIDC & Content Protection
* **Current State:** Endpoints are publicly accessible without authentication.
* **Proposed State:** Enforce JWT token verification on the API Gateway. Introduce **Signed Cookies / HLS AES-128 Encryption keys** for media segments.
* **Benefit:** Protects media copyrights and limits API access to authenticated subscribers.
