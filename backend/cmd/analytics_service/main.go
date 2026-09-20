package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"httpfromtcp/internal/db"
	"httpfromtcp/internal/metrics"
)

const analyticsPort = ":8084"

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func watchProgressHandler(store *db.PostgresStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
			return
		}

		var payload struct {
			VideoID      string  `json:"video_id"`
			UserID       string  `json:"user_id"`
			WatchTimeSec float64 `json:"watch_time_seconds"`
			DurationSec  float64 `json:"duration_seconds"`
		}

		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_json"}`))
			return
		}

		if payload.VideoID == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"missing_fields","message":"video_id is required"}`))
			return
		}
		userID := r.Header.Get("X-Authenticated-User-ID")
		if userID == "" {
			http.Error(w, `{"error":"gateway_identity_required"}`, http.StatusUnauthorized)
			return
		}

		record := db.WatchRecord{
			VideoID:      payload.VideoID,
			UserID:       userID,
			WatchTimeSec: payload.WatchTimeSec,
			DurationSec:  payload.DurationSec,
		}

		if err := store.SaveProgress(r.Context(), record); err != nil {
			log.Printf("save watch progress: %v", err)
			http.Error(w, `{"error":"persistence_unavailable"}`, http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "recorded",
			"message": "Watch progress telemetry saved successfully",
		})
	}
}

func recommendationHandler(store *db.PostgresStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
			return
		}

		items, err := store.GetRecommendations(r.Context())
		if err != nil {
			log.Printf("get recommendations: %v", err)
			http.Error(w, `{"error":"persistence_unavailable"}`, http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"count":           len(items),
			"recommendations": items,
		})
	}
}

func videoStatusHandler(store *db.PostgresStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		videoID := r.PathValue("id")
		if videoID == "" {
			http.Error(w, `{"error":"missing_video_id"}`, http.StatusBadRequest)
			return
		}
		job, err := store.GetVideoJob(r.Context(), videoID)
		if err != nil {
			http.Error(w, `{"error":"video_not_found"}`, http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(job)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"service":"analytics_service","status":"ok","port":8084}`))
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	store, err := db.NewPostgresStore(ctx, db.DatabaseURLFromEnv())
	if err != nil {
		log.Fatalf("Failed to initialize PostgreSQL analytics store: %v", err)
	}
	defer store.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/analytics/watch-progress", watchProgressHandler(store))
	mux.HandleFunc("/api/recommendations", recommendationHandler(store))
	mux.HandleFunc("/api/videos", recommendationHandler(store))
	mux.HandleFunc("GET /api/videos/{id}/status", videoStatusHandler(store))
	mux.HandleFunc("/metrics", metrics.DefaultStore.PrometheusHandler("analytics_service"))
	mux.HandleFunc("/health", healthHandler)

	handler := metrics.Middleware("analytics_service", corsMiddleware(mux))
	log.Printf("📊 Starting Analytics & Recommendation Service on port %s\n", analyticsPort)
	if err := http.ListenAndServe(analyticsPort, handler); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
