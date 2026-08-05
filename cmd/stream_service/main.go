package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"httpfromtcp/internal/cache"
	"httpfromtcp/internal/metrics"
	"httpfromtcp/internal/storage"
)

const (
	streamPort = ":8083"
	cacheTTL   = 5 * time.Minute
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Range, Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func streamHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/stream/")
	parts := strings.Split(path, "/")

	if len(parts) < 2 {
		http.Error(w, `{"error":"invalid_path"}`, http.StatusBadRequest)
		return
	}
	videoID := parts[0]
	store := storage.Default()
	hlsDir := store.HLSDir(videoID)

	// Case 1: Master Playlist (/stream/{id}/master.m3u8)
	if len(parts) == 2 && parts[1] == "master.m3u8" {
		cacheKey := fmt.Sprintf("master_%s", videoID)

		if data, found := cache.Default().Get(cacheKey); found {
			metrics.DefaultStore.IncCache(true)
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			w.Header().Set("X-Cache-Status", "HIT")
			_, _ = w.Write(data)
			return
		}

		metrics.DefaultStore.IncCache(false)
		masterPath := filepath.Join(hlsDir, "master.m3u8")
		data, err := os.ReadFile(masterPath)
		if err != nil {
			http.Error(w, `{"error":"master_playlist_not_found"}`, http.StatusNotFound)
			return
		}

		cache.Default().Set(cacheKey, data, cacheTTL)
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		w.Header().Set("X-Cache-Status", "MISS")
		_, _ = w.Write(data)
		return
	}

	// Case 2: Variant Playlist (/stream/{id}/{res}/index.m3u8)
	if len(parts) == 3 && parts[2] == "index.m3u8" {
		res := parts[1]
		cacheKey := fmt.Sprintf("variant_%s_%s", videoID, res)
		if data, found := cache.Default().Get(cacheKey); found {
			metrics.DefaultStore.IncCache(true)
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			w.Header().Set("X-Cache-Status", "HIT")
			_, _ = w.Write(data)
			return
		}

		metrics.DefaultStore.IncCache(false)
		playlistPath := filepath.Join(hlsDir, res, "index.m3u8")
		data, err := os.ReadFile(playlistPath)
		if err != nil {
			http.Error(w, `{"error":"variant_playlist_not_found"}`, http.StatusNotFound)
			return
		}

		cache.Default().Set(cacheKey, data, cacheTTL)
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		w.Header().Set("X-Cache-Status", "MISS")
		_, _ = w.Write(data)
		return
	}

	// Case 3: Media Segment Chunk (/stream/{id}/{res}/{segment})
	if len(parts) == 3 && strings.HasSuffix(parts[2], ".ts") {
		res := parts[1]
		segment := parts[2]
		segmentPath := filepath.Join(hlsDir, res, segment)

		if _, err := os.Stat(segmentPath); os.IsNotExist(err) {
			http.Error(w, `{"error":"segment_not_found"}`, http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "video/mp2t")
		http.ServeFile(w, r, segmentPath)
		return
	}

	http.Error(w, `{"error":"not_found"}`, http.StatusNotFound)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"service":"stream_service","status":"ok","port":8083}`))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/stream/", streamHandler)
	mux.HandleFunc("/metrics", metrics.DefaultStore.PrometheusHandler("stream_service"))
	mux.HandleFunc("/health", healthHandler)

	handler := metrics.Middleware("stream_service", corsMiddleware(mux))

	log.Printf("📡 Starting HLS Adaptive Streaming Service on port %s\n", streamPort)
	if err := http.ListenAndServe(streamPort, handler); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
