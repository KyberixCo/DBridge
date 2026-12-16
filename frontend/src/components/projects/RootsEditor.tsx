import React, { useState } from 'react';
import { FolderOpen, X } from 'lucide-react';
import { HardeningSelectFolder } from '../../../wailsjs/go/main/App';
import { Button } from '../ui/Button';
import { inputClass } from '../ui/form';
import { errorMessage } from '../memory/ui';
import { useI18n } from '../../i18n/LanguageContext';

interface Props {
  roots: string[];
  onChange: (roots: string[]) => void;
  onError?: (msg: string) => void;
}

/** Editable list of repository folders (folder picker or typed path). */
export const RootsEditor: React.FC<Props> = ({ roots, onChange, onError }) => {
  const { t } = useI18n();
  const [draft, setDraft] = useState('');

  const add = (value: string) => {
    const v = value.trim();
    if (v && !roots.includes(v)) onChange([...roots, v]);
    setDraft('');
  };

  const browse = async () => {
    try {
      const f = await HardeningSelectFolder();
      if (f) add(f);
    } catch (e) {
      onError?.(errorMessage(e));
    }
  };

  return (
    <div className="space-y-2">
      {roots.length === 0 && <p className="text-[11px] font-mono text-[#706e68]">{t.shell.ctx.projects.noRepos}</p>}
      {roots.map((r) => (
        <div key={r} className="flex items-center justify-between gap-2 px-2.5 py-1.5 bg-[#080808] border border-[#1f1f1f] text-xs font-mono">
          <span className="break-all text-[#f2efe6]">{r}</span>
          <button
            type="button"
            title={t.shell.ctx.projects.removeRepo}
            onClick={() => onChange(roots.filter((x) => x !== r))}
            className="text-[#a7a49c] hover:text-[#fb7185] cursor-pointer shrink-0"
          >
            <X className="w-3.5 h-3.5" />
          </button>
        </div>
      ))}
      <div className="flex gap-2">
        <input
          className={inputClass}
          value={draft}
          placeholder={t.shell.ctx.projects.repoPlaceholder}
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter') {
              e.preventDefault();
              add(draft);
            }
          }}
        />
        <Button size="sm" onClick={() => add(draft)} disabled={!draft.trim()}>
          {t.shell.ctx.projects.addRepo}
        </Button>
        <Button size="sm" icon={<FolderOpen className="w-3.5 h-3.5" />} onClick={browse}>
          {t.shell.ctx.projects.browse}
        </Button>
      </div>
    </div>
  );
};
