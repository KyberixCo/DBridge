import React from 'react';
import { hardening } from '../../../wailsjs/go/models';
import { useI18n } from '../../i18n/LanguageContext';
import { inputClass, labelClass } from '../ui/form';

interface Props {
  projects: hardening.Workspace[];
  /** '' = Global, otherwise the project id. */
  value: string;
  onChange: (id: string) => void;
  onNewProject: () => void;
}

const NEW = '__new__';

export const ContextSelector: React.FC<Props> = ({ projects, value, onChange, onNewProject }) => {
  const { t } = useI18n();
  const project = projects.find((p) => p.id === value);
  return (
    <div className="space-y-1.5">
      <span className={labelClass}>{t.shell.ctx.selector.label}</span>
      <select
        className={inputClass}
        value={value}
        onChange={(e) => (e.target.value === NEW ? onNewProject() : onChange(e.target.value))}
      >
        <option value="">{t.shell.ctx.selector.global}</option>
        {projects.map((p) => (
          <option key={p.id} value={p.id}>
            {p.name}
          </option>
        ))}
        <option value={NEW}>{t.shell.ctx.selector.newProject}</option>
      </select>
      <p className="text-[10px] font-mono text-[#706e68] leading-snug">
        {project
          ? t.shell.ctx.selector.projectHint((project.connectionIds || []).length + (project.sshProfileIds || []).length)
          : t.shell.ctx.selector.globalHint}
      </p>
    </div>
  );
};
