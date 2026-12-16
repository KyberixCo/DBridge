import React, { useState } from 'react';
import { useI18n } from '../../i18n/LanguageContext';

export const useCopy = () => {
  const [copied, setCopied] = useState<string | null>(null);
  const copy = (text: string, key: string) => {
    navigator.clipboard.writeText(text);
    setCopied(key);
    setTimeout(() => setCopied((c) => (c === key ? null : c)), 2000);
  };
  return { copied, copy };
};

export const CodeBlock: React.FC<{ code: string; label?: string }> = ({ code, label }) => {
  const { t } = useI18n();
  const { copied, copy } = useCopy();
  return (
    <div className="space-y-1">
      {label && <div className="text-[10px] font-mono font-bold uppercase tracking-wider text-[#a7a49c]">{label}</div>}
      <div className="relative">
        <pre className="p-3 pr-16 bg-black border border-[#1f1f1f] text-[11px] font-mono text-[#d9ff3f] overflow-x-auto leading-relaxed">{code}</pre>
        <button
          onClick={() => copy(code, code)}
          className="absolute top-2 right-2 text-[10px] font-mono text-[#a7a49c] hover:text-[#d9ff3f] cursor-pointer"
        >
          {copied === code ? t.common.copied : t.common.copy}
        </button>
      </div>
    </div>
  );
};
