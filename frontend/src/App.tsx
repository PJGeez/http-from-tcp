import { useEffect, useState } from 'react';
import { Header } from './components/Header';
import { BackendPipelineVisualizer } from './components/BackendPipelineVisualizer';
import { VideoGrid } from './components/VideoGrid';
import { VideoPlayerModal } from './components/VideoPlayerModal';
import { UploadModal } from './components/UploadModal';
import { API } from './services/api';
import { PipelineStep, UploadResponse, VideoMetadata } from './types';
import { Play, Sparkles } from 'lucide-react';

const initialSteps: PipelineStep[] = [
  { id: 'upload', stepNumber: 1, title: 'REST Ingestion', service: 'Upload Service :8081', detail: 'POST /api/videos/upload -> assets/raw/', status: 'idle' },
  { id: 'pubsub', stepNumber: 2, title: 'PubSub Event Bus', service: 'internal/pubsub', detail: 'Topic: video.upload.queued', status: 'idle' },
  { id: 'transcode', stepNumber: 3, title: 'FFmpeg Transcoder', service: 'Worker :8082', detail: 'Extracts thumbnail & 1080p/720p/480p HLS', status: 'idle' },
  { id: 'success', stepNumber: 4, title: 'Event Completion', service: 'internal/pubsub', detail: 'Topic: video.transcoded.success', status: 'idle' },
  { id: 'stream', stepNumber: 5, title: 'HLS Stream Service', service: 'Stream Service :8083', detail: 'GET /stream/{id}/master.m3u8 (TTL Cache)', status: 'idle' },
  { id: 'analytics', stepNumber: 6, title: 'Watch Telemetry', service: 'Analytics :8084', detail: 'POST /api/analytics/watch-progress', status: 'idle' }
];

export function App() {
  const [steps, setSteps] = useState<PipelineStep[]>(initialSteps);
  const [videos, setVideos] = useState<VideoMetadata[]>([]);
  const [playingVideo, setPlayingVideo] = useState<{ id: string; title: string } | null>(null);
  const [isUploadOpen, setIsUploadOpen] = useState<boolean>(false);

  const resetPipeline = () => {
    setSteps(initialSteps.map(s => ({ ...s, status: 'idle', timestamp: undefined })));
  };

  const updateStep = (id: string, status: 'idle' | 'active' | 'success' | 'error', detail: string) => {
    setSteps((prev) =>
      prev.map((step) => (step.id === id ? { ...step, status, detail, timestamp: new Date().toLocaleTimeString() } : step))
    );
  };

  const pollForTranscodingReadiness = async (videoId: string): Promise<void> => {
    const maxRetries = 120;
    for (let i = 0; i < maxRetries; i++) {
      const job = await API.getVideoJobStatus(videoId);
      if (job.status === 'ready') return;
      if (job.status === 'failed') {
        throw new Error(job.error_message || 'Transcoding failed on the worker.');
      }
      if (job.status === 'processing') {
        updateStep('transcode', 'active', 'Worker is transcoding 1080p, 720p, and 480p HLS variants');
      }
      await new Promise((r) => setTimeout(r, 1000));
    }
    throw new Error('Transcoding is still running. Check the job status and try again shortly.');
  };

  const loadVideos = async () => {
    const list = await API.getRecommendations();
    if (list.length === 0) {
      setVideos([
        {
          video_id: 'sample_demo',
          title: 'HTTP/3 HLS Streaming Demo',
          views: 1520,
          score: 9.8,
          thumbnail: '/assets/thumbnails/hero.jpg',
        },
      ]);
    } else {
      setVideos(list);
    }
  };

  useEffect(() => {
    loadVideos();
  }, []);

  const handlePlayStream = (id: string, title: string) => {
    setPlayingVideo({ id, title });

    // Mark playback and telemetry steps active
    updateStep('stream', 'active', `Streaming /stream/${id}/master.m3u8`);
    updateStep('analytics', 'active', `Telemetry Heartbeat Listening for ${id}`);

    setTimeout(() => {
      updateStep('stream', 'success', `Serving /stream/${id}/master.m3u8 (Cache HIT/MISS)`);
      updateStep('analytics', 'success', `Recording watch telemetry for ${id}`);
    }, 1500);
  };

  const handleQuickUpload = async () => {
    resetPipeline();
    setIsUploadOpen(true);
    updateStep('upload', 'active', 'Fetching assets/vim.mp4...');

    try {
      const blob = await API.fetchDefaultVideoBlob();
      const file = new File([blob], 'vim.mp4', { type: 'video/mp4' });

      updateStep('upload', 'active', `POST /api/videos/upload (File: vim.mp4, Size: ${(file.size / 1024 / 1024).toFixed(1)}MB)`);
      const res = await API.uploadVideo(file);

      updateStep('upload', 'success', `Ingested to assets/raw/${res.video_id}.mp4`);
      updateStep('pubsub', 'active', `Dispatched event: video.upload.queued`);

      updateStep('pubsub', 'success', `Durably queued in JetStream: ${res.video_id}`);
      updateStep('transcode', 'active', `Waiting for the transcoder worker to claim the job`);

      await pollForTranscodingReadiness(res.video_id);

      updateStep('transcode', 'success', `Generated master.m3u8 & poster thumbnail`);
      updateStep('success', 'success', `Video ${res.video_id} ready to stream`);

      setIsUploadOpen(false);
      await loadVideos();
      handlePlayStream(res.video_id, res.filename);
    } catch (e: any) {
      updateStep('upload', 'error', e.message);
    }
  };

  return (
    <div className="min-h-screen bg-[#141414] text-white">
      <Header
        onOpenUpload={() => {
          resetPipeline();
          setIsUploadOpen(true);
        }}
        onQuickUpload={handleQuickUpload}
      />

      {/* Netflix Hero Banner */}
      <div className="relative h-[75vh] min-h-[500px] bg-cover bg-center flex items-center px-8" style={{ backgroundImage: "url('/assets/thumbnails/hero.jpg')" }}>
        <div className="absolute inset-0 bg-gradient-to-r from-black/90 via-black/50 to-transparent" />
        <div className="absolute inset-0 bg-gradient-to-t from-[#141414] via-transparent to-transparent" />

        <div className="relative z-10 max-w-2xl mt-12">
          <div className="flex items-center gap-3 text-xs font-bold text-emerald-400 mb-3">
            <Sparkles className="w-4 h-4" /> 99% Match
            <span className="px-1.5 py-0.5 border border-gray-600 text-gray-300 rounded text-[10px]">2026</span>
            <span className="px-1.5 py-0.5 border border-gray-600 text-gray-300 rounded text-[10px]">HTTP/3 QUIC</span>
          </div>

          <h1 className="text-5xl font-black tracking-tight mb-4 text-white drop-shadow-lg">
            PROJECT: KRONOS
          </h1>

          <p className="text-base text-gray-300 mb-6 leading-relaxed drop-shadow">
            Adaptive HLS streaming powered by Go microservices, durable JetStream jobs, PostgreSQL state, QUIC-capable transport, and automated FFmpeg transcoding.
          </p>

          <div className="flex items-center gap-4">
            <button
              onClick={() => handlePlayStream('sample_demo', 'HTTP/3 HLS Streaming Demo')}
              className="px-6 py-3 rounded-lg bg-white hover:bg-gray-200 text-black font-bold text-sm flex items-center gap-2 transition-all shadow-xl"
            >
              <Play className="w-5 h-5 fill-current" /> Play Stream
            </button>
          </div>
        </div>
      </div>

      {/* Main Content Area */}
      <main className="px-8 -mt-20 relative z-20 space-y-12 pb-16">
        {/* Step-by-Step Backend Execution Visualizer */}
        <BackendPipelineVisualizer steps={steps} />

        {/* Video Catalog Row */}
        <div>
          <h3 className="text-xl font-bold mb-4 text-white flex items-center gap-2">
            🔥 Trending Now & Recommended Streams
          </h3>
          <VideoGrid videos={videos} onSelect={(v) => handlePlayStream(v.video_id, v.title)} />
        </div>
      </main>

      {/* Modals */}
      <VideoPlayerModal
        videoId={playingVideo?.id || null}
        title={playingVideo?.title || ''}
        onClose={() => setPlayingVideo(null)}
      />

      <UploadModal
        isOpen={isUploadOpen}
        onClose={() => setIsUploadOpen(false)}
        onUploadSuccess={(res: UploadResponse) => {
          loadVideos();
          handlePlayStream(res.video_id, res.filename);
        }}
        onStepUpdate={updateStep}
      />
    </div>
  );
}

export default App;
