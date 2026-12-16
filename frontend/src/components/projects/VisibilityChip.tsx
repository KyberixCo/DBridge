import React from 'react';
import { hardening } from '../../../wailsjs/go/models';
import { useI18n } from '../../i18n/LanguageContext';

interface Props {
  global: boolean;
  linkedCount: number;
  /** Selected project context (null = Global context). */
  contextProject: hardening.Workspace | null;
  /** Whether the resource is visible in the selected context. */
  visibleHere: boolean;
}

/** Small chip for list rows: Global / N projects / Not visible; plus visibility in the selected context. */
export const VisibilityChip: React.FC<Props> = ({ global, linkedCount, contextProject, visibleHere }) => {
  const { t } = useI18n();
  const c = t.shell.ctx.chips;
  const label = global ? c.global : linkedCount > 0 ? c.projects(linkedCount) : c.none;
  const tone = global ? 'text-[#38bdf8]' : linkedCount > 0 ? 'text-[#a7a49c]' : 'text-[#fbbf24]';
  return (
    <span className="inline-flex items-center gap-1.5 flex-wrap">
      <span className={`text-[9px] font-mono font-bold uppercase tracking-wider ${tone}`}>{label}</span>
      {contextProject && (
        <span className={`text-[9px] font-mono ${visibleHere ? 'text-[#d9ff3f]' : 'text-[#5a5a5a]'}`}>
          · {visibleHere ? c.visibleHere : c.hiddenHere}
        </span>
      )}
    </span>
  );
};
