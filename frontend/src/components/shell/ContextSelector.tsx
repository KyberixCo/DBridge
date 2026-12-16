import React from 'react';
import { hardening } from '../../../wailsjs/go/models';
import { useI18n } from '../../i18n/LanguageContext';
import { labelClass } from '../ui/form';
import { Select } from '../ui/Select';

interface Props {
  projects: hardening.Workspace[];
  /** '' = Global, otherwise the project id. */
  value: string;
  onChange: (id: string) => void;
  onNewProject: () => void;
}

export const ContextSelector: React.FC<Props> = ({ projects, value, onChange, onNewProject }) => {
  const { t } = useI18n();
  const project = projects.find((p) => p.id === value);
  return (
    <div className="space-y-1.5">
      <span className={labelClass}>{t.shell.ctx.selector.label}</span>
      <Select
        value={value}
        onChange={onChange}
        className="w-full"
        menuClassName="w-full"
        placeholder={t.shell.ctx.selector.global}
        options={[
          { value: '', label: t.shell.ctx.selector.global },
          ...projects.map((p) => ({ value: p.id, label: p.name })),
        ]}
        action={{ label: t.shell.ctx.selector.newProject, onSelect: onNewProject }}
      />
      <p className="text-[10px] font-mono text-fg-subtle leading-snug">
        {project
          ? t.shell.ctx.selector.projectHint((project.connectionIds || []).length + (project.sshProfileIds || []).length)
          : t.shell.ctx.selector.globalHint}
      </p>
    </div>
  );
};
