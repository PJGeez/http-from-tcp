export interface VideoMetadata {
  video_id: string;
  title: string;
  views: number;
  score: number;
  thumbnail: string;
}

export interface UploadResponse {
  video_id: string;
  filename: string;
  raw_path: string;
  size_bytes: number;
  status: string;
  message: string;
}

export interface PipelineStep {
  id: string;
  stepNumber: number;
  title: string;
  service: string;
  detail: string;
  status: 'idle' | 'active' | 'success' | 'error';
  timestamp?: string;
}
