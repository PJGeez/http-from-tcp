# HTTP From TCP (Custom HTTP/1.1 Server in Go)

Welcome to **HTTP From TCP**, a custom HTTP/1.1 web server implemented entirely from the raw TCP socket level up in Go. This repository was built step-by-step to explore network protocols, stateful stream parsing, chunked encoding, and concurrent server design.

---

## 🚀 Key Features

*   **Raw TCP Socket Listener:** Built using Go's standard library `net.Listen` and `listner.Accept()` to handle incoming client connections.
*   **Stateful Request Parser:** Implemented an incremental parser that reads bytes chunk-by-chunk using small, stateful buffers. It sequentially processes:
    1.  **HTTP Request Line:** Validates standard formats, capitalization of methods, and protocol targets.
    2.  **HTTP Headers:** Validates RFC 7230 guidelines, lowercases keys, and combines duplicate keys.
    3.  **HTTP Body:** Validates size matching using the `Content-Length` header and handles unexpected EOF conditions.
*   **Real-time HTTP Proxying:** Routes requests matching `/httpbin/*` to `httpbin.org` and streams responses dynamically back to the client.
*   **Chunked Transfer Encoding:** Sends dynamically-sized chunks prefixed by hexadecimal markers and completed by trailing empty chunks (`0\r\n`).
*   **HTTP Trailer Headers:** Announces, computes, and appends `X-Content-SHA256` checksums and `X-Content-Length` metadata after the zero chunk.
*   **Media Streaming:** Serves raw binary assets (such as MP4 video) using proper content types.
*   **Structured Routing & Custom Handlers:** Supports registering custom handlers mapping request lines to custom statuses, content, and errors.
*   **Graceful Shutdown:** Intercepts OS signals (`SIGINT`, `SIGTERM`) to release TCP ports and shutdown worker routines safely.
*   **Connectionless UDP Sender:** Built a concurrent UDP client to compare and observe loopback protocol behaviors.

---

## 📂 Project Architecture

```text
httpfromtcp/
├── cmd/
│   ├── httpserver/         # Main entry point for the HTTP web server
│   │   └── main.go
│   ├── tcplistener/        # Basic raw TCP listener playground
│   │   └── main.go
│   └── udpsender/          # UDP client CLI simulator
│       └── main.go
├── internal/
│   ├── headers/            # Custom case-insensitive header mapping rules
│   │   ├── headers.go
│   │   └── headers_test.go
│   ├── request/            # Stateful chunk-by-chunk HTTP request parser
│   │   ├── request.go
│   │   └── request_test.go
│   ├── response/           # Stateful HTTP status, headers, and trailer writer
│   │   └── response.go
│   └── server/             # Server socket loop, handler logic, and error models
│       └── server.go
├── documents/              # Project design logs and future roadmaps
│   ├── improvements.md     # Analysis of HTTP/2, HTTP/3, and optimization areas
│   ├── streaming_plan.md   # Feature branch roadmap for video streaming
│   └── progress.md         # Step-by-step milestone log
└── README.md
```

---

## 🛠️ Getting Started

### Prerequisites
*   Go (version 1.24+ recommended)
*   Netcat (`nc`) for low-level connection debugging

### Running the Server
To run the server locally:
```bash
go run ./cmd/httpserver
```

### Simulating Requests
*   **Standard GET Request:**
    ```bash
    curl -i http://localhost:42069/
    ```
*   **Error Routing (/yourproblem):**
    ```bash
    curl -i http://localhost:42069/yourproblem
    ```
*   **Streaming Video (/video):**
    ```bash
    curl -i http://localhost:42069/video
    ```
*   **Proxied HTTP Chunks with Trailers (/httpbin):**
    To inspect raw headers and hex chunk markers, pipe netcat:
    ```bash
    echo -e "GET /httpbin/html HTTP/1.1\r\nHost: localhost:42069\r\nConnection: close\r\n\r\n" | nc localhost 42069
    ```
