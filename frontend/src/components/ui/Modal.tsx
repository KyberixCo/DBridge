import React from 'react';
import { X } from 'lucide-react';

interface ModalProps {
  title: string;
  onClose: () => void;
  /** Kept for backwards compatibility: equivalent to size="lg". */
  wide?: boolean;
  size?: 'sm' | 'md' | 'lg' | 'xl';
  footer?: React.ReactNode;
  children: React.ReactNode;
}

const widths = { sm: 'max-w-md', md: 'max-w-lg', lg: 'max-w-2xl', xl: 'max-w-3xl' };

export const Modal: React.FC<ModalProps> = ({ title, onClose, wide, size, footer, children }) => (
  <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4">
    <div
      className={`w-full ${widths[size || (wide ? 'lg' : 'md')]} bg-[#0c0c0c] border border-[#2e2e2e] text-[#f2efe6] shadow-2xl flex flex-col max-h-[90vh]`}
    >
      <div className="flex items-center justify-between px-5 py-3 border-b border-[#1f1f1f] shrink-0">
        <span className="text-sm font-mono font-bold text-[#f2efe6]">{title}</span>
        <button onClick={onClose} className="text-[#a7a49c] hover:text-white transition-colors cursor-pointer" aria-label="Close">
          <X className="w-4 h-4" />
        </button>
      </div>
      <div className="p-5 space-y-4 text-xs font-mono overflow-y-auto flex-1">{children}</div>
      {footer && <div className="px-5 py-3 border-t border-[#1f1f1f] shrink-0">{footer}</div>}
    </div>
  </div>
);
