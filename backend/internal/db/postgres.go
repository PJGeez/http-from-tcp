package db

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore owns the persistence boundary used by the analytics service.
// It is deliberately separate from the in-memory DBStore retained for legacy
// unit tests and local experiments.
type PostgresStore struct {
	pool *pgxpool.Pool
}

func DatabaseURLFromEnv() string {
	if value := os.Getenv("DATABASE_URL"); value != "" {
		return value
	}
	user := getenv("DB_USER", "postgres")
	password := url.QueryEscape(getenv("DB_PASSWORD", "postgrespassword"))
	host := getenv("DB_HOST", "localhost")
	port := getenv("DB_PORT", "5432")
	name := getenv("DB_NAME", "videodb")
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, password, host, port, name)
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func NewPostgresStore(ctx context.Context, databaseURL string) (*PostgresStore, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}
	config.MaxConns = 10
	config.MinConns = 1
	config.MaxConnLifetime = time.Hour

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL pool: %w", err)
	}
	store := &PostgresStore{pool: pool}
	if err := store.Migrate(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return store, nil
}

func (s *PostgresStore) Close() {
	if s != nil && s.pool != nil {
		s.pool.Close()
	}
}

func (s *PostgresStore) Migrate(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
CREATE TABLE IF NOT EXISTS videos (
  video_id TEXT PRIMARY KEY,
  title TEXT NOT NULL,
  views BIGINT NOT NULL DEFAULT 0,
  score DOUBLE PRECISION NOT NULL DEFAULT 5,
  thumbnail TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS watch_progress (
  user_id TEXT NOT NULL,
  video_id TEXT NOT NULL REFERENCES videos(video_id) ON DELETE CASCADE,
  watch_time_seconds DOUBLE PRECISION NOT NULL CHECK (watch_time_seconds >= 0),
  duration_seconds DOUBLE PRECISION NOT NULL CHECK (duration_seconds >= 0),
  completion_percentage DOUBLE PRECISION NOT NULL CHECK (completion_percentage BETWEEN 0 AND 100),
  last_seen TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, video_id)
);
CREATE INDEX IF NOT EXISTS videos_recommendation_idx ON videos (score DESC, views DESC);
INSERT INTO videos (video_id, title, views, score, thumbnail)
VALUES ('sample_demo', 'HTTP/3 HLS streaming Demo', 950, 8.7, '/assets/thumbnails/sample_thumbnail.jpg')
ON CONFLICT (video_id) DO NOTHING;
`)
	if err != nil {
		return fmt.Errorf("migrate analytics schema: %w", err)
	}
	return nil
}

func (s *PostgresStore) SaveProgress(ctx context.Context, rec WatchRecord) error {
	if rec.DurationSec > 0 {
		rec.CompletionPct = min(100, (rec.WatchTimeSec/rec.DurationSec)*100)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin progress transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
INSERT INTO videos (video_id, title, thumbnail)
VALUES ($1, $2, $3)
ON CONFLICT (video_id) DO NOTHING`, rec.VideoID, "Uploaded Stream "+rec.VideoID, "/assets/thumbnails/"+rec.VideoID+".jpg")
	if err != nil {
		return fmt.Errorf("ensure video: %w", err)
	}

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM watch_progress WHERE user_id = $1 AND video_id = $2)`, rec.UserID, rec.VideoID).Scan(&exists); err != nil {
		return fmt.Errorf("check prior progress: %w", err)
	}

	_, err = tx.Exec(ctx, `
INSERT INTO watch_progress (user_id, video_id, watch_time_seconds, duration_seconds, completion_percentage, last_seen)
VALUES ($1, $2, $3, $4, $5, now())
ON CONFLICT (user_id, video_id) DO UPDATE SET
  watch_time_seconds = EXCLUDED.watch_time_seconds,
  duration_seconds = EXCLUDED.duration_seconds,
  completion_percentage = EXCLUDED.completion_percentage,
  last_seen = now()`, rec.UserID, rec.VideoID, rec.WatchTimeSec, rec.DurationSec, rec.CompletionPct)
	if err != nil {
		return fmt.Errorf("upsert watch progress: %w", err)
	}
	if !exists {
		if _, err := tx.Exec(ctx, `UPDATE videos SET views = views + 1, updated_at = now() WHERE video_id = $1`, rec.VideoID); err != nil {
			return fmt.Errorf("increment unique view: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit watch progress: %w", err)
	}
	return nil
}

func (s *PostgresStore) GetRecommendations(ctx context.Context) ([]VideoMetaData, error) {
	rows, err := s.pool.Query(ctx, `
SELECT video_id, title, views, score, thumbnail
FROM videos
ORDER BY score DESC, views DESC, updated_at DESC
LIMIT 50`)
	if err != nil {
		return nil, fmt.Errorf("query recommendations: %w", err)
	}
	defer rows.Close()

	items := make([]VideoMetaData, 0)
	for rows.Next() {
		var item VideoMetaData
		if err := rows.Scan(&item.VideoID, &item.Title, &item.Views, &item.Score, &item.Thumbnail); err != nil {
			return nil, fmt.Errorf("scan recommendation: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate recommendations: %w", err)
	}
	return items, nil
}
