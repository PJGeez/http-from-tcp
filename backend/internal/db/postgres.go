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

type VideoJob struct {
	VideoID      string     `json:"video_id"`
	Filename     string     `json:"filename"`
	RawPath      string     `json:"raw_path"`
	SizeBytes    int64      `json:"size_bytes"`
	Status       string     `json:"status"`
	ErrorMessage string     `json:"error_message,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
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
CREATE TABLE IF NOT EXISTS video_jobs (
  video_id TEXT PRIMARY KEY REFERENCES videos(video_id) ON DELETE CASCADE,
  filename TEXT NOT NULL,
  raw_path TEXT NOT NULL,
  size_bytes BIGINT NOT NULL CHECK (size_bytes >= 0),
  status TEXT NOT NULL CHECK (status IN ('queued', 'processing', 'ready', 'failed')),
  error_message TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  started_at TIMESTAMPTZ,
  completed_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS video_jobs_status_idx ON video_jobs (status, created_at);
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

func (s *PostgresStore) CreateVideoJob(ctx context.Context, job VideoJob) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin create job transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
INSERT INTO videos (video_id, title, thumbnail)
VALUES ($1, $2, $3)
ON CONFLICT (video_id) DO NOTHING`, job.VideoID, job.Filename, "/assets/thumbnails/"+job.VideoID+".jpg")
	if err != nil {
		return fmt.Errorf("create video metadata: %w", err)
	}
	_, err = tx.Exec(ctx, `
INSERT INTO video_jobs (video_id, filename, raw_path, size_bytes, status)
VALUES ($1, $2, $3, $4, 'queued')`, job.VideoID, job.Filename, job.RawPath, job.SizeBytes)
	if err != nil {
		return fmt.Errorf("create video job: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit video job: %w", err)
	}
	return nil
}

func (s *PostgresStore) MarkJobProcessing(ctx context.Context, videoID string) error {
	command, err := s.pool.Exec(ctx, `
UPDATE video_jobs
SET status = 'processing', started_at = COALESCE(started_at, now()), error_message = NULL
WHERE video_id = $1 AND status IN ('queued', 'processing')`, videoID)
	if err != nil {
		return fmt.Errorf("mark job processing: %w", err)
	}
	if command.RowsAffected() == 0 {
		return fmt.Errorf("mark job processing: job %q is not queued", videoID)
	}
	return nil
}

func (s *PostgresStore) MarkJobReady(ctx context.Context, videoID string) error {
	command, err := s.pool.Exec(ctx, `
UPDATE video_jobs SET status = 'ready', completed_at = now(), error_message = NULL WHERE video_id = $1`, videoID)
	if err != nil {
		return fmt.Errorf("mark job ready: %w", err)
	}
	if command.RowsAffected() == 0 {
		return fmt.Errorf("mark job ready: job %q not found", videoID)
	}
	return nil
}

func (s *PostgresStore) MarkJobFailed(ctx context.Context, videoID, message string) error {
	_, err := s.pool.Exec(ctx, `
UPDATE video_jobs SET status = 'failed', completed_at = now(), error_message = $2 WHERE video_id = $1`, videoID, message)
	if err != nil {
		return fmt.Errorf("mark job failed: %w", err)
	}
	return nil
}

func (s *PostgresStore) GetVideoJob(ctx context.Context, videoID string) (VideoJob, error) {
	var job VideoJob
	err := s.pool.QueryRow(ctx, `
SELECT video_id, filename, raw_path, size_bytes, status, COALESCE(error_message, ''), created_at, started_at, completed_at
FROM video_jobs WHERE video_id = $1`, videoID).Scan(
		&job.VideoID, &job.Filename, &job.RawPath, &job.SizeBytes, &job.Status, &job.ErrorMessage,
		&job.CreatedAt, &job.StartedAt, &job.CompletedAt,
	)
	if err != nil {
		return VideoJob{}, fmt.Errorf("get video job: %w", err)
	}
	return job, nil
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
