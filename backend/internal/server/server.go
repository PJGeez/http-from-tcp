package server

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"fmt"
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"httpfromtcp/internal/router"
	"io"
	"log"
	"math/big"
	"net"
	"strings"
	"sync/atomic"
	"time"
)

type Server struct {
	listener net.Listener
	isClosed atomic.Bool
	router   *router.Router
	sem      chan struct{} // semaphore channel to bound concurrent connections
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


func Serve(port int, r *router.Router) (*Server, error) {
	addr := fmt.Sprintf(":%d", port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}

	s := &Server{
		listener: listener,
		router:   r,
		sem:      make(chan struct{}, 1000), // Bound concurrent handler routines to 1000
	}

	go s.listen()

	return s, nil
}

func ServeTLS(port int, r *router.Router, certFile, keyFile string) (*Server, error) {
	var cert tls.Certificate
	var err error
	if certFile != "" && keyFile != "" {
		cert, err = tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			return nil, err
		}
	} else {
		cert, err = generateSelfSignedCert()
		if err != nil {
			return nil, err
		}
	}

	config := &tls.Config{Certificates: []tls.Certificate{cert}}
	addr := fmt.Sprintf(":%d", port)
	listener, err := tls.Listen("tcp", addr, config)
	if err != nil {
		return nil, err
	}

	s := &Server{
		listener: listener,
		router:   r,
		sem:      make(chan struct{}, 1000),
	}

	go s.listen()

	return s, nil
}

func generateSelfSignedCert() (tls.Certificate, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}

	notBefore := time.Now()
	notAfter := notBefore.Add(365 * 24 * time.Hour)

	serialNumberLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialNumberLimit)
	if err != nil {
		return tls.Certificate{}, err
	}

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"Dev Server"},
		},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		return tls.Certificate{}, err
	}

	return tls.Certificate{
		Certificate: [][]byte{derBytes},
		PrivateKey:  priv,
	}, nil
}


func (s *Server) Close() error {
	s.isClosed.Store(true)
	return s.listener.Close()
}

func (s *Server) Addr() net.Addr {
	return s.listener.Addr()
}

func (s *Server) SetSemaphoreChannel(ch chan struct{}) {
	s.sem = ch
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

		// Acquire slot. Blocks if concurrency limit is reached.
		s.sem <- struct{}{}

		go func(c net.Conn) {
			defer func() { <-s.sem }() // Release slot
			s.handle(c)
		}(conn)
	}
}


func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	for {
		// Set read deadline to close idle persistent connections
		if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
			log.Printf("Error setting read deadline: %v", err)
			break
		}

		req, err := request.RequestFromReader(conn)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			var netErr net.Error
			if errors.As(err, &netErr) && netErr.Timeout() {
				break // Connection timed out waiting for the next request
			}

			errVal := HandlerError {
				StatusCode: response.StatusBadRequest,
				Message: "Bad Request\n",
			}
			_ = errVal.Write(conn)
			break
		}

		// Clear read deadline during request processing
		if err := conn.SetReadDeadline(time.Time{}); err != nil {
			log.Printf("Error clearing read deadline: %v", err)
			break
		}

		writer := response.NewWriter(conn)
		handler, params := s.router.Match(req.RequestLine.Method, req.RequestLine.RequestTarget)
		if handler == nil {
			errVal := HandlerError {
				StatusCode: 404,
				Message: "Not Found\n",
			}
			_ = errVal.Write(conn)
			break
		}

		req.Params = params

		handlerErr := handler(req, writer)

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
			break
		}

		// Close connection if the client requested it
		connectionHeader := req.Headers.Get("Connection")
		if strings.ToLower(connectionHeader) == "close" {
			break
		}
	}
}
