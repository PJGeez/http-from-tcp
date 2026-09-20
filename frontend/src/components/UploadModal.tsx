import React, { useRef, useState } from 'react';
import { API } from '../services/api';
import { UploadResponse } from '../types';
import { X, UploadCloud, FileVideo } from 'lucide-react';

interface Props {
  isOpen: boolean;
  onClose: () => void;
  onUploadSuccess: (res: UploadResponse) => void;
  onStepUpdate: (stepId: string, status: 'idle' | 'active' | 'success' | 'error', detail: string) => void;
}

export const UploadModal: React.FC<Props> = ({
  isOpen,
  onClose,
  onUploadSuccess,
  onStepUpdate,
}) => {
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [status, setStatus] = useState<string>('');
  const [progress, setProgress] = useState<number>(0);
  const [isUploading, setIsUploading] = useState<boolean>(false);

  if (!isOpen) return null;

  const pollForTranscodingReadiness = async (videoId: string): Promise<void> => {
    const maxRetries = 120;
    for (let i = 0; i < maxRetries; i++) {
      const job = await API.getVideoJobStatus(videoId);
      if (job.status === 'ready') return;
      if (job.status === 'failed') {
        throw new Error(job.error_message || 'Transcoding failed on the worker.');
      }
      if (job.status === 'processing') {
        setStatus('Transcoder worker is generating HLS variants...');
      }
      await new Promise((r) => setTimeout(r, 1000));
    }
    throw new Error('Transcoding is still running. Check the job status and try again shortly.');
  };

  const processFile = async (file: File) => {
    setIsUploading(true);
    setStatus(`Ingesting ${file.name} to Upload Service...`);
    setProgress(25);

    // Step 1: Upload Service
    onStepUpdate('upload', 'active', `POST /api/videos/upload (File: ${file.name}, Size: ${(file.size / 1024 / 1024).toFixed(1)}MB)`);

    try {
      const res = await API.uploadVideo(file);

      onStepUpdate('upload', 'success', `Saved to assets/raw/${res.video_id}.mp4 (${(res.size_bytes / 1024 / 1024).toFixed(1)}MB)`);
      setProgress(50);

      // Step 2: PubSub Event
      onStepUpdate('pubsub', 'active', `Topic: video.upload.queued | Event ID: ${res.video_id}`);
      onStepUpdate('pubsub', 'success', `Durably queued in JetStream: ${res.video_id}`);
      setProgress(75);

      // Step 3: FFmpeg Transcoding
      onStepUpdate('transcode', 'active', `FFmpeg building 1080p, 720p, 480p playlists & poster thumbnail`);
      setStatus('FFmpeg multi-bitrate HLS transcoding in progress... (takes ~15-30s)');

      await pollForTranscodingReadiness(res.video_id);

      onStepUpdate('transcode', 'success', `Extracted thumbnail & generated .ts media segments`);
      setProgress(100);

      // Step 4: Completion
      onStepUpdate('success', 'success', `Published video.transcoded.success`);
      onStepUpdate('stream', 'active', `Ready for playback: /stream/${res.video_id}/master.m3u8`);

      setStatus(`✅ Ingestion & Transcoding Complete! Playing ${res.video_id}...`);

      setTimeout(() => {
        setIsUploading(false);
        setProgress(0);
        setStatus('');
        onUploadSuccess(res);
        onClose();
      }, 1500);
    } catch (e: any) {
      setIsUploading(false);
      setStatus(`❌ Error: ${e.message}`);
      onStepUpdate('upload', 'error', e.message);
    }
  };

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files && e.target.files.length > 0) {
      processFile(e.target.files[0]);
    }
  };

  return (
    <div className="fixed inset-0 bg-black/80 backdrop-blur-md z-[100] flex items-center justify-center p-4">
      <div className="bg-[#181818] border border-[#2b2b2b] rounded-2xl w-full max-w-lg p-6 shadow-2xl">
        <div className="flex items-center justify-between pb-4 border-b border-[#2b2b2b]">
          <h3 className="font-bold text-lg text-white flex items-center gap-2">
            <FileVideo className="w-5 h-5 text-red-500" />
            Ingest MP4 Video Stream
          </h3>
          <button
            onClick={onClose}
            className="p-1 text-gray-400 hover:text-white rounded-lg transition-colors"
          >
            <X className="w-6 h-6" />
          </button>
        </div>

        <div
          onClick={() => !isUploading && fileInputRef.current?.click()}
          className={`mt-6 border-2 border-dashed border-[#3b3b3b] hover:border-red-500/60 rounded-xl p-8 text-center bg-black/30 cursor-pointer transition-all ${
            isUploading ? 'opacity-50 pointer-events-none' : ''
          }`}
        >
          <UploadCloud className="w-12 h-12 text-gray-400 mx-auto mb-3" />
          <div className="font-bold text-sm text-white mb-1">Click or Drag & Drop MP4 Video</div>
          <div className="text-xs text-gray-400">Streamed directly to raw storage (Up to 500MB)</div>
          <input
            ref={fileInputRef}
            type="file"
            accept="video/mp4"
            onChange={handleFileChange}
            className="hidden"
          />
        </div>

        {status && (
          <div className="mt-4 text-xs font-mono text-gray-300 bg-black/40 p-3 rounded-lg border border-white/5">
            {status}
          </div>
        )}

        {progress > 0 && (
          <div className="mt-3 w-full bg-[#262626] rounded-full h-2 overflow-hidden">
            <div
              className="bg-red-600 h-full transition-all duration-300"
              style={{ width: `${progress}%` }}
            />
          </div>
        )}
      </div>
    </div>
  );
};
