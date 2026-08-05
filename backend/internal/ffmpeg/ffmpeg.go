package ffmpeg

import (
	//"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type Transcoder struct {
	ffmpegPath string
}

func NewTranscoder() *Transcoder {
	path, err := exec.LookPath("ffmpeg")
	if err != nil {
		path = "ffmpeg"
	}
	return &Transcoder{ffmpegPath: path}
}

// ExtractThumbnail extracts a single frame at 1 sec as a poster image
func (t *Transcoder) ExtractThumbnail(rawPath, outThumbnailPath string) error {
	_ = os.MkdirAll(filepath.Dir(outThumbnailPath), 0755)
	cmd := exec.Command(t.ffmpegPath,
		"-y",
		"-ss", "00:00:01",
		"-i", rawPath,
		"-vframes", "1",
		"-q:v", "2",
		outThumbnailPath,
	)
	return cmd.Run()
}

// TranscodeHLS converts raw video to multi-bitrate HLS (1080p, 720p, 480p) + master.m3u8
func (t *Transcoder) TranscodeHLS(rawPath, hlsOutputDir string) error {
	if err := os.MkdirAll(hlsOutputDir, 0755); err != nil {
		return err
	}

	// Create subdirectories for quality variants
	resolutions := []string{"1080p", "720p", "480p"}
	for _, res := range resolutions {
		_ = os.MkdirAll(filepath.Join(hlsOutputDir, res), 0755)
	}

	// 1. Transcode 1080p
	cmd1080 := exec.Command(t.ffmpegPath,
		"-y", "-i", rawPath,
		"-vf", "scale=w=1920:h=1080:force_original_aspect_ratio=decrease",
		"-c:v", "libx264", "-b:v", "5000k", "-maxrate", "5350k", "-bufsize", "7500k",
		"-c:a", "aac", "-b:a", "192k",
		"-hls_time", "6", "-hls_playlist_type", "vod",
		"-hls_segment_filename", filepath.Join(hlsOutputDir, "1080p", "segment_%03d.ts"),
		filepath.Join(hlsOutputDir, "1080p", "index.m3u8"),
	)
	_ = cmd1080.Run()

	// 2. Transcode 720p
	cmd720 := exec.Command(t.ffmpegPath,
		"-y", "-i", rawPath,
		"-vf", "scale=w=1280:h=720:force_original_aspect_ratio=decrease",
		"-c:v", "libx264", "-b:v", "2800k", "-maxrate", "2996k", "-bufsize", "4200k",
		"-c:a", "aac", "-b:a", "128k",
		"-hls_time", "6", "-hls_playlist_type", "vod",
		"-hls_segment_filename", filepath.Join(hlsOutputDir, "720p", "segment_%03d.ts"),
		filepath.Join(hlsOutputDir, "720p", "index.m3u8"),
	)
	_ = cmd720.Run()

	// 3. Transcode 480p
	cmd480 := exec.Command(t.ffmpegPath,
		"-y", "-i", rawPath,
		"-vf", "scale=w=854:h=480:force_original_aspect_ratio=decrease",
		"-c:v", "libx264", "-b:v", "1400k", "-maxrate", "1498k", "-bufsize", "2100k",
		"-c:a", "aac", "-b:a", "96k",
		"-hls_time", "6", "-hls_playlist_type", "vod",
		"-hls_segment_filename", filepath.Join(hlsOutputDir, "480p", "segment_%03d.ts"),
		filepath.Join(hlsOutputDir, "480p", "index.m3u8"),
	)
	_ = cmd480.Run()

	// 4. Generate master.m3u8 manifest
	masterContent := `#EXTM3U
    #EXT-X-VERSION:3

    #EXT-X-STREAM-INF:BANDWIDTH=5000000,RESOLUTION=1920x1080
    1080p/index.m3u8

    #EXT-X-STREAM-INF:BANDWIDTH=2800000,RESOLUTION=1280x720
    720p/index.m3u8

    #EXT-X-STREAM-INF:BANDWIDTH=1400000,RESOLUTION=854x480
    480p/index.m3u8
    `
	masterPath := filepath.Join(hlsOutputDir, "master.m3u8")
	return os.WriteFile(masterPath, []byte(masterContent), 0644)
}
