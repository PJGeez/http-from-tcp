package server

import (
	"fmt"
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"log"
	"net"
	"sync/atomic"
)

type Server struct {
	listener net.Listener
	isClosed atomic.Bool
}


func Serve(port int) (*Server, error) {
	addr := fmt.Sprintf(":%d", port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}

	s := &Server{
		listener: listener,
	}

	go s.listen()

	return s, nil
}


func (s *Server) Close() error {
	s.isClosed.Store(true)
	return s.listener.Close()
}


func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.isClosed.Load() {
				break
			}
			log.Printf("Accept error: %v", err)
			continue
		}

		go s.handle(conn)
	}
}


func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	// Read and parse the incoming request, ignoring parsing errors for this step
	_, _ = request.RequestFromReader(conn)

	// Write HTTP Status Line
	if err := response.WriteStatusLine(conn, response.StatusOk); err != nil {
		log.Printf("Error writing status line: %v", err)
		return
	}

	// Write Default Headers (with 0 Content-Length)
	defaultHeaders := response.GetDefaultHeader(0)
	if err := response.WriteHeaders(conn, defaultHeaders); err != nil {
		log.Printf("Error writing headers: %v", err)
		return
	}
}
