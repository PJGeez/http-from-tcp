package analytics_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"httpfromtcp/internal/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDBStorePersistence(t *testing.T) {
	store := db.NewDBStore()

	rec := db.WatchRecord{
		VideoID:      "video_test_1",
		UserID:       "user_abc",
		WatchTimeSec: 120,
		DurationSec:  240,
	}

	store.SaveProgress(rec)

	retrieved, found := store.GetProgress("user_abc", "video_test_1")
	assert.True(t, found)
	assert.Equal(t, 50.0, retrieved.CompletionPct)

	recs := store.GetRecommendations()
	assert.True(t, len(recs) >= 1)
}

func makeAnalyticsHandler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/analytics/watch-progress", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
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
			http.Error(w, `{"error":"invalid_json"}`, http.StatusBadRequest)
			return
		}

		db.Default().SaveProgress(db.WatchRecord{
			VideoID:      payload.VideoID,
			UserID:       payload.UserID,
			WatchTimeSec: payload.WatchTimeSec,
			DurationSec:  payload.DurationSec,
		})

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"recorded"}`))
	})

	mux.HandleFunc("/api/recommendations", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		items := db.Default().GetRecommendations()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"count":           len(items),
			"recommendations": items,
		})
	})

	return mux
}

func TestWatchProgressEndpoint(t *testing.T) {
	handler := makeAnalyticsHandler()

	payload := map[string]interface{}{
		"video_id":           "vid_analytics_99",
		"user_id":            "usr_456",
		"watch_time_seconds": 90.0,
		"duration_seconds":   100.0,
	}
	body, err := json.Marshal(payload)
	require.NoError(t, err)

	req := httptest.NewRequest("POST", "/api/analytics/watch-progress", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))

	// Verify progress recorded in DB
	stored, found := db.Default().GetProgress("usr_456", "vid_analytics_99")
	assert.True(t, found)
	assert.Equal(t, 90.0, stored.CompletionPct)
}

func TestRecommendationsEndpoint(t *testing.T) {
	handler := makeAnalyticsHandler()

	req := httptest.NewRequest("GET", "/api/recommendations", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var res map[string]interface{}
	err := json.Unmarshal(rec.Body.Bytes(), &res)
	require.NoError(t, err)

	assert.Contains(t, res, "count")
	assert.Contains(t, res, "recommendations")
}
