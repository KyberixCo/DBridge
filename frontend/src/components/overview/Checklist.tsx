import React from 'react';
import { CheckCircle2, Circle } from 'lucide-react';
import { Button } from '../ui/Button';

export interface ChecklistItem {
  id: string;
  label: string;
  hint: string;
  done: boolean;
  actionLabel: string;
  /** Optional steps do not keep the checklist open. */
  optional?: boolean;
  onAction: () => void;
}

export const Checklist: React.FC<{ title: string; items: ChecklistItem[] }> = ({ title, items }) => {
  const doneCount = items.filter((i) => i.done).length;
  return (
    <div className="border border-[#d9ff3f]/30 bg-[#d9ff3f]/[0.03]">
      <div className="flex items-center justify-between px-4 py-2.5 border-b border-[#1f1f1f]">
        <span className="text-xs font-mono font-black text-[#f2efe6]">{title}</span>
        <span className="text-[10px] font-mono text-[#706e68]">
          {doneCount}/{items.length}
        </span>
      </div>
      <ul className="divide-y divide-[#1a1a1a]">
        {items.map((item) => (
          <li key={item.id} className="flex items-center gap-3 px-4 py-3">
            {item.done ? <CheckCircle2 className="w-4 h-4 text-[#d9ff3f] shrink-0" /> : <Circle className="w-4 h-4 text-[#383838] shrink-0" />}
            <div className="flex-1 min-w-0">
              <div className={`text-xs font-mono font-bold ${item.done ? 'text-[#706e68] line-through' : 'text-[#f2efe6]'}`}>{item.label}</div>
              <div className="text-[10px] font-mono text-[#706e68]">{item.hint}</div>
            </div>
            {!item.done && (
              <Button size="sm" onClick={item.onAction}>
                {item.actionLabel}
              </Button>
            )}
          </li>
        ))}
      </ul>
    </div>
  );
};
