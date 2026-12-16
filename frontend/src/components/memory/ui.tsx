import React from 'react';
import { X } from 'lucide-react';

export const inputClass =
  'w-full bg-[#121212] border border-[#2e2e2e] px-3 py-2 text-[#f2efe6] text-xs font-mono focus:border-[#d9ff3f] focus:outline-none';

export const errorMessage = (err: any): string =>
  typeof err === 'string' ? err : err?.message || String(err);

export const formatDate = (v: any): string => {
  if (!v) return '—';
  const d = new Date(v);
  if (isNaN(d.getTime()) || d.getFullYear() < 1971) return '—';
  return d.toLocaleString();
};

export const Field: React.FC<{ label: string; children: React.ReactNode }> = ({ label, children }) => (
  <label className="block space-y-1">
    <span className="text-[10px] text-[#a7a49c] font-black uppercase tracking-wider font-mono">{label}</span>
    {children}
  </label>
);

export const InlineError: React.FC<{ message: string }> = ({ message }) =>
  message ? (
    <div className="p-2.5 bg-[#e11d48]/15 border border-[#e11d48] text-[#f87171] font-mono text-xs break-words">
      {message}
    </div>
  ) : null;

export const InlineNotice: React.FC<{ message: string }> = ({ message }) =>
  message ? (
    <div className="p-2.5 bg-[#d9ff3f]/15 border border-[#d9ff3f] text-[#d9ff3f] font-mono text-xs break-words">
      {message}
    </div>
  ) : null;

export const Modal: React.FC<{
  title: string;
  onClose: () => void;
  wide?: boolean;
  children: React.ReactNode;
}> = ({ title, onClose, wide, children }) => (
  <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-xs p-4">
    <div
      className={`brutal-card w-full ${wide ? 'max-w-2xl' : 'max-w-lg'} bg-[#0c0c0c] border-2 border-[#2e2e2e] text-[#f2efe6] shadow-[8px_8px_0_#050505]`}
    >
      <div className="flex items-center justify-between px-5 py-3 border-b border-[#2e2e2e] bg-[#050505]">
        <span className="eyebrow text-xs font-black">{title}</span>
        <button onClick={onClose} className="text-[#a7a49c] hover:text-white transition-colors cursor-pointer">
          <X className="w-4 h-4" />
        </button>
      </div>
      <div className="p-5 space-y-4 text-xs font-mono max-h-[85vh] overflow-y-auto">{children}</div>
    </div>
  </div>
);

export const SubTab: React.FC<{ active: boolean; onClick: () => void; children: React.ReactNode }> = ({
  active,
  onClick,
  children,
}) => (
  <button
    onClick={onClick}
    className={`px-3 py-1.5 text-[11px] font-mono font-bold tracking-wider uppercase border transition-colors cursor-pointer ${
      active
        ? 'border-[#d9ff3f] bg-[#d9ff3f] text-[#050505]'
        : 'border-[#2e2e2e] bg-[#121212] text-[#a7a49c] hover:text-[#f2efe6]'
    }`}
  >
    {children}
  </button>
);
