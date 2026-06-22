package request

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
	"io"
)

type chunkReader struct {
	data            string
	numBytesPerRead int
	pos             int
}

// Read reads up to len(p) or numBytesPerRead bytes from the string per call
// its useful for simulating reading a variable number of bytes per chunk from a network connection
func (cr *chunkReader) Read(p []byte) (n int, err error) {
	if cr.pos >= len(cr.data) {
		return 0, io.EOF
	}
	endIndex := cr.pos + cr.numBytesPerRead
	if endIndex > len(cr.data) {
		endIndex = len(cr.data)
	}
	n = copy(p, cr.data[cr.pos:endIndex])
	cr.pos += n

	return n, nil
}


func TestGoodRequestLine(t *testing.T) {
	data := "GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n"
	for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
		reader := &chunkReader{
			data:            data,
			numBytesPerRead: chunkSize,
		}
		r, err := RequestFromReader(reader)
		require.NoError(t, err, "chunkSize = %d", chunkSize)
		require.NotNil(t, r, "chunkSize = %d", chunkSize)
		assert.Equal(t, "GET", r.RequestLine.Method, "chunkSize = %d", chunkSize)
		assert.Equal(t, "/", r.RequestLine.RequestTarget, "chunkSize = %d", chunkSize)
		assert.Equal(t, "1.1", r.RequestLine.HttpVersion, "chunkSize = %d", chunkSize)
	}
}

func TestGoodRequestLineWithPath(t *testing.T) {
	data := "GET /coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n"
	for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
		reader := &chunkReader{
			data:            data,
			numBytesPerRead: chunkSize,
		}
		r, err := RequestFromReader(reader)
		require.NoError(t, err, "chunkSize = %d", chunkSize)
		require.NotNil(t, r, "chunkSize = %d", chunkSize)
		assert.Equal(t, "GET", r.RequestLine.Method, "chunkSize = %d", chunkSize)
		assert.Equal(t, "/coffee", r.RequestLine.RequestTarget, "chunkSize = %d", chunkSize)
		assert.Equal(t, "1.1", r.RequestLine.HttpVersion, "chunkSize = %d", chunkSize)
	}
}

func TestGoodPOSTRequestWithPath(t *testing.T) {
	data := "POST /submit HTTP/1.1\r\nHost: localhost:42069\r\n\r\n"
	for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
		reader := &chunkReader{
			data:            data,
			numBytesPerRead: chunkSize,
		}
		r, err := RequestFromReader(reader)
		require.NoError(t, err, "chunkSize = %d", chunkSize)
		require.NotNil(t, r, "chunkSize = %d", chunkSize)
		assert.Equal(t, "POST", r.RequestLine.Method, "chunkSize = %d", chunkSize)
		assert.Equal(t, "/submit", r.RequestLine.RequestTarget, "chunkSize = %d", chunkSize)
		assert.Equal(t, "1.1", r.RequestLine.HttpVersion, "chunkSize = %d", chunkSize)
	}
}

func TestInvalidNumberOfPartsInRequestLine(t *testing.T) {
	data := "/coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n"
	for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
		reader := &chunkReader{
			data:            data,
			numBytesPerRead: chunkSize,
		}
		_, err := RequestFromReader(reader)
		require.Error(t, err, "chunkSize = %d", chunkSize)
	}
}

func TestInvalidMethodOutOfOrderRequestLine(t *testing.T) {
	data := "/coffee GET HTTP/1.1\r\nHost: localhost:42069\r\n\r\n"
	for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
		reader := &chunkReader{
			data:            data,
			numBytesPerRead: chunkSize,
		}
		_, err := RequestFromReader(reader)
		require.Error(t, err, "chunkSize = %d", chunkSize)
	}
}

func TestInvalidVersionInRequestLine(t *testing.T) {
	data := "GET /coffee HTTP/2.0\r\nHost: localhost:42069\r\n\r\n"
	for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
		reader := &chunkReader{
			data:            data,
			numBytesPerRead: chunkSize,
		}
		_, err := RequestFromReader(reader)
		require.Error(t, err, "chunkSize = %d", chunkSize)
	}
}


func TestStandardHeaders(t *testing.T) {
    data := "GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n"
    for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
        reader := &chunkReader{
            data:            data,
            numBytesPerRead: chunkSize,
        }
        r, err := RequestFromReader(reader)
        require.NoError(t, err, "chunkSize = %d", chunkSize)
        require.NotNil(t, r, "chunkSize = %d", chunkSize)
        assert.Equal(t, "localhost:42069", r.Headers["host"], "chunkSize = %d", chunkSize)
        assert.Equal(t, "curl/7.81.0", r.Headers["user-agent"], "chunkSize = %d", chunkSize)
        assert.Equal(t, "*/*", r.Headers["accept"], "chunkSize = %d", chunkSize)
    }
}

func TestEmptyHeaders(t *testing.T) {
    data := "GET / HTTP/1.1\r\n\r\n"
    for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
        reader := &chunkReader{
            data:            data,
            numBytesPerRead: chunkSize,
        }
        r, err := RequestFromReader(reader)
        require.NoError(t, err, "chunkSize = %d", chunkSize)
        require.NotNil(t, r, "chunkSize = %d", chunkSize)
        assert.Len(t, r.Headers, 0, "chunkSize = %d", chunkSize)
    }
}

func TestMalformedHeader(t *testing.T) {
    data := "GET / HTTP/1.1\r\nHost localhost:42069\r\n\r\n"
    for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
        reader := &chunkReader{
            data:            data,
            numBytesPerRead: chunkSize,
        }
        _, err := RequestFromReader(reader)
        require.Error(t, err, "chunkSize = %d", chunkSize)
    }
}

func TestDuplicateHeaders(t *testing.T) {
    data := "GET / HTTP/1.1\r\nAccept: text/html\r\nAccept: application/xhtml+xml\r\n\r\n"
    for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
        reader := &chunkReader{
		 data:		  data,
            numBytesPerRead: chunkSize,
        }
        r, err := RequestFromReader(reader)
        require.NoError(t, err, "chunkSize = %d", chunkSize)
        require.NotNil(t, r, "chunkSize = %d", chunkSize)
        assert.Equal(t, "text/html,application/xhtml+xml", r.Headers["accept"], "chunkSize = %d", chunkSize)
    }
}

func TestCaseInsensitiveHeaders(t *testing.T) {
    data := "GET / HTTP/1.1\r\nHOST: localhost:42069\r\nUSER-AGENT: curl/7.81.0\r\n\r\n"
    for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
        reader := &chunkReader{
            data:            data,
            numBytesPerRead: chunkSize,
        }
        r, err := RequestFromReader(reader)
        require.NoError(t, err, "chunkSize = %d", chunkSize)
        require.NotNil(t, r, "chunkSize = %d", chunkSize)
        assert.Equal(t, "localhost:42069", r.Headers["host"], "chunkSize = %d", chunkSize)
        assert.Equal(t, "curl/7.81.0", r.Headers["user-agent"], "chunkSize = %d", chunkSize)
    }
}

func TestMissingEndOfHeaders(t *testing.T) {
    data := "GET / HTTP/1.1\r\nHost: localhost:42069\r\n"
    for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
        reader := &chunkReader{
            data:            data,
            numBytesPerRead: chunkSize,
        }
        _, err := RequestFromReader(reader)
        require.Error(t, err, "chunkSize = %d", chunkSize)
    }
}


func TestStandardBody(t *testing.T) {
    data := "POST /submit HTTP/1.1\r\n" +
        "Host: localhost:42069\r\n" +
        "Content-Length: 13\r\n" +
        "\r\n" +
        "hello world!\n"
    for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
        reader := &chunkReader{
            data:            data,
            numBytesPerRead: chunkSize,
        }
        r, err := RequestFromReader(reader)
        require.NoError(t, err, "chunkSize = %d", chunkSize)
        require.NotNil(t, r, "chunkSize = %d", chunkSize)
        assert.Equal(t, "hello world!\n", string(r.Body), "chunkSize = %d", chunkSize)
    }
}


func TestEmptyBodyZeroContentLength(t *testing.T) {
    data := "POST /submit HTTP/1.1\r\n" +
        "Host: localhost:42069\r\n" +
        "Content-Length: 0\r\n" +
        "\r\n"
    for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
        reader := &chunkReader{
            data:            data,
            numBytesPerRead: chunkSize,
        }
        r, err := RequestFromReader(reader)
        require.NoError(t, err, "chunkSize = %d", chunkSize)
        require.NotNil(t, r, "chunkSize = %d", chunkSize)
        assert.Empty(t, r.Body, "chunkSize = %d", chunkSize)
    }
}


func TestEmptyBodyNoContentLength(t *testing.T) {
    data := "GET / HTTP/1.1\r\n" +
        "Host: localhost:42069\r\n" +
        "\r\n"
    for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
        reader := &chunkReader{
            data:            data,
            numBytesPerRead: chunkSize,
        }
        r, err := RequestFromReader(reader)
        require.NoError(t, err, "chunkSize = %d", chunkSize)
        require.NotNil(t, r, "chunkSize = %d", chunkSize)
        assert.Empty(t, r.Body, "chunkSize = %d", chunkSize)
    }
}


func TestBodyShorterThanContentLength(t *testing.T) {
    data := "POST /submit HTTP/1.1\r\n" +
        "Host: localhost:42069\r\n" +
        "Content-Length: 20\r\n" +
        "\r\n" +
        "partial content"
    for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
        reader := &chunkReader{
            data:            data,
            numBytesPerRead: chunkSize,
        }
        _, err := RequestFromReader(reader)
        require.Error(t, err, "chunkSize = %d", chunkSize)
    }
}


func TestNoContentLengthButBodyExists(t *testing.T) {
    data := "POST /submit HTTP/1.1\r\n" +
        "Host: localhost:42069\r\n" +
        "\r\n" +
        "ignored body content"
    for chunkSize := 1; chunkSize <= len(data); chunkSize++ {
        reader := &chunkReader{
            data:            data,
            numBytesPerRead: chunkSize,
        }
        r, err := RequestFromReader(reader)
        require.NoError(t, err, "chunkSize = %d", chunkSize)
        require.NotNil(t, r, "chunkSize = %d", chunkSize)
        assert.Empty(t, r.Body, "chunkSize = %d", chunkSize)
    }
}