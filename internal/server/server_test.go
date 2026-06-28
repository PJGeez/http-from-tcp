package server

import (
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"httpfromtcp/internal/router"
	"net"
	"strings"
	"testing"
	"time"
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

	srv, err := Serve(0, r)
	if err != nil {
		t.Fatalf("failed to start server: %v", err)
	}
	defer srv.Close()

	addr := srv.listener.Addr().String()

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

	// Request 1: keep-alive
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

	// Request 2: close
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

	// Assert connection closed by server
	_ = conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	buf := make([]byte, 1024)
	_, err = conn.Read(buf)
	if err == nil {
		t.Fatal("expected connection to be closed by server")
	}
}
