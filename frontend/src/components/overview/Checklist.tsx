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
    <div className="border border-accent/30 bg-accent/[0.03]">
      <div className="flex items-center justify-between px-4 py-2.5 border-b border-border-subtle">
        <span className="text-xs font-mono font-black text-fg">{title}</span>
        <span className="text-[10px] font-mono text-fg-subtle">
          {doneCount}/{items.length}
        </span>
      </div>
      <ul className="divide-y divide-border-subtle">
        {items.map((item) => (
          <li key={item.id} className="flex items-center gap-3 px-4 py-3">
            {item.done ? <CheckCircle2 className="w-4 h-4 text-accent shrink-0" /> : <Circle className="w-4 h-4 text-fg-disabled shrink-0" />}
            <div className="flex-1 min-w-0">
              <div className={`text-xs font-mono font-bold ${item.done ? 'text-fg-subtle line-through' : 'text-fg'}`}>{item.label}</div>
              <div className="text-[10px] font-mono text-fg-subtle">{item.hint}</div>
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
