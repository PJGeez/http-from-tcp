package server

import (
	"errors"
	"fmt"
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"io"
	"log"
	"net"
	"sync/atomic"
)

type Server struct {
	listener net.Listener
	isClosed atomic.Bool
	handler	Handler
}

type HandlerError struct {
	StatusCode	response.StatusCode
	Message		string
}


func (e HandlerError) Error() string {
	return e.Message
}


func (e HandlerError) Write(w io.Writer) error {
	if err := response.WriteStatusLine(w, e.StatusCode); err != nil {
		return err
	}
	defaultHeaders := response.GetDefaultHeader(len(e.Message))

	if err := response.WriteHeaders(w, defaultHeaders); err != nil {
		return err
	}
	_, err := w.Write([]byte(e.Message))
	return err
}


type Handler func(req *request.Request, w *response.Writer) error


func Serve(port int, handler Handler) (*Server, error) {
	addr := fmt.Sprintf(":%d", port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}

	s := &Server{
		listener: listener,
		handler: handler,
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

	req, err := request.RequestFromReader(conn)
	if err != nil {
		errVal := HandlerError {
			StatusCode: response.StatusBadRequest,
			Message: "Bad Request\n",
		}

		_ = errVal.Write(conn)

		return
	}

	writer := response.NewWriter(conn)
	handlerErr := s.handler(req, writer)

	if handlerErr != nil {
		if !writer.HasStarted() {
			var hErr HandlerError

			if errors.As(handlerErr, &hErr) {
				_ = hErr.Write(conn)
			} else {
				internalErr := HandlerError {
					StatusCode: response.StatusInternalServerError,
					Message: handlerErr.Error(),
				}
				_ = internalErr.Write(conn)
			}
		}
		return
	}
}
