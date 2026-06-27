# Video Streaming Server: Learning Path & Git Branch Plan

This document outlines a phased development plan to evolve our custom HTTP server into a production-grade video streaming server. We will use dedicated Git branches to implement progressive streaming features.

---

## 🗺️ Roadmap & Git Branch Plan

```mermaid
graph TD
    main[main: Base HTTP/1.1 Server] --> feat-range[feature/range-requests: Partial Content Seek]
    feat-range --> feat-chunked[feature/video-buffering-chunked: Memory Optimization]
    feat-chunked --> feat-hls[feature/hls-streaming: Adaptive Bitrate Streaming]
```

### Phase 1: HTTP Range Requests (Seeking & Scrubbing)
*   **Git Branch:** `feature/range-requests`
*   **Goal:** Enable clients (browsers) to request specific byte ranges of a video rather than downloading the entire file. This is crucial for scrubbing/seeking.
*   **Implementation Steps:**
    1.  Parse the `Range: bytes=start-end` HTTP header from incoming requests.
    2.  Validate the range against the actual size of the video file.
    3.  Respond with **Status `206 Partial Content`**.
    4.  Set the `Content-Range: bytes start-end/total` and matching `Content-Length` headers.
    5.  Seek directly to the requested byte position in the file and stream only that section.
*   **Why it matters:** Browsers will reject video players that do not support byte ranges, as they cannot seek backwards or skip chunks.

### Phase 2: Memory-Efficient Chunked Video Buffering
*   **Git Branch:** `feature/video-buffering-chunked`
*   **Goal:** Avoid loading large video files entirely into RAM (`os.ReadFile`).
*   **Implementation Steps:**
    1.  Open the video file descriptor dynamically upon request.
    2.  Allocate a small, fixed-size ring buffer (e.g., 64KB).
    3.  Stream chunks from the disk file directly into the TCP socket using chunked transfer encoding or standard incremental writes.
    4.  Implement flow-control backpressure so the server only reads from disk as fast as the client's network connection can consume bytes.
*   **Why it matters:** Reading files entirely into memory crashes servers when multiple clients request large HD files simultaneously.

### Phase 3: Adaptive Bitrate Streaming via HLS (HTTP Live Streaming)
*   **Git Branch:** `feature/hls-streaming`
*   **Goal:** Adapt stream resolution and bitrate dynamically based on the client's current internet speed.
*   **Implementation Steps:**
    1.  Use `ffmpeg` to pre-segment the video file into:
        *   Various resolutions (e.g., 480p, 720p, 1080p).
        *   Short 2-10 second video transport files (`.ts` segments).
        *   Master and media index playlist playlists (`.m3u8` text files).
    2.  Extend the server handler to serve `.m3u8` playlists with the MIME type `application/x-mpegURL`.
    3.  Serve segment files `.ts` with `video/MP2T`.
    4.  Integrate a frontend player (like HLS.js or video.js) to consume the stream.
*   **Why it matters:** HLS is the industry standard for modern web streaming (used by YouTube, Netflix, etc.) as it ensures a smooth, buffer-free playback experience.
