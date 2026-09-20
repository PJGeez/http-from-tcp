import { UploadResponse, VideoJobStatus, VideoMetadata } from '../types';

export const API = {
  // 1. Upload Video Stream
  async uploadVideo(file: File): Promise<UploadResponse> {
    const formData = new FormData();
    formData.append('file', file);

    const response = await fetch('/api/videos/upload', {
      method: 'POST',
      body: formData,
    });

    if (!response.ok) {
      const err = await response.json().catch(() => ({ message: 'Upload failed' }));
      throw new Error(err.message || 'Upload failed');
    }

    return await response.json();
  },

  // 2. Fetch Video Recommendations
  async getRecommendations(): Promise<VideoMetadata[]> {
    try {
      const res = await fetch('/api/recommendations');
      if (!res.ok) return [];
      const data = await res.json();
      return data.recommendations || [];
    } catch (e) {
      console.warn('Failed to fetch recommendations:', e);
      return [];
    }
  },

  async getVideoJobStatus(videoId: string): Promise<VideoJobStatus> {
    const response = await fetch(`/api/videos/${encodeURIComponent(videoId)}/status`);
    if (!response.ok) {
      throw new Error('Unable to read transcoding status');
    }
    return response.json();
  },

  // 3. Send Watch Progress Heartbeat
  async sendWatchProgress(videoId: string, userId: string, watchTime: number, duration: number): Promise<void> {
    try {
      await fetch('/api/analytics/watch-progress', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          video_id: videoId,
          user_id: userId,
          watch_time_seconds: watchTime,
          duration_seconds: duration,
        }),
      });
    } catch (e) {
      // Silent heartbeat fallback
    }
  },

  // 4. Fetch Default Video Asset (assets/vim.mp4)
  async fetchDefaultVideoBlob(): Promise<Blob> {
    const res = await fetch('/assets/vim.mp4');
    if (!res.ok) throw new Error('Default asset vim.mp4 unavailable');
    return await res.blob();
  },

  // 5. Gateway Health Check
  async getGatewayHealth(): Promise<any> {
    try {
      const res = await fetch('/api/gateway/health');
      if (!res.ok) return null;
      return await res.json();
    } catch (e) {
      return null;
    }
  }
};
