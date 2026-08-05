package headers

import (
	"bytes"
	"errors"
	"strings"
)

type Headers map[string]string

const crlf = "\r\n"

func NewHeaders() Headers {
	return make(Headers)
}


func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	idx := bytes.Index(data, []byte(crlf))

	if idx == -1 {
		return 0, false, nil
	}

	if idx == 0 {
		return 2, true, nil
	}

	line := string(data[:idx])

	colonIdx := strings.Index(line, ":")
	if colonIdx == -1 {
		return 0, false, errors.New("invalid header format: missing colon seperator")
	}

	key := line[:colonIdx]
	value := line[colonIdx+1:]

	// if strings.TrimSpace(key) != key || strings.ContainsAny(key, " \t") {
	// 	return 0, false, errors.New("invalid header key: no spaces or tabs allowed in the key")
	// }

	if key == "" {
		return 0, false, errors.New("invalid header key: key cannot be empty")
	}

	for i := 0; i < len(key); i++ {
		if !isValidTokenChar(key[i]) {
			return 0, false, errors.New("invalid character in header key")
		}
	}

	trimmedValue := strings.TrimSpace(value)

	lowerkey := strings.ToLower(key)
	if existingVal, exists := h[lowerkey]; exists {
		h[lowerkey] = existingVal+ "," + trimmedValue
	} else {
		h[lowerkey] = trimmedValue
	}

	return idx + 2, false, nil
}


func isValidTokenChar(ch byte) bool {
	if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') {
		return true
	}
	switch ch {
	case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	}
	return false
}


//getting the header value by key with the case insensitivity as well
func (h Headers) Get(key string) string {
	return h[strings.ToLower(key)]
}

// Set overrides the value for the given header key.
func (h Headers) Set(key, value string) {
	h[strings.ToLower(key)] = value
}