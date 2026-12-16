import React, { useState } from 'react';
import { ChevronRight } from 'lucide-react';

interface CollapsibleProps {
  title: string;
  description?: string;
  defaultOpen?: boolean;
  children: React.ReactNode;
}

export const Collapsible: React.FC<CollapsibleProps> = ({ title, description, defaultOpen = false, children }) => {
  const [open, setOpen] = useState(defaultOpen);
  return (
    <div className="border border-[#1f1f1f]">
      <button
        type="button"
        onClick={() => setOpen(!open)}
        className="w-full flex items-center gap-2 px-3 py-2 text-left cursor-pointer hover:bg-[#101010] transition-colors"
        aria-expanded={open}
      >
        <ChevronRight className={`w-3.5 h-3.5 text-[#a7a49c] transition-transform ${open ? 'rotate-90' : ''}`} />
        <span className="text-xs font-mono font-bold text-[#f2efe6]">{title}</span>
        {description && <span className="text-[10px] font-mono text-[#706e68] truncate">{description}</span>}
      </button>
      {open && <div className="px-3 pb-3 pt-1 space-y-3">{children}</div>}
    </div>
  );
};
