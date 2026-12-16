import React, { useState } from 'react';
import { FolderOpen, Eye } from 'lucide-react';
import { hardening } from '../../../wailsjs/go/models';
import { HardeningPreview, HardeningSelectFolder } from '../../../wailsjs/go/main/App';
import { BracketBadge } from '../atoms/BracketBadge';
import { TacticalButton } from '../atoms/TacticalButton';
import { useI18n } from '../../i18n/LanguageContext';
import { InlineError, errorMessage, inputClass } from '../memory/ui';
import { SeverityBadge } from './RulesSection';

export const PreviewSection: React.FC = () => {
  const { t } = useI18n();
  const [path, setPath] = useState('');
  const [result, setResult] = useState<hardening.Effective | null>(null);
  const [error, setError] = useState('');

  const run = async (p: string) => {
    if (!p.trim()) return;
    try {
      setResult(await HardeningPreview(p.trim()));
      setError('');
    } catch (e) {
      setResult(null);
      setError(errorMessage(e));
    }
  };

  const pick = async () => {
    try {
      const f = await HardeningSelectFolder();
      if (f) {
        setPath(f);
        await run(f);
      }
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  return (
    <section className="space-y-3">
      <div>
        <span className="eyebrow text-xs">{t.hardening.preview}</span>
        <p className="text-[11px] font-mono text-[#a7a49c] mt-0.5">{t.hardening.previewDesc}</p>
      </div>
      <div className="flex gap-2">
        <input
          className={inputClass}
          value={path}
          placeholder={t.hardening.previewPathPlaceholder}
          onChange={(e) => setPath(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && run(path)}
        />
        <TacticalButton size="sm" variant="ghost" icon={<FolderOpen className="w-3.5 h-3.5" />} onClick={pick}>
          {t.hardening.previewPick}
        </TacticalButton>
        <TacticalButton size="sm" icon={<Eye className="w-3.5 h-3.5" />} onClick={() => run(path)}>
          {t.hardening.previewRun}
        </TacticalButton>
      </div>
      <InlineError message={error} />
      {result && (
        <div className="space-y-3 font-mono text-xs">
          <div className="space-y-1">
            <span className="text-[10px] text-[#a7a49c] font-black tracking-wider">{t.hardening.previewWorkspaces}</span>
            <div className="flex flex-wrap gap-1.5">
              {(result.workspaces || []).length === 0 && <span className="text-[#a7a49c]">—</span>}
              {(result.workspaces || []).map((w) => (
                <BracketBadge key={w.id} label={w.name} variant="acid" />
              ))}
            </div>
          </div>
          <div className="space-y-1.5">
            <span className="text-[10px] text-[#a7a49c] font-black tracking-wider">{t.hardening.previewRules}</span>
            {(result.rules || []).length === 0 && <p className="text-[#a7a49c]">{t.hardening.previewNone}</p>}
            {(result.rules || []).map((er, i) => (
              <div key={er.rule.id} className="p-2.5 border border-[#2e2e2e] bg-[#0c0c0c] space-y-1">
                <div className="flex items-center gap-2 flex-wrap">
                  <span className="number-tag">{String(i + 1).padStart(2, '0')}</span>
                  <SeverityBadge severity={er.rule.severity} />
                  <span className="font-black text-[#f2efe6]">{er.rule.title}</span>
                  <span className="text-[#a7a49c] break-all">{er.source}</span>
                </div>
                {(er.overrides || []).length > 0 && (
                  <div className="text-[10px] text-[#fbbf24]">
                    {t.hardening.previewOverrides}: {er.overrides.join(', ')}
                  </div>
                )}
                <pre className="whitespace-pre-wrap break-words text-[#a7a49c] select-text">{er.rule.content}</pre>
              </div>
            ))}
          </div>
        </div>
      )}
    </section>
  );
};
