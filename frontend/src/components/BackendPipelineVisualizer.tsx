import React from 'react';
import { PipelineStep } from '../types';
import { CheckCircle2, Clock, Cpu, Film, Server, Database, Radio } from 'lucide-react';

interface Props {
  steps: PipelineStep[];
}

export const BackendPipelineVisualizer: React.FC<Props> = ({ steps }) => {
  const getIcon = (id: string) => {
    switch (id) {
      case 'upload': return <Server className="w-5 h-5 text-blue-400" />;
      case 'pubsub': return <Radio className="w-5 h-5 text-purple-400" />;
      case 'transcode': return <Cpu className="w-5 h-5 text-amber-400" />;
      case 'success': return <CheckCircle2 className="w-5 h-5 text-emerald-400" />;
      case 'stream': return <Film className="w-5 h-5 text-cyan-400" />;
      case 'analytics': return <Database className="w-5 h-5 text-indigo-400" />;
      default: return <Clock className="w-5 h-5 text-gray-400" />;
    }
  };

  return (
    <div className="bg-[#181818] border border-[#2b2b2b] rounded-xl p-6 shadow-2xl">
      <div className="flex items-center justify-between mb-6 pb-4 border-b border-[#2b2b2b]">
        <div>
          <h2 className="text-xl font-bold text-white flex items-center gap-2">
            <Cpu className="text-red-600 w-6 h-6 animate-pulse" />
            Backend Event Execution Pipeline Visualizer
          </h2>
          <p className="text-sm text-gray-400 mt-1">
            Real-time step-by-step visibility of microservices event flows, FFmpeg transcoding, and PubSub event routing.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold bg-emerald-500/20 text-emerald-400 border border-emerald-500/30">
            Microservices Active
          </span>
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 lg:grid-cols-6 gap-4">
        {steps.map((step) => {
          const isSuccess = step.status === 'success';
          const isActive = step.status === 'active';
          const isError = step.status === 'error';

          return (
            <div
              key={step.id}
              className={`relative rounded-xl p-4 transition-all duration-300 border ${
                isSuccess
                  ? 'bg-emerald-950/20 border-emerald-500/40 shadow-lg shadow-emerald-950/30'
                  : isActive
                  ? 'bg-red-950/30 border-red-500 animate-pulse ring-2 ring-red-500/30'
                  : isError
                  ? 'bg-rose-950/30 border-rose-500'
                  : 'bg-[#141414] border-[#2b2b2b] opacity-60'
              }`}
            >
              <div className="flex items-center justify-between mb-3">
                <span className="w-7 h-7 rounded-full bg-[#262626] flex items-center justify-center text-xs font-bold text-gray-300">
                  {step.stepNumber}
                </span>
                {getIcon(step.id)}
              </div>

              <div className="font-bold text-sm text-white mb-1">{step.title}</div>
              <div className="text-xs text-red-400 font-mono mb-2">{step.service}</div>
              <div className="text-xs text-gray-300 leading-relaxed font-mono bg-black/40 p-2 rounded border border-white/5 break-all">
                {step.detail}
              </div>

              {step.timestamp && (
                <div className="mt-3 text-[10px] text-gray-400 font-mono">
                  ⏱ {step.timestamp}
                </div>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
};
