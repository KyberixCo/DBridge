import React from 'react';
import { FolderPlus, Trash2, FolderGit2 } from 'lucide-react';
import { memory } from '../../../wailsjs/go/models';
import { BracketBadge } from '../atoms/BracketBadge';
import { TacticalButton } from '../atoms/TacticalButton';
import { useI18n } from '../../i18n/LanguageContext';
import { useConfirm } from '../ui/ConfirmDialog';

interface Props {
  projects: memory.ProjectInfo[];
  selectedRoot: string;
  onSelect: (root: string) => void;
  onAdd: () => void;
  onForget: (root: string) => void;
}

export const ProjectList: React.FC<Props> = ({ projects, selectedRoot, onSelect, onAdd, onForget }) => {
  const { t } = useI18n();
  const { confirm, dialog } = useConfirm();
  const forget = async (p: memory.ProjectInfo) => {
    const ok = await confirm({ title: t.memory.forget, message: `${t.memory.forgetConfirm}\n\n${p.name}`, confirmLabel: t.memory.forget, tone: 'danger' });
    if (ok) onForget(p.root);
  };
  return (
    <div className="w-72 shrink-0 border-r border-[#2e2e2e] bg-[#080808] flex flex-col min-h-0">
      <div className="p-3 border-b border-[#2e2e2e] space-y-2">
        <span className="eyebrow text-[10px]">{t.memory.projects}</span>
        <TacticalButton size="sm" className="w-full" onClick={onAdd} icon={<FolderPlus className="w-3.5 h-3.5" />}>
          {t.memory.addProject}
        </TacticalButton>
      </div>
      <div className="flex-1 overflow-y-auto p-2 space-y-2">
        {projects.length === 0 && (
          <p className="text-[11px] text-[#a7a49c] font-mono p-2">{t.memory.noProjects}</p>
        )}
        {projects.map((p) => {
          const selected = p.root === selectedRoot;
          return (
            <div
              key={p.root}
              onClick={() => onSelect(p.root)}
              className={`p-2.5 cursor-pointer border ${
                selected ? 'brutal-card-selected border-[#d9ff3f] bg-[#141414]' : 'border-[#2e2e2e] bg-[#0c0c0c] hover:border-[#383838]'
              }`}
            >
              <div className="flex items-center justify-between gap-2">
                <span className="flex items-center gap-1.5 font-mono font-black text-xs text-[#f2efe6] truncate">
                  <FolderGit2 className="w-3.5 h-3.5 text-[#d9ff3f] shrink-0" />
                  <span className="truncate">{p.name}</span>
                </span>
                <button
                  title={t.memory.forget}
                  onClick={(e) => {
                    e.stopPropagation();
                    forget(p);
                  }}
                  className="text-[#a7a49c] hover:text-[#f87171] cursor-pointer shrink-0"
                >
                  <Trash2 className="w-3.5 h-3.5" />
                </button>
              </div>
              <div className="text-[10px] text-[#a7a49c] font-mono mt-1 break-all">{p.root}</div>
              {!p.exists && (
                <div className="mt-1.5">
                  <BracketBadge label={t.memory.missing} variant="danger" />
                </div>
              )}
            </div>
          );
        })}
      </div>
      {dialog}
    </div>
  );
};
