import React, { useEffect, useRef, useState } from 'react';
import { ChevronDown } from 'lucide-react';
import { buttonClass } from './Button';

export interface MenuItem {
  id: string;
  label: string;
  hint?: string;
  icon?: React.ReactNode;
  disabled?: boolean;
  onSelect: () => void;
}

const useOutsideClose = (open: boolean, close: () => void) => {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return;
    const handler = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) close();
    };
    document.addEventListener('mousedown', handler);
    return () => document.removeEventListener('mousedown', handler);
  }, [open, close]);
  return ref;
};

const MenuList: React.FC<{ items: MenuItem[]; onPick: () => void; align?: 'left' | 'right' }> = ({
  items,
  onPick,
  align = 'right',
}) => (
  <div
    className={`absolute top-full mt-1 z-40 min-w-[210px] bg-[#0c0c0c] border border-[#2e2e2e] shadow-xl py-1 ${
      align === 'right' ? 'right-0' : 'left-0'
    }`}
  >
    {items.map((item) => (
      <button
        key={item.id}
        disabled={item.disabled}
        onClick={() => {
          onPick();
          item.onSelect();
        }}
        className="w-full flex items-center gap-2 px-3 py-1.5 text-left text-xs font-mono text-[#f2efe6] hover:bg-[#161616] disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer"
      >
        {item.icon && <span className="shrink-0 text-[#a7a49c]">{item.icon}</span>}
        <span className="flex-1">{item.label}</span>
        {item.hint && <span className="text-[10px] text-[#706e68]">{item.hint}</span>}
      </button>
    ))}
  </div>
);

/** A button that opens a dropdown list of actions. */
export const Menu: React.FC<{
  label: React.ReactNode;
  items: MenuItem[];
  title?: string;
  align?: 'left' | 'right';
}> = ({ label, items, title, align }) => {
  const [open, setOpen] = useState(false);
  const ref = useOutsideClose(open, () => setOpen(false));
  return (
    <div className="relative" ref={ref}>
      <button type="button" title={title} onClick={() => setOpen(!open)} className={`${buttonClass('secondary', 'sm')} gap-1.5`}>
        {label}
        <ChevronDown className="w-3 h-3" />
      </button>
      {open && <MenuList items={items} align={align} onPick={() => setOpen(false)} />}
    </div>
  );
};

/** Primary action with a chevron that opens alternative actions. */
export const SplitButton: React.FC<{
  label: React.ReactNode;
  onClick: () => void;
  items: MenuItem[];
  disabled?: boolean;
  title?: string;
  className?: string;
  moreLabel?: string;
}> = ({ label, onClick, items, disabled, title, className = '', moreLabel }) => {
  const [open, setOpen] = useState(false);
  const ref = useOutsideClose(open, () => setOpen(false));
  return (
    <div className={`relative inline-flex ${className}`} ref={ref}>
      <button type="button" title={title} disabled={disabled} onClick={onClick} className={`${buttonClass('primary', 'md')} gap-2`}>
        {label}
      </button>
      {items.length > 0 && (
        <button
          type="button"
          disabled={disabled}
          onClick={() => setOpen(!open)}
          className={`${buttonClass('primary', 'md')} px-1.5 border-l border-[#050505]/30`}
          aria-label={moreLabel}
        >
          <ChevronDown className="w-3.5 h-3.5" />
        </button>
      )}
      {open && items.length > 0 && <MenuList items={items} onPick={() => setOpen(false)} />}
    </div>
  );
};
