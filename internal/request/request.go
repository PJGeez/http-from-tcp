package request

import (
	"io"
	"errors"
	"strings"
)

type Request struct {
	RequestLine RequestLine
	state       int
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

const (
	stateInitialized = iota
	stateDone
)

const bufferSize = 8

func RequestFromReader(reader io.Reader) (*Request, error) {
	buf := make([]byte, bufferSize)
	readToIndex := 0
	r := &Request{
		state: stateInitialized,
	}

	for r.state != stateDone {
		if readToIndex == len(buf) {
			newBuf := make([]byte, len(buf)*2)
			copy(newBuf, buf)
			buf = newBuf
		}

		n, err := reader.Read(buf[readToIndex:])
		if n > 0 {
			readToIndex += n

			consumed, parseErr := r.parse(buf[:readToIndex])
			if parseErr != nil {
				return nil, parseErr
			}

			if consumed > 0 {
				copy(buf, buf[consumed:readToIndex])
				readToIndex -= consumed
			}
		}

		if err != nil {
			if err == io.EOF {
				r.state = stateDone
				break
			}
			return nil, err
		}
	}

	return r, nil
}

func (r *Request) parse(data []byte) (int, error) {
	switch r.state {
	case stateInitialized:
		reqLine, consumed, err := parseRequestLine(string(data))
		if err != nil {
			return 0, err
		}
		if consumed == 0 {
			return 0, nil
		}
		r.RequestLine = *reqLine
		r.state = stateDone
		return consumed, nil
	case stateDone:
		return 0, errors.New("error: trying to read data in a done state")
	default:
		return 0, errors.New("error: unknown state")
	}
}

func parseRequestLine(line string) (*RequestLine, int, error) {
	idx := strings.Index(line, "\r\n")
	if idx == -1 {
		return nil, 0, nil
	}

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