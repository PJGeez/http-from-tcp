package transcoder_test

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"httpfromtcp/internal/ffmpeg"
	"httpfromtcp/internal/pubsub"
	"httpfromtcp/internal/storage"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStorageAbstraction(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "storage_test")
	require.NoError(t, err)
	defer func() { _ = os.RemoveAll(tempDir) }()

	store := storage.NewStorage(tempDir)

	assert.Equal(t, filepath.Join(tempDir, "raw"), store.RawDir())
	assert.Equal(t, filepath.Join(tempDir, "thumbnails"), store.ThumbnailDir())
	assert.Equal(t, filepath.Join(tempDir, "hls", "vid_123"), store.HLSDir("vid_123"))

	assert.Equal(t, filepath.Join(tempDir, "raw", "vid_123.mp4"), store.RawFilePath("vid_123", ".mp4"))
	assert.Equal(t, filepath.Join(tempDir, "thumbnails", "vid_123.jpg"), store.ThumbnailPath("vid_123"))
	assert.Equal(t, filepath.Join(tempDir, "hls", "vid_123", "master.m3u8"), store.MasterPlaylistPath("vid_123"))
}

func TestHLSManifestGeneration(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "ffmpeg_hls_test")
	require.NoError(t, err)
	defer func() { _ = os.RemoveAll(tempDir) }()

	// Create dummy input file
	dummyRaw := filepath.Join(tempDir, "test_input.mp4")
	err = os.WriteFile(dummyRaw, []byte("fake mp4 payload"), 0644)
	require.NoError(t, err)

	hlsOut := filepath.Join(tempDir, "hls_output")
	engine := ffmpeg.NewTranscoder()

	err = engine.TranscodeHLS(dummyRaw, hlsOut)
	require.NoError(t, err)

	// Check master playlist file created
	masterPath := filepath.Join(hlsOut, "master.m3u8")
	content, err := os.ReadFile(masterPath)
	require.NoError(t, err)

	assert.Contains(t, string(content), "#EXTM3U")
	assert.Contains(t, string(content), "1080p/index.m3u8")
	assert.Contains(t, string(content), "720p/index.m3u8")
	assert.Contains(t, string(content), "480p/index.m3u8")
}

func TestTranscoderWorkerEventFlow(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "worker_event_test")
	require.NoError(t, err)
	defer func() { _ = os.RemoveAll(tempDir) }()

	var wg sync.WaitGroup
	wg.Add(1)
	var successEvent pubsub.VideoUploadEvent

	// Subscribe to video.transcoded.success
	pubsub.Default().Subscribe("video.transcoded.success", func(ev pubsub.VideoUploadEvent) error {
		successEvent = ev
		wg.Done()
		return nil
	})

	// Simulate worker processing
	dummyRaw := filepath.Join(tempDir, "input.mp4")
	_ = os.WriteFile(dummyRaw, []byte("dummy raw video"), 0644)

	job := pubsub.VideoUploadEvent{
		ID:         "vid_test_99",
		Filename:   "input.mp4",
		RawPath:    dummyRaw,
		SizeBytes:  15,
		UploadedAt: time.Now(),
		Status:     "queued",
	}

	engine := ffmpeg.NewTranscoder()
	hlsDir := filepath.Join(tempDir, "hls", job.ID)
	err = engine.TranscodeHLS(job.RawPath, hlsDir)
	require.NoError(t, err)

	pubsub.Default().Publish("video.transcoded.success", pubsub.VideoUploadEvent{
		ID:         job.ID,
		Filename:   job.Filename,
		RawPath:    job.RawPath,
		SizeBytes:  job.SizeBytes,
		UploadedAt: job.UploadedAt,
		Status:     "transcoded",
	})

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		assert.Equal(t, "vid_test_99", successEvent.ID)
		assert.Equal(t, "transcoded", successEvent.Status)
	case <-time.After(1 * time.Second):
		t.Fatal("timed out waiting for video.transcoded.success event")
	}
}
