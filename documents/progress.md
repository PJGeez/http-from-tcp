# HTTP Server from TCP - Progress Log

This progress log tracks the learning steps, milestones, and architectural decisions made while building an HTTP/1.1 server from a raw TCP socket in Go.

---

## Milestones & Completed Steps

### 1. File Chunking & Reading (Base Implementation)
- **Goal:** Read contents of a local file (`messages.txt`) exactly 8 bytes at a time and print it out.
- **Key Learning:** Learned how to work with fixed-size byte buffers (`make([]byte, 8)`) and handle the `io.EOF` error to stop reading when the file ends.

### 2. Chunk-to-Line Buffering (Decoupling Presentation from Parsing)
- **Goal:** Continue reading the file 8 bytes at a time, but reconstruct and print the output **line-by-line** rather than in raw 8-byte chunks.
- **Key Learning:** Implemented a stateful line-buffering algorithm:
  - Aggregated input chunks into a persistent `currentLine` buffer.
  - Split incoming bytes on `\n` to process whole lines immediately while saving any incomplete remainder for the next iteration.
  - Handled the end-of-file trailing string.

### 3. Asynchronous Streaming with Channels & Goroutines
- **Goal:** Decouple the reading source from the consumer by running the reading loop concurrently.
- **Key Learning:**
  - Wrote `getLinesChannel(f io.ReadCloser) <-chan string`.
  - Used a Go goroutine (`go func()`) to process the stream asynchronously in the background.
  - Used Go channels (`chan string`) to stream finished lines to the main execution flow.
  - Managed resource lifecycle by deferring file closure (`f.Close()`) and channel closure (`close(ch)`) inside the goroutine.

### 4. Raw TCP Server Setup
- **Goal:** Move from reading static files to listening for real-time network traffic.
- **Key Learning:**
  - Initialized a TCP listener using Go's standard library `net.Listen("tcp", ":42069")`.
  - Created an infinite loop using `listner.Accept()` to block and wait for incoming client connections.
  - Passed the raw `net.Conn` (which implements `io.ReadCloser`) directly into `getLinesChannel` to stream network data line-by-line.
  - Ensured network errors/disconnects are handled gracefully without crashing the infinite server loop.

### 5. UDP Packet Sender (Exploring Connectionless Protocols)
- **Goal:** Build a UDP client to fully understand the difference between UDP and TCP.
- **Key Learning:**
  - Resolved UDP addresses using `net.ResolveUDPAddr`.
  - Used `net.DialUDP` to prepare a connectionless socket.
  - Integrated `bufio.Reader` to capture keyboard inputs from `os.Stdin`.
  - Sent messages as discrete UDP packets using `conn.Write`.
  - Observed the core characteristic of UDP: **it is fire-and-forget**. We can send packets successfully even if no listener/receiver is online, with zero connection handshake or errors.

### 6. HTTP Request Line Parser
- **Goal:** Implement parsing and validation for the HTTP/1.1 request-line.
- **Key Learning:**
  - Designed the `Request` and `RequestLine` structs to hold HTTP request metadata.
  - Implemented `RequestFromReader` to slurp inputs from an `io.Reader` and parse the request-line.
  - Split the request line by spaces (expecting exactly 3 parts: Method, Request Target, HTTP Version).
  - Validated that the HTTP Method consists only of uppercase alphabetic characters.
  - Validated that the protocol version is exactly `HTTP/1.1`.
  - Added unit tests matching various positive and negative scenarios (invalid version, out-of-order fields, incorrect part count).

### 7. Stateful Incremental HTTP Parser & Chunk Testing
- **Goal:** Update the parser to read and parse data incrementally, supporting arbitrary stream chunk sizes (down to 1 byte at a time) and handling buffered states.
- **Key Learning:**
  - Extended the `Request` struct with a state machine tracking `stateInitialized` and `stateDone` states.
  - Implemented `parse(data []byte) (int, error)` to handle state transitions and return consumed bytes.
  - Refactored `parseRequestLine` to search for `\r\n` and return consumed bytes, yielding `0, nil` when more data is needed.
  - Rewrote `RequestFromReader` to read incrementally into a dynamically growing circular-like buffer, processing and shifting parsed bytes in-place.
  - Created a `chunkReader` test utility to simulate stream packets of varying sizes (from 1 byte to the full request length) and verify parser reliability.

### 8. Integration: HTTP Request Line Listener
- **Goal:** Connect the TCP listener to the stateful parser and print parsed request lines to stdout.
- **Key Learning:**
  - Integrated the stateful parser `RequestFromReader` inside the TCP listener's connection-handling loop.
  - Formatted and printed parsed HTTP Request Line data (Method, RequestTarget, HTTP Version) on successful parsing.
  - Cleaned up the codebase by removing the temporary string-splitting logic (`getLinesChannel`) and correctly closing the TCP socket descriptors.

### 9. HTTP Headers Parser
- **Goal:** Implement parsing and validation rules for HTTP headers.
- **Key Learning:**
  - Defined a custom type `Headers map[string]string` for reusable headers lookup.
  - Built `Parse(data []byte)` to stream headers line-by-line using CRLF (`\r\n`) delimiters.
  - Enforced RFC 7230 formatting (no spaces in header keys, no spacing between keys and the colon separator, leading trailing value trim).
  - Added tests to verify correct parsing boundaries, spacing validation, and header termination handling.

### 10. Request Parser & Headers Integration
- **Goal:** Integrate the `headers` package into the stateful request parser and application server.
- **Key Learning:**
  - Extended the parser's states to include `requestStateParsingHeaders`.
  - Refactored `parse` into a loop executing `parseSingle` so that multiple header fields from a single buffer chunk can be parsed in-place.
  - Linked the parsed `Headers` map to the `Request` struct and lowercased keys automatically.
  - Handled client premature close scenarios (`io.EOF` checks when parser is not fully finished).
  - Wrote comprehensive unit tests verifying standard headers, duplicate header aggregation, casing, and premature header termination.
  - Updated the TCP listener server to print formatted HTTP Request Line and sorted Headers on successful client request.

### 11. Stateful Body Parsing & Content-Length Check
- **Goal:** Implement request body parsing based on the incoming `Content-Length` header.
- **Key Learning:**
  - Added `.Get(key)` lookup utility to `Headers` to support case-insensitive header queries.
  - Defined the `requestStateParsingBody` state and transitioned from header parsing to body parsing once CRLF delimiter marks headers end.
  - Parsed `Content-Length` to compute expected body payload bytes.
  - Dynamically read and appended payload chunks to the `Request.Body` byte slice, returning errors if the body overflows or ends prematurely (unexpected EOF).
  - Wrote robust tests to verify standard body payloads, empty bodies, no content-length bodies, and truncated body errors.

### 12. Basic HTTP Server & Connection Close Semantics
- **Goal:** Build a concurrent HTTP server that accepts TCP connections and writes responses.
- **Key Learning:**
  - Setup a concurrent HTTP server framework (`Serve`, `Close`, `listen`, `handle`) using `net.Listener` and Go routine workers.
  - Implemented graceful shutdown using an OS signal channel (`sigChan`) and `sync/atomic.Bool` to safely ignore socket accept errors upon shutdown.
  - Explored HTTP content termination semantics by removing `Content-Length`, observing that clients are forced to read until the TCP connection closes to determine payload boundaries.

### 13. HTTP Responses Construction
- **Goal:** Create a structured response package to construct and write HTTP status lines, canonical headers, and default response payloads.
- **Key Learning:**
  - Designed the `response` package containing a `StatusCode` enum mapping status codes (200, 400, 500) to standard HTTP reason phrases.
  - Implemented `WriteStatusLine(w io.Writer, statusCode StatusCode)` to write formatted status headers.
  - Built `GetDefaultHeaders(contentLen int)` and `WriteHeaders(w io.Writer, headers headers.Headers)` to output alphabet-sorted canonical HTTP headers terminated by CRLF.
  - Integrated `request.RequestFromReader` and `response` packages within the server's connection handler to parse requests and reply with default HTTP responses.

### 14. Custom Request Handlers & Structured Errors
- **Goal:** Support dynamic server logic via custom Request Handlers and structured HTTP error responses.
- **Key Learning:**
  - Defined the `Handler` function type matching `func(req *request.Request, w io.Writer) error` to write to a buffered stream.
  - Introduced the `HandlerError` struct mapping to standard HTTP error codes, implementing the `error` interface.
  - Added unified HTTP formatting for error writes via `(HandlerError).Write(w io.Writer)`.
  - Refactored `server.Serve` to accept a custom handler, invoking it concurrently and writing the formatted buffer payload on success.
  - Setup routing logic in main server execution to catch path variations and test custom 400/500 code branches.

### 15. HTML Responses & Stateful Response Writer
- **Goal:** Enable HTML payload support and enforce sequential response construction using a stateful writer.
- **Key Learning:**
  - Added `Set(key, value)` method to `headers.Headers` to support header overrides.
  - Created `response.Writer` which tracks write sequence (`writerStateStart` -> `writerStateStatusWritten` -> `writerStateHeadersWritten`).
  - Enforced correct order of operations in response sending via status, headers, and body sequence validation, raising errors on out-of-order calls.
  - Enabled direct streaming by passing `response.Writer` directly to `Handler`, giving handlers full header override and content type control (e.g. setting `Content-Type` to `text/html`).
  - Refactored server handle logic to prevent duplicate writes by checking `writer.HasStarted()` on failure.
  - Updated router in main package to return custom HTML pages for Status 200, 400, and 500 branches.

### 16. HTTP Proxy & Chunked Encoding Support
- **Goal:** Support chunked encoding responses and proxy incoming HTTP requests to an upstream server.
- **Key Learning:**
  - Implemented `WriteChunkedBody` and `WriteChunkedBodyDone` methods on `response.Writer` to write raw chunk payloads and complete the stream using hexadecimal length markers.
  - Added a proxy handler for `/httpbin/*` using `net/http` to fetch dynamic endpoints from httpbin.org.
  - Forwarded fetched chunks in real-time, removing `Content-Length` and specifying the `Transfer-Encoding: chunked` header.

### 17. HTTP Trailers & Content Verification
- **Goal:** Support HTTP chunked trailer encoding to send dynamically computed metadata (like checksums) at the end of the response body.
- **Key Learning:**
  - Implemented `WriteTrailers(h Headers)` to output key-value trailer pairs terminated by CRLF.
  - Adjusted `WriteChunkedBodyDone` to terminate body chunking with `0\r\n` without closing the chunked stream immediately, allowing subsequent trailer writes.
  - Announced the expected trailing fields by setting the `Trailer` header value beforehand.
  - Accumulated the streamed proxy response payload into a single buffer to dynamically calculate a SHA256 checksum and payload byte length.
  - Sent `X-Content-SHA256` and `X-Content-Length` headers inside the trailer segment at the end of the HTTP response.

### 18. Binary Payload Support (Video Streaming)
- **Goal:** Support serving raw binary assets (such as video files) to a client with correct Content-Type mapping.
- **Key Learning:**
  - Configured git to ignore large raw downloads using `.gitignore`.
  - Implemented a `/video` route handler reading local binary `vim.mp4` assets using `os.ReadFile`.
  - Transmitted the raw content with the matching `video/mp4` MIME type, demonstrating our server abstraction's capability of handling complex binary streams.

### 19. Production Mux Router & dynamic URL params matching
- **Goal:** Replace manual routing switches with a tree-structured route multiplexer supporting url parameters and wildcard filepath bindings.
- **Key Learning:**
  - Designed dynamic tree nodes supporting literal routes, colon variables (`:id`), and catch-all trailing parameters (`*filepath`).
  - Added request parameter storage to `Request` struct (`Request.Params`) to populate URL parameters dynamically on successful routing matches.
  - Decoupled server handlers out of the core network socket loop in `server.go`, using clean routing lookups and mapping standard 404 response cases.
  - Setup routing packages under `internal/router` with solid test validation covering static, dynamic, and method checking cases.

### 20. HTTP/1.1 Keep-Alive (Persistent Connections) & Connection Timeouts
- **Goal:** Enable connections persistence over TCP sockets, allowing sequential requests from the same socket with proper idle timeouts.
- **Key Learning:**
  - Added connection parsing loops in `server.go` to handle requests sequentially on the same open TCP socket.
  - Implemented 5-second connection idle timeouts using `net.Conn.SetReadDeadline` to prevent inactive socket leaks.
  - Added checks to immediately disconnect clients that request termination via `Connection: close`.
  - Created robust server-side integration tests validating Keep-Alive streaming and correct disconnect logic.

### 21. Concurrency Guarding & Zero-Allocation Parser Buffers
- **Goal:** Protect server resources against socket starvation and minimize parser memory churn under load.
- **Key Learning:**
  - Implemented channel-based semaphore limits to bound active handler worker routines to 1000 concurrent loops.
  - Setup a global `sync.Pool` to recycle request-line parser buffers, preventing memory re-allocations on consecutive incoming packets.
  - Designed robust integration tests checking that additional TCP dials correctly block when connection limits are reached.

### 22. Transport Layer Security (TLS/HTTPS) & Dev Certificates
- **Goal:** Add transport encryption (HTTPS) support with out-of-the-box self-signed ECDSA certificate generation.
- **Key Learning:**
  - Built `ServeTLS(port int, r *router.Router, certFile, keyFile string)` wrapping TCP listener connections inside secure `tls.Config`.
  - Programmed automated fallback generation of self-signed developers certificates dynamically in-memory using ECDSA P-256 keys, avoiding filesystem certificate boilerplate.
  - Wrote TLS integration tests using `tls.Dial` with `InsecureSkipVerify` configuration verifying end-to-end secure handshakes and HTTP request cycles.

### 23. Deployment Configuration & User Guide
- **Goal:** Create a production deployment pipeline and developer manual.
- **Key Learning:**
  - Created a multi-stage `Dockerfile` optimizing build size and isolating production runtimes using `alpine`.
  - Authored a `docker-compose.yml` local container orchestration file.
  - Compiled a detailed user manual (`documents/user_guide.md`) detailing routing updates, REST API extensions, Keep-Alive validation, and secure TLS handshake testing.

---

## Essential Commands Reference

### Running the Server with Output Duplication
```bash
go run main.go | tee /tmp/tcp.txt
```
* **What it does:** Starts the Go server and pipes stdout to `tee`. The `tee` command duplicates the output: it prints everything live to the console while simultaneously writing/saving it into `/tmp/tcp.txt` for tests to inspect.

### Simulating a Client Request (Testing)
```bash
printf "Do you have what it takes to be an engineer at TheStartup™?\r\n" | nc -w 1 127.0.0.1 42069
```
* **What it does:** Generates a string with a CRLF line ending (`\r\n`) and pipes it into netcat (`nc`). `nc` opens a TCP socket to the server on `127.0.0.1:42069`, sends the message, waits up to 1 second (`-w 1`), and closes the connection.
---
---
```mermaid
graph TD
        A[Start Server: net.Listen] --> B[Wait for connection: listner.Accept]
        B -->|Client Connects| C[Accept Connection: net.Conn]
        C --> D[Start Goroutine: getLinesChannel]
        D --> E[Read 8-byte chunk from TCP socket]
        E --> F{Any data?}
        F -->|Yes| G[Split by \n and send complete lines to ch]
        G --> H{Connection closed or Error?}
        F -->|No| H
        H -->|No| E
        H -->|Yes| I[Close Connection & Channel]
        C --> J[Main loop: Read lines from ch]
        J -->|For each line| K[fmt.Println]
        I -->|Channel Closed| L[Print connection closed]
        L --> B
```
---
---
### 1. Setting up the Listener ( net.Listen ):
  We start the server by binding it to port  :42069  using  net.Listen("tcp", ":42069") . This tells the operating system to route any incoming TCP traffic on that
  port directly to our program. We  defer listner.Close()  to release this port when the server shuts down.
### 2. The Infinite Accept Loop ( listner.Accept ):
  In  main() , we start a  for  loop that never ends. Inside,  listner.Accept()  blocks (pauses execution) until a client tries to connect. When someone connects, it
  returns a  net.Conn  object representing this live network pipe.
### 3. Decoupled Asynchronous Processing ( getLinesChannel ):
  Since  net.Conn  implements the  io.ReadCloser  interface, we can pass it directly to our channel function.
- getLinesChannel  spins up a Goroutine ( go func() ). This runs in the background concurrently, freeing the rest of the server to continue.
- The goroutine reads up to 8 bytes at a time, reconstructs the lines by splitting on  \n , and sends any finished line down the channel ( ch <- line ).
- When the client disconnects,  f.Read  returns a read error or  io.EOF . The loop breaks, running our deferred cleanups:  f.Close()  (closes the TCP network
   pipe) and  close(ch)  (notifies the consumer that no more lines are coming).
### 4. Consuming the Stream in  main :
  While the goroutine is reading the socket in the background, the main thread runs  for lines := range linesCh . This loop blocks and waits for lines to come out of
  the channel, printing each one immediately using  fmt.Println(lines) . Once the channel is closed, the loop exits, we print  "connection closed" , and the server
  loops back to wait for the next connection.
---
### How the Commands Work

#### 1. Piping and Duplicating output:

  go run main.go | tee /tmp/tcp.txt

  -  go run main.go : Compiles and runs your TCP server.
  -  |  (Pipe): Takes the standard output ( stdout ) of the Go server and redirects it as the input to the next command ( tee ).
  -  tee /tmp/tcp.txt : The  tee  command acts like a T-splitter in plumbing:
      1. It prints the incoming data directly to your terminal screen (so you can see it live).
      2. It writes/saves that exact same data into  /tmp/tcp.txt  (which is where the test suite checks for output).


#### 2. Sending a Client Message:

  printf "Do you have what it takes to be an engineer at TheStartup™?\r\n" | nc -w 1 127.0.0.1 42069

  -  printf "...\r\n" : Prints the message with a Carriage Return and Line Feed ( \r\n ), which is the standard line-ending format for internet protocols (including
  HTTP).
  -  |  (Pipe): Sends that text directly to netcat ( nc ).
  -  nc -w 1 127.0.0.1 42069 : Netcat ( nc ) is a networking utility:
      - It opens a TCP connection to the IP address  127.0.0.1  (localhost) on port  42069 .
      - It writes the piped message into the TCP connection.
      -  -w 1  tells netcat to wait at most 1 second for a response before timing out and closing the connection.
      - Closing the connection triggers the EOF on the server side, ending the line-reading goroutine.
### Listening to UDP Packets (Server Sim)
```bash
nc -u -l 42069
```
  * **What it does:** Starts netcat in UDP mode (`-u`) and listens (`-l`) on port `42069` for incoming UDP packets, logging them to the console as they arrive. Add
  `-k` (`nc -u -l -k 42069`) on some systems to keep netcat listening even after receiving the first packet.

### Running the UDP Client
```bash
go run ./cmd/udpsender
```
  * **What it does:** Runs the UDP sender client, prompting you with a `>` to input messages that are instantly sent over UDP.

---

### 24. Phase 1: HTTP/3 API Gateway & HLS Web Player Dashboard (`feature/http3-gateway`)
- **Goal:** Evolve custom Go HTTP infrastructure into a production-grade API Gateway supporting HTTP/3 (QUIC), HTTPS fallback, Token Bucket rate limiting, and an HTML5 HLS video player web dashboard.
- **Key Milestones Achieved:**
  - **Self-Signed TLS/QUIC Certificate Generator (`internal/cert/cert.go`):** Automated ECDSA P-256 TLS 1.3/QUIC certificate creation supporting ALPN protocol negotiation (`h3`, `h3-29`, `http/1.1`).
  - **Token Bucket Rate Limiting Middleware (`internal/ratelimit/ratelimit.go`):** Implemented in-memory Token Bucket rate limiter enforcing per-IP burst thresholds (`capacity: 20`, `refillRate: 10/s`) with non-blocking $O(1)$ timestamp tracking and automatic background cleanup.
  - **HTTP/3 (QUIC) & HTTPS Dual Engine (`cmd/gateway/main.go`):** Built API Gateway running `http3.Server` on UDP `:8443` alongside standard HTTPS server on TCP `:8080`. Injected `Alt-Svc: h3=":8443"; ma=86400` headers on all responses for seamless client protocol negotiation.
  - **Interactive HLS Web Player Dashboard (`cmd/gateway/static/index.html`):** Developed a sleek, dark-mode HLS video player dashboard equipped with adaptive quality selection, connection protocol telemetry, and rate limit status monitoring.
  - **Centralized Test Suite (`tests/`):** Reorganized all unit and integration test suites under the dedicated `tests/` directory (`tests/gateway/`, `tests/headers/`, `tests/ratelimit/`, `tests/request/`, `tests/router/`, `tests/server/`) using Testify (`github.com/stretchr/testify`), achieving 100% test pass rates across all packages.

---

### 25. Phase 2: Video Ingestion Microservice & Event Bus (`feature/upload-service`)
- **Goal:** Implement the REST video upload ingestion microservice running on port 8081 with zero-RAM-saturation disk streaming and async PubSub event emission.
- **Key Milestones Achieved:**
  - **Thread-Safe Event Bus (`internal/pubsub/pubsub.go`):** Implemented lightweight in-memory event broker supporting topic subscriptions and async event publishing (`video.upload.queued`).
  - **Streaming REST Ingestion (`cmd/upload_service/main.go`):** Built `POST /api/videos/upload` handling `multipart/form-data` uploads up to 500MB, streaming payload directly into `assets/raw/` to prevent memory bottlenecks.
  - **Upload Test Suite (`tests/upload/upload_test.go`):** Wrote unit & integration tests verifying HTTP multipart parsing, event publishing, and file creation.

---

### 26. Phase 3: Background Transcoding Worker & Storage Abstraction (`feature/transcoder-worker`)
- **Goal:** Implement the background transcoding worker running on port 8082, automated FFmpeg multi-bitrate HLS segmentation, poster thumbnail extraction, and media asset storage abstraction.
- **Key Milestones Achieved:**
  - **Storage Abstraction Layer (`internal/storage/storage.go`):** Created centralized storage manager handling path mappings and directory structures for `assets/raw/`, `assets/hls/{id}/`, and `assets/thumbnails/`.
  - **FFmpeg Transcoding Pipeline (`internal/ffmpeg/ffmpeg.go`):** Automated sub-process pipeline extracting 1sec poster thumbnails and generating 1080p, 720p, 480p HLS playlists (`index.m3u8` & `.ts` segments) plus master manifest (`master.m3u8`).
  - **Worker Service (`cmd/transcoder_worker/main.go`):** Built event-driven worker consuming `video.upload.queued` jobs and emitting `video.transcoded.success` events upon completion.
  - **Transcoder Test Suite (`tests/transcoder/transcoder_test.go`):** Built unit/integration tests verifying storage pathing, playlist manifest formatting, and worker event flows.

---

### 27. Phase 4: HLS Adaptive Streaming & Manifest Caching (`feature/hls-streaming`)
- **Goal:** Implement the REST HLS adaptive streaming microservice running on port 8083 with in-memory TTL manifest caching and HTTP Byte-Range seeking support.
- **Key Milestones Achieved:**
  - **In-Memory & Redis-Compatible Cache Manager (`internal/cache/cache.go`):** Thread-safe TTL cache manager caching hot `.m3u8` playlists to achieve low-latency manifest serving and zero-disk-IO manifest reads.
  - **HLS Streaming Service (`cmd/stream_service/main.go`):** REST service serving master playlists (`/stream/{id}/master.m3u8`), variant playlists (`/stream/{id}/{res}/index.m3u8`), and `.ts` media segments (`/stream/{id}/{res}/{segment}`) with HTTP Range header support (`206 Partial Content`) and CORS headers.
  - **Stream Test Suite (`tests/stream/stream_test.go`):** Built unit & integration tests verifying cache misses vs hits, HLS content types, CORS headers, and Range request chunk seeking.

---

### 28. Phase 5: Analytics Service, Database Persistence & Containerization (`feature/analytics-recommendations`)
- **Goal:** Implement the REST analytics and recommendation microservice running on port 8084, database persistence layer, Docker Compose multi-service orchestration, and final integration.
- **Key Milestones Achieved:**
  - **Database Persistence Store (`internal/db/db.go`):** Thread-safe datastore tracking user watch telemetry (`watch_progress`) and catalog metrics (`video_catalog`).
  - **Analytics Microservice (`cmd/analytics_service/main.go`):** REST service serving telemetry heartbeat ingestion (`POST /api/analytics/watch-progress`), video recommendations (`GET /api/recommendations`), and catalog queries (`GET /api/videos`).
  - **Docker Compose Stack (`docker-compose.yml`):** Configured multi-container stack orchestrating Gateway (8080/8443), Upload (8081), Transcoder (8082), Stream (8083), and Analytics (8084).
  - **Analytics Test Suite (`tests/analytics/analytics_test.go`):** Unit and integration tests verifying telemetry recording, completion percentage math, and recommendation rankings.
  - **Final Branch Integration:** All feature branches merged into `main` with 100% test coverage across 10 test packages.