import React from 'react';

export type PillTone = 'ok' | 'warn' | 'danger' | 'info' | 'neutral';

const tones: Record<PillTone, { text: string; dot: string }> = {
  ok: { text: 'text-accent', dot: 'bg-accent' },
  warn: { text: 'text-warn', dot: 'bg-warn' },
  danger: { text: 'text-danger-soft', dot: 'bg-danger' },
  info: { text: 'text-info', dot: 'bg-info' },
  neutral: { text: 'text-fg-muted', dot: 'bg-fg-disabled' },
};

interface StatusPillProps {
  tone?: PillTone;
  dot?: boolean;
  onClick?: () => void;
  title?: string;
  children: React.ReactNode;
}

export const StatusPill: React.FC<StatusPillProps> = ({ tone = 'neutral', dot = true, onClick, title, children }) => {
  const c = tones[tone];
  const cls = `inline-flex items-center gap-1.5 px-2 py-0.5 border border-border bg-surface-1 text-[11px] font-mono font-bold ${c.text}`;
  const body = (
    <>
      {dot && <span className={`w-1.5 h-1.5 rounded-full shrink-0 ${c.dot}`} />}
      <span className="truncate">{children}</span>
    </>
  );
  return onClick ? (
    <button onClick={onClick} title={title} className={`${cls} cursor-pointer hover:border-border-strong max-w-full`}>
      {body}
    </button>
  ) : (
    <span title={title} className={cls}>
      {body}
    </span>
  );
};
