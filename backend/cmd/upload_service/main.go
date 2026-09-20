package main

import (
	"context"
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

	"httpfromtcp/internal/db"
	"httpfromtcp/internal/eventbus"
	"httpfromtcp/internal/metrics"
	"httpfromtcp/internal/storage"
)

const (
	uploadPort    = ":8081"
	maxUploadSize = 500 * 1024 * 1024 // 500 MB
)

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func generateID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

var bus *eventbus.Bus
var store *db.PostgresStore

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, `{"error":"file_too_large_or_invalid"}`, http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"error":"missing_file_field"}`, http.StatusBadRequest)
		return
	}

	defer file.Close()

	mediaStore := storage.Default()
	videoID := fmt.Sprintf("vid_%s", generateID())
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".mp4"
	}

	outPath := mediaStore.RawFilePath(videoID, ext)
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

	event := eventbus.VideoUploadEvent{
		ID:         videoID,
		Filename:   header.Filename,
		RawPath:    outPath,
		SizeBytes:  copiedBytes,
		UploadedAt: time.Now(),
		Status:     "queued",
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := store.CreateVideoJob(ctx, db.VideoJob{
		VideoID: videoID, Filename: header.Filename, RawPath: outPath, SizeBytes: copiedBytes,
	}); err != nil {
		_ = os.Remove(outPath)
		log.Printf("could not persist upload %s: %v", videoID, err)
		http.Error(w, `{"error":"persistence_unavailable"}`, http.StatusServiceUnavailable)
		return
	}
	if err := bus.Publish(ctx, eventbus.UploadQueuedSubject, event); err != nil {
		_ = store.MarkJobFailed(context.Background(), videoID, "could not publish transcoding job")
		log.Printf("could not queue upload %s: %v", videoID, err)
		http.Error(w, `{"error":"job_queue_unavailable"}`, http.StatusServiceUnavailable)
		return
	}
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
	var err error
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	store, err = db.NewPostgresStore(ctx, db.DatabaseURLFromEnv())
	if err != nil {
		log.Fatalf("Failed to initialize PostgreSQL job store: %v", err)
	}
	defer store.Close()

	bus, err = eventbus.Connect(getEnv("NATS_URL", "nats://localhost:4222"))
	if err != nil {
		log.Fatalf("Failed to connect durable event bus: %v", err)
	}
	defer bus.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/videos/upload", uploadHandler)
	mux.HandleFunc("/metrics", metrics.DefaultStore.PrometheusHandler("upload_service"))
	mux.HandleFunc("/health", healthHandler)

	handler := metrics.Middleware("upload_service", mux)

	log.Printf("📥 Starting Video Ingestion Upload Service on port %s\n", uploadPort)
	if err := http.ListenAndServe(uploadPort, handler); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
