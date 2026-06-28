package response

import (
	"errors"
	"fmt"
	"httpfromtcp/internal/headers"
	"io"
	"sort"
	"strconv"
	"strings"
)

type StatusCode int

const (
	StatusOk                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusInternalServerError StatusCode = 500
)

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	var reason string
	switch statusCode {
	case StatusOk:
		reason = "OK"

	case StatusBadRequest:
		reason = "Bad Request"

	case StatusInternalServerError:
		reason = "Internal Server Error"
	}

	var statusLine string
	if reason != "" {
		statusLine = fmt.Sprintf("HTTP/1.1 %d %s\r\n", statusCode, reason)
	} else {
		statusLine = fmt.Sprintf("HTTP/1.1 %d \r\n", statusCode)
	}

	_, err := w.Write([]byte(statusLine))
	return err
}

func GetDefaultHeader(contentLen int) headers.Headers {
	h := headers.NewHeaders()
	h["content-length"] = strconv.Itoa(contentLen)
	h["connection"] = "keep-alive"
	h["content-type"] = "text/plain"
	return h
}

func WriteHeaders(w io.Writer, h headers.Headers) error {
	var keys []string
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		canonicalKey := canonicalHeaderKey(k)

		headerLine := fmt.Sprintf("%s: %s\r\n", canonicalKey, h[k])
		if _, err := w.Write([]byte(headerLine)); err != nil {
			return err
		}
	}

	_, err := w.Write([]byte("\r\n"))
	return err
}

func canonicalHeaderKey(key string) string {
	switch key {
	case "content-length":
		return "Content-Length"
	case "connection":
		return "Connection"
	case "content-type":
		return "Content-Type"
	default:
		parts := strings.Split(key, "-")

		for i, part := range parts {
			if len(part) > 0 {
				parts[i] = strings.ToUpper(part[:1]) + part[1:]
			}
		}

		return strings.Join(parts, "-")
	}
}

type writerState int

const (
	writerStateStart writerState = iota
	writerStateStatusWritten
	writerStateHeadersWritten
)

type Writer struct {
	w     io.Writer
	state writerState
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{
		w:     w,
		state: writerStateStart,
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.state != writerStateStart {
		return errors.New("status line already written or written out of order")
	}
	if err := WriteStatusLine(w.w, statusCode); err != nil {
		return err
	}
	w.state = writerStateStatusWritten
	return nil
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.state != writerStateStatusWritten {
		return errors.New("headers written out of order (must write status line first)")
	}
	if err := WriteHeaders(w.w, headers); err != nil {
		return err
	}
	w.state = writerStateHeadersWritten
	return nil
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.state != writerStateHeadersWritten {
		return 0, errors.New("body written out of order (must write headers first)")
	}
	return w.w.Write(p)
}

func (w *Writer) HasStarted() bool {
	return w.state != writerStateStart
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	if w.state != writerStateHeadersWritten {
		return 0, errors.New("must write headers before chunked body")
	}
	if len(p) == 0 {
		return 0, nil
	}
	chunkHeader := fmt.Sprintf("%x\r\n", len(p))
	if _, err := w.w.Write([]byte(chunkHeader)); err != nil {
		return 0, err
	}
	if _, err := w.w.Write(p); err != nil {
		return 0, err
	}
	if _, err := w.w.Write([]byte("\r\n")); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	if w.state != writerStateHeadersWritten {
		return 0, errors.New("must write headers before completing chunked body")
	}
	n, err := w.w.Write([]byte("0\r\n"))
	return n, err
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	if w.state != writerStateHeadersWritten {
		return errors.New("must write headers before writing trailers")
	}
	return WriteHeaders(w.w, h)
}
