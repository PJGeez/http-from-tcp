package main

import (
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/server"
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"
)

const port = 42069

func main() {
	handler := func(req *request.Request, w io.Writer) error {
		switch req.RequestLine.RequestTarget {
		case "/yourproblem":
			return server.HandlerError{
				StatusCode: 400,
				Message:    "Your problem is not my problem\n",
			}
		case "/myproblem":
			return server.HandlerError{
				StatusCode: 500,
				Message:    "Woopsie, my bad\n",
			}
		default:
			_, err := w.Write([]byte("All good, frfr\n"))
			return err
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