import React from 'react';

export const inputClass =
  'w-full bg-[#0f0f0f] border border-[#262626] px-3 py-2 text-[#f2efe6] text-xs font-mono focus:border-[#d9ff3f] focus:outline-none placeholder:text-[#5a5a5a] disabled:opacity-50';

export const textareaClass = `${inputClass} resize-y leading-relaxed`;

export const labelClass = 'text-[10px] text-[#a7a49c] font-bold uppercase tracking-wider font-mono';

interface FieldProps {
  label: string;
  hint?: string;
  className?: string;
  children: React.ReactNode;
}

export const Field: React.FC<FieldProps> = ({ label, hint, className = '', children }) => (
  <label className={`block space-y-1 ${className}`}>
    <span className={labelClass}>{label}</span>
    {children}
    {hint && <span className="block text-[10px] text-[#706e68] font-mono leading-snug">{hint}</span>}
  </label>
);

export const Checkbox: React.FC<{
  checked: boolean;
  onChange: (v: boolean) => void;
  label: string;
  hint?: string;
  disabled?: boolean;
}> = ({ checked, onChange, label, hint, disabled }) => (
  <label className={`flex items-start gap-2 ${disabled ? 'opacity-50' : 'cursor-pointer'}`}>
    <input
      type="checkbox"
      checked={checked}
      disabled={disabled}
      onChange={(e) => onChange(e.target.checked)}
      className="mt-0.5 accent-[#d9ff3f] cursor-pointer"
    />
    <span className="text-xs font-mono text-[#f2efe6] leading-snug">
      {label}
      {hint && <span className="block text-[10px] text-[#706e68] mt-0.5">{hint}</span>}
    </span>
  </label>
);

export const InlineError: React.FC<{ message: string }> = ({ message }) =>
  message ? (
    <div className="p-2.5 bg-[#e11d48]/10 border border-[#e11d48]/60 text-[#fb7185] font-mono text-xs break-words">
      {message}
    </div>
  ) : null;

export const InlineNotice: React.FC<{ message: string }> = ({ message }) =>
  message ? (
    <div className="p-2.5 bg-[#d9ff3f]/10 border border-[#d9ff3f]/50 text-[#d9ff3f] font-mono text-xs break-words">
      {message}
    </div>
  ) : null;

/** Small uppercase section label used inside forms and detail views. */
export const SectionLabel: React.FC<{ children: React.ReactNode }> = ({ children }) => (
  <h3 className="text-[10px] font-mono font-black uppercase tracking-[0.14em] text-[#a7a49c]">{children}</h3>
);

/** Key / value row used by overview panels. */
export const InfoRow: React.FC<{ label: string; children: React.ReactNode }> = ({ label, children }) => (
  <div className="flex items-baseline justify-between gap-4 py-1.5 border-b border-[#1a1a1a] last:border-b-0 text-xs font-mono">
    <span className="text-[#706e68] shrink-0">{label}</span>
    <span className="text-[#f2efe6] text-right min-w-0 break-words">{children}</span>
  </div>
);
