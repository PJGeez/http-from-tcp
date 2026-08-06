# Post-Phase 5 Resolutions & Bug Fixes

Here is the comprehensive record of all fixes and enhancements implemented after the completion of Phase 5 microservices:

---

## 1. Directory Structure Isolation & Reorganization
* **Issue:** The repository root was cluttered with both Go code and static assets, lacking standard production microservices separation.
* **Resolution:** Moved all microservice source code (`cmd/`, `internal/`), configurations (`config/`), and unit/integration tests (`tests/`) into a dedicated `/backend/` directory. Isolated the React + TypeScript frontend into `/frontend/`.
* **Outcome:** Clean separation of concerns. Developers can run backend commands inside `backend/` and frontend commands inside `frontend/` without namespace collisions.

---

## 2. HLS Playlist Parsing Bug (RFC 8216 Compliance)
* **Issue:** Custom uploaded videos threw `MANIFEST_PARSING_ERROR` / `networkError` in HLS.js.
* **Root Cause:** The FFmpeg transcoding engine in [`backend/internal/ffmpeg/ffmpeg.go`](file:///home/prajwal/BOOTy/httpfromtcp/backend/internal/ffmpeg/ffmpeg.go) generated the `master.m3u8` file with leading whitespaces. RFC 8216 strictly requires `#EXTM3U` and `#EXT-X-STREAM-INF` to start at column 0.
* **Resolution:** Removed all leading spaces from the HLS manifest generator templates.
* **Outcome:** All variant playlists now parse correctly across standard video players.

---

## 3. Frontend TailwindCSS & PostCSS Rendering Integration
* **Issue:** Loading the React frontend dev server on port `3000` or production on port `8000` rendered blank unstyled HTML elements.
* **Root Cause:** The frontend did not contain `tailwind.config.js` or `postcss.config.js`. Vite skipped scanning the TSX source code for utility classes, resulting in an empty stylesheet.
* **Resolution:** Created configuration files scanning `./src/**/*.{js,ts,jsx,tsx}` and integrated them with the main CSS entry point.
* **Outcome:** The CSS bundle size expanded from `0.16 KB` to a complete `23.40 KB`, fully rendering the Netflix dark mode.

---

## 4. Cross-Service Container Notification Webhook
* **Issue:** Uploaded videos did not trigger transcoding when running inside isolated containers.
* **Root Cause:** The PubSub module was an in-memory Go channel. Since `upload_service` and `transcoder_worker` run in separate processes inside separate container networks, the `video.upload.queued` event never reached the transcoder.
* **Resolution:** Created a `POST /api/transcode` endpoint on the transcoder worker. The upload service now dispatches an HTTP webhook request to notify the worker across container boundaries.
* **Outcome:** Automated, event-driven background transcoding functions perfectly in multi-container setups.

---

## 5. Master Manifest Playback Readiness Polling
* **Issue:** Playing newly uploaded streams immediately after uploading threw a `Playback Error: networkError`.
* **Root Cause:** FFmpeg transcoding takes 15–30 seconds. The frontend had a hardcoded 2-second timeout before starting the player modal, meaning HLS.js requested a non-existent `master.m3u8` manifest.
* **Resolution:** Implemented status polling in [`UploadModal.tsx`](file:///home/prajwal/BOOTy/httpfromtcp/frontend/src/components/UploadModal.tsx). The UI now polls the stream service every second and launches the HLS player only after the manifest returns `200 OK`.
* **Outcome:** Guaranteed video playback without early termination errors.
