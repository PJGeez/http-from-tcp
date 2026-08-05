import React from 'react';
import { VideoMetadata } from '../types';
import { Play } from 'lucide-react';

interface Props {
  videos: VideoMetadata[];
  onSelect: (item: VideoMetadata) => void;
}

export const VideoGrid: React.FC<Props> = ({ videos, onSelect }) => {
  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-6">
      {videos.map((item) => (
        <div
          key={item.video_id}
          onClick={() => onSelect(item)}
          className="group bg-[#181818] border border-[#2b2b2b] rounded-xl overflow-hidden cursor-pointer hover:scale-105 hover:border-white/30 hover:shadow-2xl transition-all duration-300"
        >
          <div className="relative aspect-video bg-[#262626] overflow-hidden">
            <img
              src={item.thumbnail || '/assets/thumbnails/hero.jpg'}
              alt={item.title}
              className="w-full h-full object-cover group-hover:opacity-80 transition-opacity"
              onError={(e) => {
                (e.target as HTMLImageElement).src = '/assets/thumbnails/hero.jpg';
              }}
            />
            <div className="absolute inset-0 bg-black/40 opacity-0 group-hover:opacity-100 flex items-center justify-center transition-opacity">
              <div className="w-12 h-12 rounded-full bg-red-600 flex items-center justify-center text-white shadow-lg shadow-red-950/60">
                <Play className="w-6 h-6 fill-current ml-0.5" />
              </div>
            </div>
          </div>

          <div className="p-4">
            <h4 className="font-bold text-sm text-white truncate mb-1">{item.title}</h4>
            <div className="flex items-center justify-between text-xs text-gray-400 font-mono">
              <span>{item.views || 1} views</span>
              <span className="text-emerald-400 font-bold">★ {item.score || 9.5}</span>
            </div>
          </div>
        </div>
      ))}
    </div>
  );
};
