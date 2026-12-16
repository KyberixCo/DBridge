import React, { useState } from 'react';
import { hardening } from '../../../wailsjs/go/models';
import { Checkbox, InlineError, SectionLabel } from '../ui/form';
import { errorMessage } from '../memory/ui';
import { useI18n } from '../../i18n/LanguageContext';

interface Props {
  global: boolean;
  linkedProjects: hardening.Workspace[];
  onToggleGlobal: (value: boolean) => Promise<void>;
  onOpenProject: (id: string) => void;
}

/** "Visibility" block of a resource detail: global toggle plus the projects linking it. */
export const VisibilityBlock: React.FC<Props> = ({ global, linkedProjects, onToggleGlobal, onOpenProject }) => {
  const { t } = useI18n();
  const v = t.shell.ctx.visibility;
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  const toggle = async (value: boolean) => {
    setBusy(true);
    setError('');
    try {
      await onToggleGlobal(value);
    } catch (e) {
      setError(`${v.saveFailed}: ${errorMessage(e)}`);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="space-y-3">
      <SectionLabel>{v.title}</SectionLabel>
      <div className="p-3 border border-[#1f1f1f]">
        <Checkbox checked={global} disabled={busy} onChange={toggle} label={v.globalToggle} hint={v.globalHint} />
      </div>
      <div className="space-y-1.5">
        <span className="text-[10px] font-mono text-[#706e68]">{v.linkedIn}</span>
        {linkedProjects.length === 0 ? (
          <p className="text-xs font-mono text-[#706e68]">{v.notLinked}</p>
        ) : (
          <ul className="flex flex-wrap gap-2">
            {linkedProjects.map((p) => (
              <li key={p.id}>
                <button
                  onClick={() => onOpenProject(p.id)}
                  title={v.openProject}
                  className="px-2 py-0.5 border border-[#262626] text-[11px] font-mono text-[#d9ff3f] hover:border-[#d9ff3f] cursor-pointer"
                >
                  {p.name}
                </button>
              </li>
            ))}
          </ul>
        )}
      </div>
      <InlineError message={error} />
    </div>
  );
};
