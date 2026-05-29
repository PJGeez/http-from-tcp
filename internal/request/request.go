package request

import (
	"io"
	"errors"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\r\n")
	if len(lines) == 0 || lines[0] == "" {
		return nil, errors.New("empty request")
	}

	reqLine, err := parseRequestLine(lines[0])
	if err != nil {
		return nil, err
	}

	return &Request{
		RequestLine: *reqLine,
	}, nil

}


func parseRequestLine(line string) (*RequestLine, error) {
	parts := strings.Split(line, " ")
	if len(parts) != 3 {
		return nil, errors.New("invalid request line format: must be 3 parts")
	}

	method := parts[0]
	target := parts[1]
	version := parts[2]

	//should verify the methods are all in the uppercase characters
	if len(method) == 0 {
		return nil, errors.New("method cannot be empty")
	}

	for i:=0; i<len(method); i++ {
		ch := method[i]

		if ch< 'A' || ch > 'Z' {
			return nil, errors.New("method can only contain the capital letters")
		}
	}

	//verify HTTP version if its 1.1
	if !strings.HasPrefix(version, "HTTP/") {
		return nil, errors.New("invalid protocol format")
	}

	verStr := strings.TrimPrefix(version, "HTTP/")
	if verStr != "1.1" {
		return nil, errors.New("only HTTP/1.1 is supported")
	}

	return &RequestLine{
		Method: method,
		RequestTarget: target,
		HttpVersion: verStr,
	}, nil
}