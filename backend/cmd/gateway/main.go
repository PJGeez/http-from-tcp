package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"httpfromtcp/internal/auth"
	"httpfromtcp/internal/cert"
	"httpfromtcp/internal/metrics"
	"httpfromtcp/internal/ratelimit"

	"github.com/quic-go/quic-go/http3"
)

const (
	tcpPort = ":8080"
	h3Port  = ":8443"
)

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func proxyHandler(targetURL string) http.HandlerFunc {
	target, err := url.Parse(targetURL)
	if err != nil {
		log.Fatalf("Invalid proxy target URL %s: %v", targetURL, err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	return func(w http.ResponseWriter, r *http.Request) {
		r.Host = target.Host
		proxy.ServeHTTP(w, r)
	}
}

func altSvcMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Alt-Svc", `h3=":8443"; ma=86400`)
		next.ServeHTTP(w, r)
	})
}

func main() {
	authenticator, err := auth.NewValidator(os.Getenv("AUTH_JWT_SECRET"))
	if err != nil {
		log.Fatalf("Authentication configuration error: %v", err)
	}
	certPath := filepath.Join("config", "certs", "server.crt")
	keyPath := filepath.Join("config", "certs", "server.key")

	tlsConfig, err := cert.GenerateSelfSignedCert(certPath, keyPath)
	if err != nil {
		log.Fatalf("Failed to generate TLS certs: %v", err)
	}

	mux := http.NewServeMux()

	// Microservice Proxy Targets
	uploadURL := getEnv("UPLOAD_SERVICE_URL", "http://localhost:8081")
	streamURL := getEnv("STREAM_SERVICE_URL", "http://localhost:8083")
	analyticsURL := getEnv("ANALYTICS_SERVICE_URL", "http://localhost:8084")

	// 1. Reverse Proxies (Unified on Port 8000 / 8080)
	mux.Handle("/api/videos/upload", authenticator.RequireRoles("admin", "creator")(proxyHandler(uploadURL)))
	mux.Handle("/stream/", authenticator.RequireRoles("admin", "creator", "viewer")(proxyHandler(streamURL)))
	mux.Handle("/api/analytics/", authenticator.RequireRoles("admin", "creator", "viewer")(proxyHandler(analyticsURL)))
	mux.Handle("/api/recommendations", authenticator.RequireRoles("admin", "creator", "viewer")(proxyHandler(analyticsURL)))
	mux.Handle("/api/videos", authenticator.RequireRoles("admin", "creator", "viewer")(proxyHandler(analyticsURL)))
	mux.Handle("/api/videos/", authenticator.RequireRoles("admin", "creator", "viewer")(proxyHandler(analyticsURL)))

	// 2. Default Sample Asset Routes
	mux.HandleFunc("/assets/", func(w http.ResponseWriter, r *http.Request) {
		relPath := filepath.Clean(r.URL.Path)
		http.ServeFile(w, r, relPath[1:])
	})

	// 3. Swagger OpenAPI 3.0 Documentation & Interactive UI
	mux.HandleFunc("/swagger.yaml", func(w http.ResponseWriter, r *http.Request) {
		swaggerPath := filepath.Join("api", "swagger.yaml")
		if _, err := os.Stat(swaggerPath); os.IsNotExist(err) {
			swaggerPath = filepath.Join("..", "backend", "api", "swagger.yaml")
		}
		http.ServeFile(w, r, swaggerPath)
	})

	mux.HandleFunc("/swagger/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!DOCTYPE html>
<html>
<head>
  <title>StreamPulse API Documentation (Swagger)</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@4.15.5/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@4.15.5/swagger-ui-bundle.js"></script>
  <script>
    SwaggerUIBundle({
      url: '/swagger.yaml',
      dom_id: '#swagger-ui',
    });
  </script>
</body>
</html>`))
	})

	// 4. Serve React TypeScript Production Frontend (frontend/dist)
	staticDir := filepath.Join("..", "frontend", "dist")
	if _, err := os.Stat(staticDir); os.IsNotExist(err) {
		staticDir = filepath.Join("frontend", "dist")
	}
	if _, err := os.Stat(staticDir); os.IsNotExist(err) {
		staticDir = "frontend"
	}
	fileServer := http.FileServer(http.Dir(staticDir))
	mux.Handle("/", fileServer)

	// 5. Prometheus Metrics Exporter & Health Check
	mux.HandleFunc("/metrics", metrics.DefaultStore.PrometheusHandler("gateway"))
	mux.HandleFunc("/api/gateway/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","proto":"%s","http3_port":8443,"http_port":8080}`, r.Proto)
	})

	// Rate Limiting & Metrics Middleware
	limiter := ratelimit.NewRateLimiter(20, 40)
	handler := metrics.Middleware("gateway", limiter.Middleware(altSvcMiddleware(mux)))

	// HTTP/3 (UDP 8443) Server
	h3Server := &http3.Server{
		Addr:      h3Port,
		Handler:   handler,
		TLSConfig: tlsConfig,
	}

	// HTTP (TCP 8080 -> mapped to 8000) Server
	tcpServer := &http.Server{
		Addr:    tcpPort,
		Handler: handler,
	}

	go func() {
		log.Printf("🚀 Starting HTTP/3 (QUIC) API Gateway on UDP %s\n", h3Port)
		_ = h3Server.ListenAndServe()
	}()

	go func() {
		log.Printf("🌐 Starting Unified HTTP API Gateway on TCP http://localhost%s (Mapped to 8000)\n", tcpPort)
		_ = tcpServer.ListenAndServe()
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down API Gateway...")
	_ = tcpServer.Close()
	_ = h3Server.Close()
}
