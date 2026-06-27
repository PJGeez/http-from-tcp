package response

import (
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
	h["connection"] = "close"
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
