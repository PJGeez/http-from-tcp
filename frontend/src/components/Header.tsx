import React from 'react';
import { Film, Zap, Upload, FileText, Activity } from 'lucide-react';

interface Props {
  onOpenUpload: () => void;
  onQuickUpload: () => void;
}

export const Header: React.FC<Props> = ({ onOpenUpload, onQuickUpload }) => {
  return (
    <nav className="fixed top-0 left-0 right-0 h-16 px-6 bg-[#141414]/90 backdrop-blur-md border-b border-[#2b2b2b] z-50 flex items-center justify-between">
      <div className="flex items-center gap-6">
        <a href="#" className="flex items-center gap-2 text-decoration-none">
          <Film className="w-8 h-8 text-red-600 fill-current" />
          <span className="text-2xl font-black tracking-tight text-red-600">STREAMPULSE</span>
          <span className="text-[10px] font-bold px-2 py-0.5 rounded bg-red-600/20 text-red-400 border border-red-600/40">
            HTTP/3 QUIC
          </span>
        </a>

        <div className="hidden md:flex items-center gap-6 text-sm">
          <a href="#" className="text-white font-semibold hover:text-red-500 transition-colors">Home</a>
          <a href="/swagger/" target="_blank" rel="noreferrer" className="text-gray-300 hover:text-white transition-colors flex items-center gap-1">
            <FileText className="w-4 h-4 text-amber-400" /> Swagger Docs
          </a>
          <a href="/metrics" target="_blank" rel="noreferrer" className="text-gray-300 hover:text-white transition-colors flex items-center gap-1">
            <Activity className="w-4 h-4 text-emerald-400" /> Prometheus
          </a>
        </div>
      </div>

      <div className="flex items-center gap-3">
        <button
          onClick={onQuickUpload}
          className="px-4 py-2 text-xs font-bold rounded-md bg-[#262626] hover:bg-[#333333] text-white border border-[#3b3b3b] transition-all flex items-center gap-1.5"
        >
          <Zap className="w-4 h-4 text-amber-400 fill-current" />
          Quick Upload (vim.mp4)
        </button>

        <button
          onClick={onOpenUpload}
          className="px-4 py-2 text-xs font-bold rounded-md bg-red-600 hover:bg-red-700 text-white transition-all flex items-center gap-1.5 shadow-lg shadow-red-950/40"
        >
          <Upload className="w-4 h-4" />
          Upload Video
        </button>
      </div>
    </nav>
  );
};
