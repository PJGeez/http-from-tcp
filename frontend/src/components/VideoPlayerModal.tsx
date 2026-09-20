import React, { useEffect, useRef, useState } from 'react';
import Hls from 'hls.js';
import { API } from '../services/api';
import { X, ShieldCheck, Settings } from 'lucide-react';

interface Props {
  videoId: string | null;
  title: string;
  onClose: () => void;
}

export const VideoPlayerModal: React.FC<Props> = ({ videoId, title, onClose }) => {
  const videoRef = useRef<HTMLVideoElement>(null);
  const [levels, setLevels] = useState<{ id: number; height: number; bitrate: number }[]>([]);
  const [currentLevel, setCurrentLevel] = useState<number>(-1);
  const [statusMsg, setStatusMsg] = useState<string>('Connecting to Stream...');
  const hlsRef = useRef<Hls | null>(null);

  useEffect(() => {
    if (!videoId || !videoRef.current) return;

    const masterUrl = `/stream/${videoId}/master.m3u8`;
    setStatusMsg(`Streaming /stream/${videoId}/master.m3u8`);

    if (hlsRef.current) {
      hlsRef.current.destroy();
    }

    if (Hls.isSupported()) {
      const hls = new Hls({ enableWorker: true, lowLatencyMode: true });
      hlsRef.current = hls;

      hls.loadSource(masterUrl);
      hls.attachMedia(videoRef.current);

      hls.on(Hls.Events.MANIFEST_PARSED, (_, data) => {
        const lvlList = data.levels.map((lvl, idx) => ({
          id: idx,
          height: lvl.height,
          bitrate: lvl.bitrate,
        }));
        setLevels(lvlList);
        videoRef.current?.play().catch(() => {});
      });

      hls.on(Hls.Events.ERROR, (_, data) => {
        if (data.fatal) {
          setStatusMsg(`Playback Error: ${data.type}`);
        }
      });
    } else if (videoRef.current.canPlayType('application/vnd.apple.mpegurl')) {
      videoRef.current.src = masterUrl;
      videoRef.current.play().catch(() => {});
    }

    // Telemetry heartbeat interval
    const interval = setInterval(() => {
      if (!videoRef.current || videoRef.current.paused || !videoRef.current.duration) return;
      API.sendWatchProgress(
        videoId,
        'user_react_player',
        videoRef.current.currentTime,
        videoRef.current.duration
      );
    }, 5000);

    return () => {
      clearInterval(interval);
      if (hlsRef.current) {
        hlsRef.current.destroy();
        hlsRef.current = null;
      }
    };
  }, [videoId]);

  if (!videoId) return null;

  const handleLevelChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    const val = parseInt(e.target.value, 10);
    setCurrentLevel(val);
    if (hlsRef.current) {
      hlsRef.current.currentLevel = val;
    }
  };

  return (
    <div className="fixed inset-0 bg-black/90 backdrop-blur-xl z-[100] flex items-center justify-center p-4">
      <div className="bg-[#141414] border border-[#2b2b2b] rounded-2xl w-full max-w-4xl overflow-hidden shadow-2xl">
        <div className="flex items-center justify-between px-6 py-4 border-b border-[#2b2b2b]">
          <div>
            <h3 className="font-bold text-lg text-white">{title}</h3>
            <p className="text-xs text-gray-400 font-mono mt-0.5">{statusMsg}</p>
          </div>
          <button
            onClick={onClose}
            className="p-2 text-gray-400 hover:text-white rounded-lg hover:bg-white/10 transition-colors"
          >
            <X className="w-6 h-6" />
          </button>
        </div>

        <div className="relative bg-black aspect-video">
          <video ref={videoRef} className="w-full h-full" controls autoPlay />
        </div>

        <div className="px-6 py-4 bg-[#181818] flex items-center justify-between border-t border-[#2b2b2b]">
          <div className="flex items-center gap-2 text-xs font-semibold text-indigo-400">
            <ShieldCheck className="w-4 h-4" />
            Adaptive HLS via API Gateway · HTTP/3 available on UDP :8443
          </div>

          <div className="flex items-center gap-2">
            <Settings className="w-4 h-4 text-gray-400" />
            <select
              value={currentLevel}
              onChange={handleLevelChange}
              className="bg-[#262626] text-xs font-semibold text-white border border-[#3b3b3b] rounded-md px-3 py-1.5 outline-none cursor-pointer"
            >
              <option value="-1">Auto (Adaptive)</option>
              {levels.map((lvl) => (
                <option key={lvl.id} value={lvl.id}>
                  {lvl.height}p ({Math.round(lvl.bitrate / 1000)} kbps)
                </option>
              ))}
            </select>
          </div>
        </div>
      </div>
    </div>
  );
};
