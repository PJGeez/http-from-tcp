package upload_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"httpfromtcp/internal/pubsub"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Helper upload handler simulating cmd/upload_service handler for tests
func makeUploadHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
			return
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"missing_file"}`))
			return
		}
		defer file.Close()

		rawDir := filepath.Join("assets", "raw")
		_ = os.MkdirAll(rawDir, 0755)

		outPath := filepath.Join(rawDir, "test_"+header.Filename)
		outFile, err := os.Create(outPath)
		if err != nil {
			http.Error(w, `{"error":"create_failed"}`, http.StatusInternalServerError)
			return
		}
		defer outFile.Close()

		buf := new(bytes.Buffer)
		_, _ = buf.ReadFrom(file)
		_, _ = outFile.Write(buf.Bytes())

		event := pubsub.VideoUploadEvent{
			ID:         "test_vid_1",
			Filename:   header.Filename,
			RawPath:    outPath,
			SizeBytes:  int64(buf.Len()),
			UploadedAt: time.Now(),
			Status:     "queued",
		}

		pubsub.Default().Publish("video.upload.queued", event)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"video_id":   "test_vid_1",
			"filename":   header.Filename,
			"size_bytes": buf.Len(),
			"status":     "queued",
		})
	}
}

func TestUploadMultipartFile(t *testing.T) {
	// Setup event subscription check
	var wg sync.WaitGroup
	wg.Add(1)
	var receivedEvent pubsub.VideoUploadEvent

	pubsub.Default().Subscribe("video.upload.queued", func(ev pubsub.VideoUploadEvent) error {
		receivedEvent = ev
		wg.Done()
		return nil
	})

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "demo_video.mp4")
	require.NoError(t, err)

	sampleContent := []byte("fake mp4 video binary stream content 1234567890")
	_, err = part.Write(sampleContent)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	req := httptest.NewRequest("POST", "/api/videos/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()

	handler := makeUploadHandler()
	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)

	var res map[string]interface{}
	err = json.Unmarshal(rec.Body.Bytes(), &res)
	require.NoError(t, err)

	assert.Equal(t, "test_vid_1", res["video_id"])
	assert.Equal(t, "demo_video.mp4", res["filename"])
	assert.Equal(t, "queued", res["status"])

	// Verify Event PubSub triggered
	doneChan := make(chan struct{})
	go func() {
		wg.Wait()
		close(doneChan)
	}()

	select {
	case <-doneChan:
		assert.Equal(t, "demo_video.mp4", receivedEvent.Filename)
		assert.Equal(t, "queued", receivedEvent.Status)
	case <-time.After(1 * time.Second):
		t.Fatal("timed out waiting for video.upload.queued event")
	}

	// Clean up created test file
	testFilePath := filepath.Join("assets", "raw", "test_demo_video.mp4")
	_ = os.Remove(testFilePath)
}

func TestUploadMissingFileField(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/videos/upload", nil)
	rec := httptest.NewRecorder()

	handler := makeUploadHandler()
	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
