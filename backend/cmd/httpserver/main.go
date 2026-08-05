package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"httpfromtcp/internal/headers"
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"httpfromtcp/internal/router"
	"httpfromtcp/internal/server"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
)

const port = 42069

func determineConnection(req *request.Request, h headers.Headers) {
	if strings.ToLower(req.Headers.Get("Connection")) == "close" {
		h.Set("Connection", "close")
	} else {
		h.Set("Connection", "keep-alive")
	}
}

func main() {
	r := router.NewRouter()

	// Video Route
	r.GET("/video", func(req *request.Request, w *response.Writer) error {
		body, err := os.ReadFile("assets/vim.mp4")
		if err != nil {
			return server.HandlerError{
				StatusCode: response.StatusInternalServerError,
				Message:    "Failed to load video file\n",
			}
		}
		if err := w.WriteStatusLine(response.StatusOk); err != nil {
			return err
		}
		h := response.GetDefaultHeader(len(body))
		determineConnection(req, h)
		h.Set("Content-Type", "video/mp4")
		if err := w.WriteHeaders(h); err != nil {
			return err
		}
		if _, err := w.WriteBody(body); err != nil {
			return err
		}
		return nil
	})

	// Httpbin Proxy Route
	r.GET("/httpbin/*filepath", func(req *request.Request, w *response.Writer) error {
		path := req.Params["filepath"]
		url := "https://httpbin.org" + path

		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		statusCode := response.StatusCode(resp.StatusCode)
		if err := w.WriteStatusLine(statusCode); err != nil {
			return err
		}

		h := response.GetDefaultHeader(0)
		delete(h, "content-length")
		determineConnection(req, h)
		h.Set("Transfer-Encoding", "chunked")
		h.Set("Trailer", "X-Content-SHA256, X-Content-Length")
		contentType := resp.Header.Get("Content-Type")
		if contentType != "" {
			h.Set("Content-Type", contentType)
		}
		if err := w.WriteHeaders(h); err != nil {
			return err
		}

		var fullBody []byte
		buf := make([]byte, 1024)
		for {
			n, err := resp.Body.Read(buf)
			if n > 0 {
				log.Printf("Read %d bytes from proxy\n", n)
				fullBody = append(fullBody, buf[:n]...)
				if _, writeErr := w.WriteChunkedBody(buf[:n]); writeErr != nil {
					return writeErr
				}
			}
			if err != nil {
				if errors.Is(err, io.EOF) {
					break
				}
				return err
			}
		}

		if _, err := w.WriteChunkedBodyDone(); err != nil {
			return err
		}

		hash := sha256.Sum256(fullBody)
		hashHex := fmt.Sprintf("%x", hash)

		trailerHeaders := response.GetDefaultHeader(0)
		delete(trailerHeaders, "connection")
		delete(trailerHeaders, "content-type")
		trailerHeaders.Set("X-Content-SHA256", hashHex)
		trailerHeaders.Set("X-Content-Length", strconv.Itoa(len(fullBody)))

		if err := w.WriteTrailers(trailerHeaders); err != nil {
			return err
		}

		return nil
	})

	// /yourproblem Route
	r.GET("/yourproblem", func(req *request.Request, w *response.Writer) error {
		body := []byte(`<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`)
		if err := w.WriteStatusLine(response.StatusBadRequest); err != nil {
			return err
		}
		h := response.GetDefaultHeader(len(body))
		determineConnection(req, h)
		h.Set("Content-Type", "text/html")
		if err := w.WriteHeaders(h); err != nil {
			return err
		}
		if _, err := w.WriteBody(body); err != nil {
			return err
		}
		return server.HandlerError{
			StatusCode: response.StatusBadRequest,
			Message:    string(body),
		}
	})

	// /myproblem Route
	r.GET("/myproblem", func(req *request.Request, w *response.Writer) error {
		body := []byte(`<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`)
		if err := w.WriteStatusLine(response.StatusInternalServerError); err != nil {
			return err
		}
		h := response.GetDefaultHeader(len(body))
		determineConnection(req, h)
		h.Set("Content-Type", "text/html")
		if err := w.WriteHeaders(h); err != nil {
			return err
		}
		if _, err := w.WriteBody(body); err != nil {
			return err
		}
		return server.HandlerError{
			StatusCode: response.StatusInternalServerError,
			Message:    string(body),
		}
	})

	// Default Route
	r.GET("/", func(req *request.Request, w *response.Writer) error {
		body := []byte(`<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>`)
		if err := w.WriteStatusLine(response.StatusOk); err != nil {
			return err
		}
		h := response.GetDefaultHeader(len(body))
		determineConnection(req, h)
		h.Set("Content-Type", "text/html")
		if err := w.WriteHeaders(h); err != nil {
			return err
		}
		if _, err := w.WriteBody(body); err != nil {
			return err
		}
		return nil
	})

	srv, err := server.Serve(port, r)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}

	defer srv.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
