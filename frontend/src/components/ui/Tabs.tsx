import React from 'react';

export interface TabItem<T extends string> {
  id: T;
  label: string;
  count?: number;
}

interface TabsProps<T extends string> {
  items: TabItem<T>[];
  value: T;
  onChange: (id: T) => void;
}

export function Tabs<T extends string>({ items, value, onChange }: TabsProps<T>) {
  return (
    <div className="flex items-center gap-5 border-b border-border-subtle">
      {items.map((item) => {
        const active = item.id === value;
        return (
          <button
            key={item.id}
            onClick={() => onChange(item.id)}
            className={`py-2 -mb-px text-xs font-mono font-bold border-b-2 transition-colors cursor-pointer ${
              active ? 'border-accent text-fg' : 'border-transparent text-fg-subtle hover:text-fg'
            }`}
          >
            {item.label}
            {item.count !== undefined && item.count > 0 && (
              <span className="ml-1.5 text-[10px] text-fg-subtle font-normal">{item.count}</span>
            )}
          </button>
        );
      })}
    </div>
  );
}
