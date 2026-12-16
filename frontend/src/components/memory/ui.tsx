import React from 'react';
import { inputClass, Field, InlineError, InlineNotice } from '../ui/form';
import { Modal } from '../ui/Modal';

export { inputClass, Field, InlineError, InlineNotice, Modal };

export const errorMessage = (err: any): string =>
  typeof err === 'string' ? err : err?.message || String(err);

export const formatDate = (v: any): string => {
  if (!v) return '—';
  const d = new Date(v);
  if (isNaN(d.getTime()) || d.getFullYear() < 1971) return '—';
  return d.toLocaleString();
};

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
