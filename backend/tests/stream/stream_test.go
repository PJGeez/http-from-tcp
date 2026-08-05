package stream_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"httpfromtcp/internal/cache"
	"httpfromtcp/internal/storage"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCacheManager(t *testing.T) {
	cm := cache.NewCacheManager()

	key := "test_key"
	val := []byte("cached content 123")

	_, found := cm.Get(key)
	assert.False(t, found)

	cm.Set(key, val, 100*time.Millisecond)

	retrieved, found := cm.Get(key)
	assert.True(t, found)
	assert.Equal(t, val, retrieved)

	time.Sleep(110 * time.Millisecond)

	_, found = cm.Get(key)
	assert.False(t, found)
}

func makeStreamHandler(tempDir string) http.Handler {
	store := storage.NewStorage(tempDir)

	mux := http.NewServeMux()
	mux.HandleFunc("/stream/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")

		path := strings.TrimPrefix(r.URL.Path, "/stream/")
		parts := strings.Split(path, "/")

		if len(parts) < 2 {
			http.Error(w, `{"error":"invalid_path"}`, http.StatusBadRequest)
			return
		}

		videoID := parts[0]
		hlsDir := store.HLSDir(videoID)

		// Master playlist
		if len(parts) == 2 && parts[1] == "master.m3u8" {
			cacheKey := fmt.Sprintf("master_%s", videoID)
			if data, found := cache.Default().Get(cacheKey); found {
				w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
				w.Header().Set("X-Cache-Status", "HIT")
				_, _ = w.Write(data)
				return
			}

			masterPath := filepath.Join(hlsDir, "master.m3u8")
			data, err := os.ReadFile(masterPath)
			if err != nil {
				http.Error(w, `{"error":"not_found"}`, http.StatusNotFound)
				return
			}

			cache.Default().Set(cacheKey, data, 1*time.Minute)
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			w.Header().Set("X-Cache-Status", "MISS")
			_, _ = w.Write(data)
			return
		}

		// Variant playlist
		if len(parts) == 3 && parts[2] == "index.m3u8" {
			res := parts[1]
			playlistPath := filepath.Join(hlsDir, res, "index.m3u8")
			data, err := os.ReadFile(playlistPath)
			if err != nil {
				http.Error(w, `{"error":"not_found"}`, http.StatusNotFound)
				return
			}

			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			_, _ = w.Write(data)
			return
		}

		// Segment
		if len(parts) == 3 && strings.HasSuffix(parts[2], ".ts") {
			res := parts[1]
			segment := parts[2]
			segmentPath := filepath.Join(hlsDir, res, segment)

			if _, err := os.Stat(segmentPath); os.IsNotExist(err) {
				http.Error(w, `{"error":"not_found"}`, http.StatusNotFound)
				return
			}

			w.Header().Set("Content-Type", "video/mp2t")
			http.ServeFile(w, r, segmentPath)
			return
		}

		http.Error(w, `{"error":"not_found"}`, http.StatusNotFound)
	})

	return mux
}

func TestHLSStreamingAndCache(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "stream_service_test")
	require.NoError(t, err)
	defer func() { _ = os.RemoveAll(tempDir) }()

	store := storage.NewStorage(tempDir)
	hlsDir := store.HLSDir("vid_test_100")
	_ = os.MkdirAll(filepath.Join(hlsDir, "1080p"), 0755)

	// Create master.m3u8
	masterFile := filepath.Join(hlsDir, "master.m3u8")
	masterContent := "#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=5000000\n1080p/index.m3u8\n"
	err = os.WriteFile(masterFile, []byte(masterContent), 0644)
	require.NoError(t, err)

	// Create 1080p segment
	segFile := filepath.Join(hlsDir, "1080p", "segment_000.ts")
	err = os.WriteFile(segFile, []byte("ts_binary_payload_bytes"), 0644)
	require.NoError(t, err)

	handler := makeStreamHandler(tempDir)

	// Request 1: Master Playlist (Expect Cache MISS)
	req1 := httptest.NewRequest("GET", "/stream/vid_test_100/master.m3u8", nil)
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)

	assert.Equal(t, http.StatusOK, rec1.Code)
	assert.Equal(t, "application/vnd.apple.mpegurl", rec1.Header().Get("Content-Type"))
	assert.Equal(t, "MISS", rec1.Header().Get("X-Cache-Status"))
	assert.Equal(t, "*", rec1.Header().Get("Access-Control-Allow-Origin"))

	// Request 2: Master Playlist (Expect Cache HIT)
	req2 := httptest.NewRequest("GET", "/stream/vid_test_100/master.m3u8", nil)
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)

	assert.Equal(t, http.StatusOK, rec2.Code)
	assert.Equal(t, "HIT", rec2.Header().Get("X-Cache-Status"))

	// Request 3: Segment file with Range Header (Seeking test)
	req3 := httptest.NewRequest("GET", "/stream/vid_test_100/1080p/segment_000.ts", nil)
	req3.Header.Set("Range", "bytes=0-9")
	rec3 := httptest.NewRecorder()
	handler.ServeHTTP(rec3, req3)

	assert.Equal(t, http.StatusPartialContent, rec3.Code)
	assert.Equal(t, "video/mp2t", rec3.Header().Get("Content-Type"))
	assert.Equal(t, 10, rec3.Body.Len())
}
