package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"httpfromtcp/internal/metrics"
	"httpfromtcp/internal/pubsub"
)

const (
	uploadPort    = ":8081"
	maxUploadSize = 500 * 1024 * 1024
)

func generateID() string {
	bytes := make([]byte, 8)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"file_too_large","message":"File exceeds maximum limit of 500MB"}`))
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"missing_file","message":"Please provide a valid 'file' form field"}`))
		return
	}

	defer file.Close()

	rawDir := filepath.Join("assets", "raw")
	if err := os.MkdirAll(rawDir, 0755); err != nil {
		http.Error(w, `{"error":"storage_error"}`, http.StatusInternalServerError)
		return
	}

	videoID := fmt.Sprintf("vid_%s", generateID())
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".mp4"
	}

	outPath := filepath.Join(rawDir, fmt.Sprintf("%s%s", videoID, ext))
	outFile, err := os.Create(outPath)
	if err != nil {
		http.Error(w, `{"error":"file_create_failed"}`, http.StatusInternalServerError)
		return
	}

	defer outFile.Close()

	copiedBytes, err := io.Copy(outFile, file)
	if err != nil {
		os.Remove(outPath)
		http.Error(w, `{"error":"file_write_failed"}`, http.StatusInternalServerError)
		return
	}

	event := pubsub.VideoUploadEvent{
		ID:         videoID,
		Filename:   header.Filename,
		RawPath:    outPath,
		SizeBytes:  copiedBytes,
		UploadedAt: time.Now(),
		Status:     "queued",
	}

	pubsub.Default().Publish("video.upload.queued", event)
	metrics.DefaultStore.IncUploads()

	log.Printf("=============== Ingested video asset: %s (%d bytes) -> %s ===============\n", videoID, copiedBytes, outPath)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"video_id":   videoID,
		"filename":   header.Filename,
		"raw_path":   outPath,
		"size_bytes": copiedBytes,
		"status":     "queued",
		"message":    "Video asset ingested successfully and queued for HLS transcoding",
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"service":"upload_service","status":"ok","port":8081}`))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/videos/upload", UploadHandler)
	mux.HandleFunc("/metrics", metrics.DefaultStore.PrometheusHandler("upload_service"))
	mux.HandleFunc("/health", healthHandler)

	handler := metrics.Middleware("upload_service", mux)

	log.Printf("📹 Starting Video Ingestion Service on port %s\n", uploadPort)
	if err := http.ListenAndServe(uploadPort, handler); err != nil {
		log.Fatalf("Server stopped: %v", err)
	}
}
