package headers

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)


func TestValidSingleHeader(t *testing.T) {
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 23, n)
	assert.False(t, done)
}


func TestValidSingleHeaderWithExtraWhitespace(t *testing.T) {
	headers := NewHeaders()
	data := []byte("Host:   localhost:42069   \r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 28, n)
	assert.False(t, done)
}


func TestValid2HeadersWithExistingHeaders(t *testing.T) {
	headers := NewHeaders()
	data1 := []byte("Host: localhost:42069\r\n")
	n, done, err := headers.Parse(data1)
	require.NoError(t, err)
	assert.Equal(t, 23, n)
	assert.False(t, done)
	assert.Equal(t, "localhost:42069", headers["host"])
	data2 := []byte("Accept: */*\r\n\r\n")
	n, done, err = headers.Parse(data2)
	require.NoError(t, err)
	assert.Equal(t, 13, n)
	assert.False(t, done)
	assert.Equal(t, "*/*", headers["accept"])
}


func TestValidDone(t *testing.T) {
	headers := NewHeaders()
	data := []byte("\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 2, n)
	assert.True(t, done)
}


func TestInvalidSpacingHeader(t *testing.T) {
	headers := NewHeaders()
	data := []byte("       Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
}


func TestInvalidCharacterInHeaderKey(t *testing.T) {
	headers := NewHeaders()
	data := []byte("H©st: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
}


func TestDuplicateHeadersAppend(t *testing.T) {
    headers := NewHeaders()
    headers["accept"] = "text/html"
    data := []byte("Accept: application/json\r\n\r\n")
    n, done, err := headers.Parse(data)
    require.NoError(t, err)
    assert.Equal(t, "text/html,application/json", headers["accept"])
    assert.Equal(t, 26, n)
    assert.False(t, done)
}