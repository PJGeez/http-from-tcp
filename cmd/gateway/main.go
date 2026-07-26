package main

import (
	"fmt"
	"httpfromtcp/internal/cert"
	"httpfromtcp/internal/ratelimit"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"github.com/quic-go/quic-go/http3"

)

const (
	tcpPort = ":8080"
	h3Port  = ":8443"
)

func altSvcMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Alt-Svc", `h3=":8443"; ma=86400`)
			next.ServeHTTP(w, r)
		},
	)
}

func main() {
	certPath := filepath.Join("config", "certs", "server.crt")
	keyPath := filepath.Join("config", "certs", "server.key")

	tlsConfig, err := cert.GenerateSelfSignedCert(certPath, keyPath)
	if err != nil {
		log.Fatalf("Failed to generate or load TLS certificates: %v", err)
	}

	//setting up the http request router
	mux := http.NewServeMux()

	//some dashboard bro i dont know that much frontend its generated
	staticDir := filepath.Join("cmd", "gateway", "static")
	fileServer := http.FileServer(http.Dir(staticDir))
	mux.Handle("/", fileServer)

	//health and telemetry status route
	mux.HandleFunc("/api/gateway/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","proto":"%s","http3_port":8443,"https_port":8080}`, r.Proto)
	})

	//ratelimiter middleware (10 requests at the capacity of 20)
	limiter := ratelimit.NewRateLimiter(10, 20)
	handler := limiter.Middleware(altSvcMiddleware(mux))

	//initialize http3/QUIC(UDP) server
	h3Server := &http3.Server{
		Addr:      h3Port,
		Handler:   handler,
		TLSConfig: tlsConfig,
	}

	//initialize https/TCP server
	tcpServer := &http.Server{
		Addr:      tcpPort,
		Handler:   handler,
		TLSConfig: tlsConfig,
	}

	//http3 server in the backgroiund go routine
	go func() {
		log.Printf("Starting HTTP/3 (QUIC) API Gateway on UDP %s\n", h3Port)
		if err := h3Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP/3 server error: %v\n", err)
		}
	}()

	//http server in the backgground go routine
	go func() {
		log.Printf("Starting HTTPS Fallback Gateway on TCP https://localhost%s\n", tcpPort)
		//if err := tcpServer.ListenAndServeTLS("", ""); err != nil && err != http.ErrServerClosed {
		if err := tcpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTPS server error: %v\n", err)
		}
	}()

	//gracefull shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down API Gateway servers...")
	_ = tcpServer.Close()
	_ = h3Server.Close()
	log.Println("API Gateway stopped cleanly.")
}
