package db

import (
	"sync"
	"time"
)

type WatchRecord struct {
	VideoID       string    `json:"video_id"`
	UserID        string    `json:"user_id"`
	WatchTimeSec  float64   `json:"watch_time_seconds"`
	DurationSec   float64   `json:"duration_seconds"`
	CompletionPct float64   `json:"completion_percentage"`
	LastSeen      time.Time `json:"last_seen"`
}

type VideoMetaData struct {
	VideoID   string  `json:"video_id"`
	Title     string  `json:"title"`
	Views     int64   `json:"views"`
	Score     float64 `json:"score"`
	Thumbnail string  `json:"thumbnail"`
}

type DBStore struct {
	progress map[string]*WatchRecord
	videos   map[string]*VideoMetaData
	mu       sync.RWMutex
}

var defaultStore = NewDBStore()

func NewDBStore() *DBStore {
	store := &DBStore{
		progress: make(map[string]*WatchRecord),
		videos:   make(map[string]*VideoMetaData),
	}

	//sample catalog data
	store.videos["sample_demo"] = &VideoMetaData{
		VideoID:   "sample_demo",
		Title:     "HTTP/3 HLS streaming Demo",
		Views:     950,
		Score:     8.7,
		Thumbnail: "/assets/thumbnails/sample_thumbnail.jpg",
	}
	return store
}

func Default() *DBStore {
	return defaultStore
}

func (d *DBStore) SaveProgress(rec WatchRecord) {
	d.mu.Lock()
	defer d.mu.Unlock()

	key := rec.UserID + ":" + rec.VideoID
	rec.LastSeen = time.Now()

	if rec.DurationSec > 0 {
		rec.CompletionPct = (rec.WatchTimeSec / rec.DurationSec) * 100
		if rec.CompletionPct > 100 {
			rec.CompletionPct = 100
		}
	}
	d.progress[key] = &rec

	//incrementing the view count of the video
	if v, exists := d.videos[rec.VideoID]; exists {
		v.Views++
	} else {
		d.videos[rec.VideoID] = &VideoMetaData{
			VideoID:   rec.VideoID,
			Title:     "Uploaded Stream " + rec.VideoID,
			Views:     1,
			Score:     5,
			Thumbnail: "/assets/thumbnails/" + rec.VideoID + ".jpg",
		}
	}
}

func (d *DBStore) GetProgress(userID, videoID string) (*WatchRecord, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	key := userID + ":" + videoID
	rec, found := d.progress[key]
	return rec, found
}

func (d *DBStore) GetRecommendations() []VideoMetaData {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var result []VideoMetaData

	for _, v := range d.videos {
		result = append(result, *v)
	}

	return result
}
