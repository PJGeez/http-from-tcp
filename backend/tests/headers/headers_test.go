package headers_test

import (
	"testing"

	"httpfromtcp/internal/headers"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidSingleHeader(t *testing.T) {
	h := headers.NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := h.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, h)
	assert.Equal(t, "localhost:42069", h["host"])
	assert.Equal(t, 23, n)
	assert.False(t, done)
}

func TestValidSingleHeaderWithExtraWhitespace(t *testing.T) {
	h := headers.NewHeaders()
	data := []byte("Host:   localhost:42069   \r\n\r\n")
	n, done, err := h.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, h)
	assert.Equal(t, "localhost:42069", h["host"])
	assert.Equal(t, 28, n)
	assert.False(t, done)
}

func TestValid2HeadersWithExistingHeaders(t *testing.T) {
	h := headers.NewHeaders()
	data1 := []byte("Host: localhost:42069\r\n")
	n, done, err := h.Parse(data1)
	require.NoError(t, err)
	assert.Equal(t, 23, n)
	assert.False(t, done)
	assert.Equal(t, "localhost:42069", h["host"])
	data2 := []byte("Accept: */*\r\n\r\n")
	n, done, err = h.Parse(data2)
	require.NoError(t, err)
	assert.Equal(t, 13, n)
	assert.False(t, done)
	assert.Equal(t, "*/*", h["accept"])
}

func TestValidDone(t *testing.T) {
	h := headers.NewHeaders()
	data := []byte("\r\n")
	n, done, err := h.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 2, n)
	assert.True(t, done)
}

func TestInvalidSpacingHeader(t *testing.T) {
	h := headers.NewHeaders()
	data := []byte("       Host: localhost:42069\r\n\r\n")
	n, done, err := h.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
}

func TestInvalidCharacterInHeaderKey(t *testing.T) {
	h := headers.NewHeaders()
	data := []byte("H©st: localhost:42069\r\n\r\n")
	n, done, err := h.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
}

func TestDuplicateHeadersAppend(t *testing.T) {
	h := headers.NewHeaders()
	h["accept"] = "text/html"
	data := []byte("Accept: application/json\r\n\r\n")
	n, done, err := h.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "text/html,application/json", h["accept"])
	assert.Equal(t, 26, n)
	assert.False(t, done)
}
