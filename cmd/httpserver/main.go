package main

import (
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"httpfromtcp/internal/server"
	"log"
	"os"
	"os/signal"
	"syscall"
)

const port = 42069

func main() {
	handler := func(req *request.Request, w *response.Writer) error {
		switch req.RequestLine.RequestTarget {
		case "/yourproblem":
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

		case "/myproblem":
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

		default:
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
			h.Set("Content-Type", "text/html")
			if err := w.WriteHeaders(h); err != nil {
				return err
			}
			if _, err := w.WriteBody(body); err != nil {
				return err
			}
			return nil
		}
	}

	srv, err := server.Serve(port, handler)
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