package storage

import (
	"os"
	"path/filepath"
)

type Storage struct {
	baseDir string
}

func NewStorage(baseDir string) *Storage {
	return &Storage{baseDir: baseDir}
}

func Default() *Storage {
	baseDir := os.Getenv("ASSETS_DIR")
	if baseDir == "" {
		baseDir = "assets"
		if _, err := os.Stat(baseDir); os.IsNotExist(err) {
			parentAssets := filepath.Join("..", "assets")
			if _, err := os.Stat(parentAssets); err == nil {
				baseDir = parentAssets
			}
		}
	}
	return NewStorage(baseDir)
}

func (s *Storage) RawDir() string {
	dir := filepath.Join(s.baseDir, "raw")
	_ = os.MkdirAll(dir, 0755)
	return dir
}

func (s *Storage) ThumbnailDir() string {
	dir := filepath.Join(s.baseDir, "thumbnails")
	_ = os.MkdirAll(dir, 0755)
	return dir
}

func (s *Storage) HLSDir(videoID string) string {
	dir := filepath.Join(s.baseDir, "hls", videoID)
	_ = os.MkdirAll(dir, 0755)
	return dir
}

func (s *Storage) RawFilePath(videoID, ext string) string {
	return filepath.Join(s.RawDir(), videoID+ext)
}

func (s *Storage) ThumbnailPath(videoID string) string {
	return filepath.Join(s.ThumbnailDir(), videoID+".jpg")
}

func (s *Storage) MasterPlaylistPath(videoID string) string {
	return filepath.Join(s.HLSDir(videoID), "master.m3u8")
}