package server_test

import (
	"crypto/tls"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"httpfromtcp/internal/router"
	"httpfromtcp/internal/server"
)

func TestServerKeepAlive(t *testing.T) {
	r := router.NewRouter()
	r.GET("/ping", func(req *request.Request, w *response.Writer) error {
		if err := w.WriteStatusLine(response.StatusOk); err != nil {
			return err
		}
		h := response.GetDefaultHeader(4)
		h.Set("Connection", "keep-alive")
		if err := w.WriteHeaders(h); err != nil {
			return err
		}
		_, err := w.WriteBody([]byte("pong"))
		return err
	})

	srv, err := server.Serve(0, r)
	if err != nil {
		t.Fatalf("failed to start server: %v", err)
	}
	defer srv.Close()

	addr := srv.Addr().String()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("failed to dial server: %v", err)
	}
	defer conn.Close()

	readResponse := func(c net.Conn) (string, error) {
		_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
		var res []byte
		buf := make([]byte, 512)
		for {
			n, err := c.Read(buf)
			if n > 0 {
				res = append(res, buf[:n]...)
				if strings.Contains(string(res), "pong") {
					break
				}
			}
			if err != nil {
				return string(res), err
			}
		}
		return string(res), nil
	}

	req1 := "GET /ping HTTP/1.1\r\nHost: localhost\r\nConnection: keep-alive\r\n\r\n"
	if _, err := conn.Write([]byte(req1)); err != nil {
		t.Fatalf("failed to send first request: %v", err)
	}

	res1, err := readResponse(conn)
	if err != nil {
		t.Fatalf("failed to read first response: %v", err)
	}
	if !strings.Contains(res1, "HTTP/1.1 200 OK") || !strings.Contains(res1, "pong") {
		t.Fatalf("unexpected first response: %s", res1)
	}

	req2 := "GET /ping HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n"
	if _, err := conn.Write([]byte(req2)); err != nil {
		t.Fatalf("failed to send second request: %v", err)
	}

	res2, err := readResponse(conn)
	if err != nil {
		t.Fatalf("failed to read second response: %v", err)
	}
	if !strings.Contains(res2, "HTTP/1.1 200 OK") || !strings.Contains(res2, "pong") {
		t.Fatalf("unexpected second response: %s", res2)
	}

	_ = conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	buf := make([]byte, 1024)
	_, err = conn.Read(buf)
	if err == nil {
		t.Fatal("expected connection to be closed by server")
	}
}

func TestServerConcurrencyLimit(t *testing.T) {
	r := router.NewRouter()
	r.GET("/ping", func(req *request.Request, w *response.Writer) error {
		if err := w.WriteStatusLine(response.StatusOk); err != nil {
			return err
		}
		h := response.GetDefaultHeader(4)
		if err := w.WriteHeaders(h); err != nil {
			return err
		}
		_, err := w.WriteBody([]byte("pong"))
		return err
	})

	srv, err := server.Serve(0, r)
	if err != nil {
		t.Fatalf("failed to start server: %v", err)
	}
	defer srv.Close()

	srv.SetSemaphoreChannel(make(chan struct{}, 1))

	addr := srv.Addr().String()

	conn1, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("failed to dial connection 1: %v", err)
	}
	defer conn1.Close()

	conn2, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("failed to dial connection 2: %v", err)
	}
	defer conn2.Close()

	req := "GET /ping HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n"
	if _, err := conn2.Write([]byte(req)); err != nil {
		t.Fatalf("failed to write to connection 2: %v", err)
	}

	_ = conn2.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	buf := make([]byte, 512)
	_, err = conn2.Read(buf)
	if err == nil {
		t.Fatal("expected connection 2 to block because of concurrency limit")
	}
	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() {
		t.Fatalf("expected timeout error on connection 2, got %v", err)
	}

	conn1.Close()

	_ = conn2.SetReadDeadline(time.Now().Add(2 * time.Second))
	n, err := conn2.Read(buf)
	if err != nil {
		t.Fatalf("failed to read response from connection 2 after connection 1 closed: %v", err)
	}
	res := string(buf[:n])
	if !strings.Contains(res, "HTTP/1.1 200 OK") {
		t.Fatalf("unexpected response from connection 2: %s", res)
	}
}

func TestServerTLS(t *testing.T) {
	r := router.NewRouter()
	r.GET("/secure", func(req *request.Request, w *response.Writer) error {
		if err := w.WriteStatusLine(response.StatusOk); err != nil {
			return err
		}
		h := response.GetDefaultHeader(14)
		h.Set("Connection", "close")
		if err := w.WriteHeaders(h); err != nil {
			return err
		}
		_, err := w.WriteBody([]byte("hello from tls"))
		return err
	})

	srv, err := server.ServeTLS(0, r, "", "")
	if err != nil {
		t.Fatalf("failed to start TLS server: %v", err)
	}
	defer srv.Close()

	addr := srv.Addr().String()

	config := &tls.Config{InsecureSkipVerify: true}
	conn, err := tls.Dial("tcp", addr, config)
	if err != nil {
		t.Fatalf("failed to dial TLS server: %v", err)
	}
	defer conn.Close()

	req := "GET /secure HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n"
	if _, err := conn.Write([]byte(req)); err != nil {
		t.Fatalf("failed to write to TLS server: %v", err)
	}

	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	var res []byte
	buf := make([]byte, 512)
	for {
		n, err := conn.Read(buf)
		if n > 0 {
			res = append(res, buf[:n]...)
			if strings.Contains(string(res), "hello from tls") {
				break
			}
		}
		if err != nil {
			break
		}
	}

	resStr := string(res)
	if !strings.Contains(resStr, "HTTP/1.1 200 OK") || !strings.Contains(resStr, "hello from tls") {
		t.Fatalf("unexpected response from TLS server: %s", resStr)
	}
}
