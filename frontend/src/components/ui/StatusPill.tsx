import React from 'react';

export type PillTone = 'ok' | 'warn' | 'danger' | 'info' | 'neutral';

const tones: Record<PillTone, { text: string; dot: string }> = {
  ok: { text: 'text-[#d9ff3f]', dot: 'bg-[#d9ff3f]' },
  warn: { text: 'text-[#fbbf24]', dot: 'bg-[#fbbf24]' },
  danger: { text: 'text-[#fb7185]', dot: 'bg-[#e11d48]' },
  info: { text: 'text-[#38bdf8]', dot: 'bg-[#38bdf8]' },
  neutral: { text: 'text-[#a7a49c]', dot: 'bg-[#5a5a5a]' },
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
  const cls = `inline-flex items-center gap-1.5 px-2 py-0.5 border border-[#262626] bg-[#0c0c0c] text-[11px] font-mono font-bold ${c.text}`;
  const body = (
    <>
      {dot && <span className={`w-1.5 h-1.5 rounded-full shrink-0 ${c.dot}`} />}
      <span className="truncate">{children}</span>
    </>
  );
  return onClick ? (
    <button onClick={onClick} title={title} className={`${cls} cursor-pointer hover:border-[#383838] max-w-full`}>
      {body}
    </button>
  ) : (
    <span title={title} className={cls}>
      {body}
    </span>
  );
};
