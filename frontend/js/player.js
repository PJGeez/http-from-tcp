// StreamPulse HLS Player Controller
class StreamPlayer {
  constructor() {
    this.video = document.getElementById('main-video');
    this.modal = document.getElementById('player-modal');
    this.titleEl = document.getElementById('player-title');
    this.qualitySelect = document.getElementById('player-quality');
    this.statusEl = document.getElementById('player-status');
    this.hls = null;
    this.activeVideoId = null;
    this.telemetryInterval = null;

    this.initEvents();
  }

  initEvents() {
    document.getElementById('close-player').addEventListener('click', () => this.close());
    
    this.qualitySelect.addEventListener('change', (e) => {
      if (this.hls) {
        this.hls.currentLevel = parseInt(e.target.value, 10);
      }
    });
  }

  loadStream(videoId, title) {
    this.activeVideoId = videoId;
    this.titleEl.textContent = title || `Stream ${videoId}`;
    this.statusEl.textContent = `Streaming /stream/${videoId}/master.m3u8`;

    const masterUrl = `/stream/${videoId}/master.m3u8`;

    if (this.hls) {
      this.hls.destroy();
    }

    this.modal.classList.add('open');

    if (Hls.isSupported()) {
      this.hls = new Hls({
        enableWorker: true,
        lowLatencyMode: true
      });

      this.hls.loadSource(masterUrl);
      this.hls.attachMedia(this.video);

      this.hls.on(Hls.Events.MANIFEST_PARSED, (e, data) => {
        this.qualitySelect.innerHTML = '<option value="-1">Auto (Adaptive)</option>';
        data.levels.forEach((lvl, idx) => {
          const opt = document.createElement('option');
          opt.value = idx;
          opt.textContent = `${lvl.height}p (${Math.round(lvl.bitrate / 1000)} kbps)`;
          this.qualitySelect.appendChild(opt);
        });
        this.video.play().catch(() => {});
      });

      this.hls.on(Hls.Events.ERROR, (e, data) => {
        if (data.fatal) {
          this.statusEl.textContent = `Stream Error: ${data.type}`;
        }
      });
    } else if (this.video.canPlayType('application/vnd.apple.mpegurl')) {
      this.video.src = masterUrl;
      this.video.play().catch(() => {});
    }

    this.startTelemetry();
  }

  startTelemetry() {
    this.stopTelemetry();
    this.telemetryInterval = setInterval(() => {
      if (!this.activeVideoId || this.video.paused || !this.video.duration) return;
      API.sendWatchProgress(
        this.activeVideoId,
        'user_netflix_ui',
        this.video.currentTime,
        this.video.duration
      );
    }, 5000);
  }

  stopTelemetry() {
    if (this.telemetryInterval) {
      clearInterval(this.telemetryInterval);
      this.telemetryInterval = null;
    }
  }

  close() {
    this.video.pause();
    this.stopTelemetry();
    if (this.hls) {
      this.hls.destroy();
      this.hls = null;
    }
    this.modal.classList.remove('open');
  }
}

window.StreamPlayer = StreamPlayer;
