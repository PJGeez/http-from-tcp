package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"httpfromtcp/internal/db"
	"httpfromtcp/internal/eventbus"
	"httpfromtcp/internal/ffmpeg"
	"httpfromtcp/internal/metrics"
	"httpfromtcp/internal/storage"
)

const workerPort = ":8082"

var bus *eventbus.Bus
var store *db.PostgresStore

func processJob(ctx context.Context, event eventbus.VideoUploadEvent) error {
	if err := store.MarkJobProcessing(ctx, event.ID); err != nil {
		return err
	}
	log.Printf("=================[ Starting transcoding job for Video ID: %s (%s) ]=================\n", event.ID, event.RawPath)
	mediaStore := storage.Default()
	engine := ffmpeg.NewTranscoder()

	thumbPath := mediaStore.ThumbnailPath(event.ID)
	if err := engine.ExtractThumbnail(event.RawPath, thumbPath); err != nil {
		log.Printf("=================[ Thumbnail warning for %s: %v ]=================\n", event.ID, err)
	} else {
		log.Printf("=================[ Extracted poster thumbnail to: %s ]=================\n", thumbPath)
	}

	hlsDir := mediaStore.HLSDir(event.ID)
	if err := engine.TranscodeHLS(event.RawPath, hlsDir); err != nil {
		log.Printf("=================[ Transcoding failed for %s: %v ]=================\n", event.ID, err)
		metrics.DefaultStore.IncTranscode(false)
		_ = store.MarkJobFailed(context.Background(), event.ID, err.Error())
		return err
	}

	log.Printf("=================[ Transcoded HLS master playlist & chunks to: %s/master.m3u8 ]=================\n", hlsDir)
	metrics.DefaultStore.IncTranscode(true)

	// Emit success event
	successEvent := eventbus.VideoUploadEvent{
		ID:         event.ID,
		Filename:   event.Filename,
		RawPath:    event.RawPath,
		SizeBytes:  event.SizeBytes,
		UploadedAt: event.UploadedAt,
		Status:     "transcoded",
	}
	if err := bus.Publish(ctx, eventbus.TranscodedSubject, successEvent); err != nil {
		return err
	}
	return store.MarkJobReady(ctx, event.ID)
}

func transcodeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var event eventbus.VideoUploadEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_json"}`))
		return
	}

	go func() {
		_ = processJob(context.Background(), event)
	}()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_, _ = w.Write([]byte(`{"status":"transcoding_started"}`))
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

	bus, err = eventbus.Connect(os.Getenv("NATS_URL"))
	if err != nil {
		if os.Getenv("NATS_URL") == "" {
			bus, err = eventbus.Connect("nats://localhost:4222")
		}
		if err != nil {
			log.Fatalf("Failed to connect durable event bus: %v", err)
		}
	}
	defer bus.Close()

	if _, err := bus.SubscribeUploadJobs("transcoder-worker", processJob); err != nil {
		log.Fatalf("Failed to subscribe to upload jobs: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/transcode", transcodeHandler)
	mux.HandleFunc("/metrics", metrics.DefaultStore.PrometheusHandler("transcoder_worker"))
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"service":"transcoder_worker","status":"ok","port":8082}`))
	})

	handler := metrics.Middleware("transcoder_worker", mux)

	go func() {
		log.Printf("⚙️ Starting Transcoder Worker Process on port %s\n", workerPort)
		if err := http.ListenAndServe(workerPort, handler); err != nil {
			log.Fatalf("Worker server error: %v", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Transcoder worker process stopped cleanly.")
}
