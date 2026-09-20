package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"httpfromtcp/internal/eventbus"
	"httpfromtcp/internal/ffmpeg"
	"httpfromtcp/internal/metrics"
	"httpfromtcp/internal/storage"
)

const workerPort = ":8082"

var bus *eventbus.Bus

func processJob(ctx context.Context, event eventbus.VideoUploadEvent) error {
	log.Printf("=================[ Starting transcoding job for Video ID: %s (%s) ]=================\n", event.ID, event.RawPath)
	store := storage.Default()
	engine := ffmpeg.NewTranscoder()

	thumbPath := store.ThumbnailPath(event.ID)
	if err := engine.ExtractThumbnail(event.RawPath, thumbPath); err != nil {
		log.Printf("=================[ Thumbnail warning for %s: %v ]=================\n", event.ID, err)
	} else {
		log.Printf("=================[ Extracted poster thumbnail to: %s ]=================\n", thumbPath)
	}

	hlsDir := store.HLSDir(event.ID)
	if err := engine.TranscodeHLS(event.RawPath, hlsDir); err != nil {
		log.Printf("=================[ Transcoding failed for %s: %v ]=================\n", event.ID, err)
		metrics.DefaultStore.IncTranscode(false)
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
	return bus.Publish(ctx, eventbus.TranscodedSubject, successEvent)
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
