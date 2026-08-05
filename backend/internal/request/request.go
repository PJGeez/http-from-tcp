package request

import (
	"errors"
	"httpfromtcp/internal/headers"
	"io"
	"strconv"
	"strings"
	"sync"
)

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body		[]byte
	Params      map[string]string
	state       int // Tracks the current stage of parsing
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

// Parser states
const (
	requestStateInitialized    = iota
	requestStateParsingHeaders // Waiting to parse the first line (RequestLine)
	requestStateParsingBody	   // parsing the HTTP request body
	requestStateDone           // Fully parsed the request line
)

// Small buffer size to test parser boundaries and ensure buffer-growing logic works
const bufferSize = 8
const crlf = "\r\n"

var requestBufferPool = sync.Pool{
	New: func() interface{} {
		return make([]byte, 4096)
	},
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	// Retrieve buffer from sync.Pool
	pooledBuf := requestBufferPool.Get().([]byte)
	defer func() {
		// Recycle only standard-capacity buffers to prevent memory growth
		if len(pooledBuf) == 4096 {
			requestBufferPool.Put(pooledBuf)
		}
	}()

	buf := pooledBuf
	readToIndex := 0 // Tracks how many bytes are currently in the buffer
	r := &Request{
		state:   requestStateInitialized,
		Headers: headers.NewHeaders(),
		Params:  make(map[string]string),
	}

	for r.state != requestStateDone {
		// Grow the buffer dynamically if it is full to make room for more data
		if readToIndex == len(buf) {
			newBuf := make([]byte, len(buf)*2)
			copy(newBuf, buf)
			buf = newBuf
		}

		// Read next chunk from network connection / reader starting at readToIndex
		n, err := reader.Read(buf[readToIndex:])
		if n > 0 {
			readToIndex += n

			// Try to parse whatever bytes we have collected so far
			consumed, parseErr := r.parse(buf[:readToIndex])
			if parseErr != nil {
				return nil, parseErr
			}

			// If the parser successfully consumed any data, slide the remaining
			// unparsed bytes to the front of the buffer (compaction) to free space.
			if consumed > 0 {
				copy(buf, buf[consumed:readToIndex])
				readToIndex -= consumed
			}
		}

		if err != nil {
			if errors.Is(err, io.EOF) {
				// Gracefully handle EOF by marking state as done
				if r.state != requestStateDone {
					if r.state == requestStateParsingBody {
						return nil, errors.New("body shorter than Content-Length")
					}
					return nil, errors.New("missing the end of headers")
				}
				break
			}
			return nil, err
		}
	}

	return r, nil
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for r.state != requestStateDone {
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return 0, err
		}

		if n == 0 {
			break
		}

		totalBytesParsed += n
	}
	return totalBytesParsed, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	switch r.state {
	case requestStateInitialized:
		// Attempt to parse the HTTP request line
		reqLine, consumed, err := parseRequestLine(string(data))
		if err != nil {
			return 0, err
		}
		if consumed == 0 {
			return 0, nil // Needs more data to find a complete CRLF (\r\n)
		}
		r.RequestLine = *reqLine
		r.state = requestStateParsingHeaders
		return consumed, nil

	case requestStateParsingHeaders:
		consumed, done, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}

		if consumed == 0 {
			return 0, nil
		}

		if done {
			r.state = requestStateParsingBody
		}

		return consumed, nil

	case requestStateParsingBody:
		contentLengthStr := r.Headers.Get("Content-Length")
		if contentLengthStr == "" {
			r.state = requestStateDone
			return 0, nil
		}

		contentLength, err := strconv.Atoi(contentLengthStr)
		if err != nil {
			return 0, errors.New("invalid Content-Length Header")
		}

		r.Body = append(r.Body, data...)

		if len(r.Body) > contentLength {
			return 0, errors.New("body exceeds Content-Length")
		}

		if len(r.Body) == contentLength {
			r.state = requestStateDone
		}

		return len(data), nil

	case requestStateDone:
		// Safety check: Parser should not receive data if it thinks it's finished
		return 0, errors.New("error: trying to read data in a done state")

	default:
		return 0, errors.New("error: unknown state")
	}
}

func parseRequestLine(line string) (*RequestLine, int, error) {
	// Look for the end of the line signaled by Carriage Return Line Feed (\r\n)
	idx := strings.Index(line, crlf)
	if idx == -1 {
		return nil, 0, nil // CRLF not found; request line is incomplete
	}

	// Extract only the request line (excluding the \r\n)
	parts := strings.Split(line[:idx], " ")
	if len(parts) != 3 {
		return nil, 0, errors.New("invalid request line format: must be 3 parts")
	}

	method := parts[0]
	target := parts[1]
	version := parts[2]

	if len(method) == 0 {
		return nil, 0, errors.New("method cannot be empty")
	}

	for i := 0; i < len(method); i++ {
		ch := method[i]
		if ch < 'A' || ch > 'Z' {
			return nil, 0, errors.New("method can only contain the capital letters")
		}
	}

	if !strings.HasPrefix(version, "HTTP/") {
		return nil, 0, errors.New("invalid protocol format")
	}

	verStr := strings.TrimPrefix(version, "HTTP/")
	if verStr != "1.1" {
		return nil, 0, errors.New("only HTTP/1.1 is supported")
	}

	return &RequestLine{
		Method:        method,
		RequestTarget: target,
		HttpVersion:   verStr,
	}, idx + 2, nil
}
