# Areas of Improvements & Protocol Evolution

This document outlines structural optimizations for our custom Go HTTP server, followed by a comparison of the protocol enhancements introduced in HTTP/2 and HTTP/3.

---

## 🛠️ Areas of Server Improvements

### 1. Persistent Connections (`Keep-Alive`)
*   **Current State:** Every transaction sets `Connection: close` and closes the TCP connection after one request.
*   **Improvement:** Implement HTTP/1.1 persistent connections (`Connection: keep-alive`). Instead of closing the connection immediately:
    *   Read multiple requests sequentially off the same TCP stream.
    *   Setup a read deadline/timeout so inactive sockets are eventually closed.
    *   Allows pipelining of request/response sequences, bypassing TCP handshake overhead on every page load.

### 2. Zero-Allocation Parsing & Buffer Pooling
*   **Current State:** String conversions and allocations happen during header parsing and data buffering.
*   **Improvement:** Use Go's `sync.Pool` to reuse byte slices and buffer objects (like `bytes.Buffer`), minimizing garbage collection (GC) pauses. Keep headers as indices/offsets into the initial read buffer rather than creating new string allocations.

### 3. Dynamic HTTP Routing (Mux)
*   **Current State:** Basic prefix matching and static switch-cases in main server routing.
*   **Improvement:** Build a Trie-based multiplexer (similar to `http.ServeMux` or `httprouter`) that supports:
    *   Named route variables (e.g., `/users/:id`).
    *   Wildcards and regex matching.
    *   Route grouping by HTTP methods (GET, POST, DELETE, etc.).

### 4. Concurrency Guarding & Worker Pools
*   **Current State:** Sockets spin up fresh goroutines (`go s.handle(conn)`) boundlessly on every connection.
*   **Improvement:** Under high traffic, unbounded goroutines can cause memory exhaustion. Introduce a worker pool with a fixed task queue or use a semaphore/rate-limiter to bound simultaneous connections and requests.

### 5. Transport Layer Security (TLS/HTTPS)
*   **Current State:** Unencrypted HTTP communication.
*   **Improvement:** Wrap connections using `crypto/tls` (e.g., `tls.NewListener`) to support SSL/TLS handshake protocols and secure HTTPS routing.

---

## 🌐 Protocol Evolution: HTTP/2 & HTTP/3

As web applications expanded, the limitations of HTTP/1.1 (such as head-of-line blocking) prompted major updates.

| Feature | HTTP/1.1 | HTTP/2 | HTTP/3 |
| :--- | :--- | :--- | :--- |
| **Transport Layer** | TCP | TCP | UDP (via QUIC) |
| **Data Format** | Text-based (plain text) | Binary (framed protocol) | Binary (framed protocol) |
| **Connection Reuse** | Persistent Sockets (Sequential) | Multiplexed Streams | Multiplexed Streams |
| **Header Compression**| None (sent as raw text) | Yes (HPACK) | Yes (QPACK) |
| **Security** | Optional (HTTPS) | Optional (Mandated by browsers) | Mandated (Encrypted by default) |

### HTTP/2 Key Features
1.  **Binary Framing:** HTTP/2 splits communication into small binary frames (headers, data, etc.) rather than plain text lines. This makes parsing extremely fast, deterministic, and less prone to framing vulnerabilities.
2.  **Multiplexing:** Allows clients to send and receive multiple requests and responses concurrently over a **single TCP socket** without waiting for the previous transaction to finish. This solves the HTTP/1.1 Application-Level Head-of-Line Blocking.
3.  **HPACK Compression:** Compresses HTTP headers using static and dynamic tables, saving bandwidth by avoiding redundant headers (like User-Agent) on consecutive requests.
4.  **Server Push:** Enables servers to preemptively push assets (like CSS or JS files) to the client's cache before the client parses the HTML and asks for them.

### HTTP/3 Key Features
1.  **Built on QUIC over UDP:** HTTP/2 solved application-level blocking, but if a TCP packet is dropped, the entire connection halts (TCP Head-of-Line Blocking). HTTP/3 uses QUIC over UDP. Each HTTP stream is independent, so a packet drop on stream A does not affect stream B.
2.  **Zero-RTT Connection Setup:** QUIC combines the transport handshake (UDP) and the security handshake (TLS 1.3) into one step, allowing 0-RTT reconnects and drastically reducing load times.
3.  **Mandated Encryption:** TLS 1.3 encryption is baked directly into the QUIC transport layer. Portions of the packet headers themselves are encrypted, protecting metadata from snooping.
4.  **IP Mobility:** QUIC connections are identified by a 64-bit Connection ID rather than the IP-port 4-tuple. This means if you switch from Wi-Fi to cellular data, your active downloads continue uninterrupted!
