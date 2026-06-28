# HTTP Server User Guide & Manual

This guide explains the capabilities, utility, configuration, and extensibility of our custom HTTP/1.1 Web Server.

---

## 🌟 Perks and Core Utility

### Why is this server useful?
1.  **Zero-Configuration SSL/TLS (HTTPS):** Out-of-the-box development encryption. The server dynamically generates ECDSA cryptography keys in-memory on startup if no external certificate keys are configured. You get encrypted connections instantly without having to run OpenSSL or manage `.pem` files.
2.  **Resource Bounding (Scale Safety):** Equipped with a concurrency semaphore limited to `1000` simultaneous active connections. If traffic spikes or a malicious client attempts a denial-of-service, the server gracefully queues or backpressures connections instead of running out of system memory and crashing.
3.  **Low Memory Footprint (Pooled Buffers):** Uses `sync.Pool` to recycle request buffers. The server handles thousands of requests by reusing memory slices rather than spawning new memory allocations, minimizing Go Garbage Collector overhead.
4.  **Content-Type Agnostic:** Fully supports serving text (HTML, plain text), binary media (Images, Videos), and structured payloads (JSON, XML).
5.  **Dynamic Reverse Proxy Routing:** Features custom dynamic path routing (wildcards like `*filepath` and dynamic parameters like `:id`). It can act as a reverse proxy, fetching stream segments from upstream servers and piping them to the client chunk-by-chunk.

---

## 🛠️ Usage Manual

### 1. Running the Server

#### A. Running with Go locally
```bash
go run ./cmd/httpserver
```

#### B. Running with Docker Container
To build and run the containerized production stack:
```bash
docker compose up --build
```
This starts the application server isolated inside a container, forwarding container port `42069` to host port `42069`.

---

### 2. Available Routes & How to Use Them

| HTTP Method | Route | Description | Content-Type | How to Test |
| :--- | :--- | :--- | :--- | :--- |
| **GET** | `/` | Default index landing page. | `text/html` | Open `http://localhost:42069/` in a browser. |
| **GET** | `/video` | Streams raw binary `vim.mp4` video. | `video/mp4` | Open `http://localhost:42069/video` in a browser. |
| **GET** | `/httpbin/*filepath` | Proxies and streams content from httpbin. | `text/plain` | `curl localhost:42069/httpbin/stream/10` |
| **GET** | `/yourproblem` | Demonstrates client-error routing (400). | `text/html` | `curl -i localhost:42069/yourproblem` |
| **GET** | `/myproblem` | Demonstrates server-error routing (500). | `text/html` | `curl -i localhost:42069/myproblem` |

---

### 3. How to Extend: Registering Your Own Routes
The server uses a Trie Router. You can easily register new routes for images, API JSON data, or assets inside `cmd/httpserver/main.go`.

#### A. Serving an Image (Image Server)
To serve an image file `assets/logo.png`:
```go
r.GET("/logo", func(req *request.Request, w *response.Writer) error {
	body, err := os.ReadFile("assets/logo.png")
	if err != nil {
		return server.HandlerError{
			StatusCode: response.StatusInternalServerError,
			Message:    "Failed to load logo\n",
		}
	}
	if err := w.WriteStatusLine(response.StatusOk); err != nil {
		return err
	}
	h := response.GetDefaultHeader(len(body))
	determineConnection(req, h)
	h.Set("Content-Type", "image/png")
	if err := w.WriteHeaders(h); err != nil {
		return err
	}
	_, err = w.WriteBody(body)
	return err
})
```

#### B. Serving JSON Messages (REST API Server)
To respond with a JSON API payload:
```go
r.GET("/api/status", func(req *request.Request, w *response.Writer) error {
	jsonBody := []byte(`{"status": "healthy", "uptime": "100%"}`)
	if err := w.WriteStatusLine(response.StatusOk); err != nil {
		return err
	}
	h := response.GetDefaultHeader(len(jsonBody))
	determineConnection(req, h)
	h.Set("Content-Type", "application/json")
	if err := w.WriteHeaders(h); err != nil {
		return err
	}
	_, err := w.WriteBody(jsonBody)
	return err
})
```

#### C. Reading Dynamic Path Variables
If you register a route like `r.GET("/users/:id", handler)`, you can fetch the `:id` parameter inside the handler using `req.Params`:
```go
r.GET("/users/:id", func(req *request.Request, w *response.Writer) error {
	userID := req.Params["id"]
	body := []byte("User Profile for ID: " + userID + "\n")
	
	if err := w.WriteStatusLine(response.StatusOk); err != nil {
		return err
	}
	h := response.GetDefaultHeader(len(body))
	determineConnection(req, h)
	if err := w.WriteHeaders(h); err != nil {
		return err
	}
	_, err := w.WriteBody(body)
	return err
})
```

---

## 🔍 Network Testing & Diagnostics

### A. Testing HTTP/1.1 Keep-Alive (Socket Persistence)
You can verify the socket remains open by executing multiple sequential requests in a single Netcat session:
```bash
# Type req1, press enter, wait, then type req2:
nc localhost 42069
GET / HTTP/1.1
Host: localhost

GET /video HTTP/1.1
Host: localhost
Connection: close

```

### B. Testing Secure TLS/HTTPS
If you run `ServeTLS` instead of `Serve`, use `curl` with `-k` (or `--insecure`) to query the HTTPS server since the developer certificate is self-signed:
```bash
curl -k https://localhost:42069/
```
