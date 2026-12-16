import React from 'react';

interface SegmentedProps<T extends string> {
  items: { id: T; label: string }[];
  value: T;
  onChange: (id: T) => void;
  size?: 'sm' | 'md';
}

export function Segmented<T extends string>({ items, value, onChange, size = 'md' }: SegmentedProps<T>) {
  return (
    <div className="inline-flex border border-[#262626]">
      {items.map((item) => (
        <button
          key={item.id}
          type="button"
          onClick={() => onChange(item.id)}
          className={`font-mono font-bold cursor-pointer transition-colors ${size === 'sm' ? 'px-2 py-0.5 text-[10px]' : 'px-3 py-1.5 text-xs'} ${
            value === item.id ? 'bg-[#d9ff3f] text-[#050505]' : 'text-[#a7a49c] hover:text-[#f2efe6] bg-transparent'
          }`}
        >
          {item.label}
        </button>
      ))}
    </div>
  );
}
