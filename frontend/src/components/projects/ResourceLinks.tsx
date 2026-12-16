import React from 'react';
import { models } from '../../../wailsjs/go/models';
import { Checkbox, SectionLabel, inputClass } from '../ui/form';
import { useI18n } from '../../i18n/LanguageContext';
import { isSshExposed } from './visibility';

export interface LinkState {
  connectionIds: string[];
  sshProfileIds: string[];
  defaultConnectionId: string;
}

interface Props {
  connections: models.ConnectionProfile[];
  sshProfiles: models.SSHProfile[];
  value: LinkState;
  onChange: (next: LinkState) => void;
  disabled?: boolean;
}

const toggle = (list: string[], id: string, on: boolean) => (on ? [...list.filter((x) => x !== id), id] : list.filter((x) => x !== id));

/** Link / unlink DB connections and SSH hosts and pick the default database. */
export const ResourceLinks: React.FC<Props> = ({ connections, sshProfiles, value, onChange, disabled }) => {
  const { t } = useI18n();
  const c = t.shell.ctx.projects;
  const visible = connections.filter((x) => x.global || value.connectionIds.includes(x.id));

  return (
    <div className="space-y-6">
      <div className="space-y-2">
        <SectionLabel>{c.resDbTitle}</SectionLabel>
        <p className="text-[10px] font-mono text-[#706e68]">{c.resDbHint}</p>
        {connections.length === 0 && <p className="text-xs font-mono text-[#706e68]">{c.noDbs}</p>}
        <div className="space-y-2">
          {connections.map((conn) => (
            <Checkbox
              key={conn.id}
              disabled={disabled || conn.global}
              checked={conn.global || value.connectionIds.includes(conn.id)}
              onChange={(on) => {
                const connectionIds = toggle(value.connectionIds, conn.id, on);
                onChange({
                  ...value,
                  connectionIds,
                  defaultConnectionId: !on && value.defaultConnectionId === conn.id ? '' : value.defaultConnectionId,
                });
              }}
              label={`${conn.name} · ${conn.host}:${conn.port}`}
              hint={conn.global ? c.alwaysVisible : undefined}
            />
          ))}
        </div>
        {visible.length > 0 && (
          <label className="block space-y-1 pt-2">
            <span className="text-[10px] text-[#a7a49c] font-bold uppercase tracking-wider font-mono">{c.defaultDb}</span>
            <select
              className={`${inputClass} max-w-sm`}
              disabled={disabled}
              value={value.defaultConnectionId}
              onChange={(e) => onChange({ ...value, defaultConnectionId: e.target.value })}
            >
              <option value="">{c.defaultAuto}</option>
              {visible.map((x) => (
                <option key={x.id} value={x.id}>{x.name}</option>
              ))}
            </select>
            <span className="block text-[10px] text-[#706e68] font-mono">{c.defaultDbHint}</span>
          </label>
        )}
      </div>

      <div className="space-y-2">
        <SectionLabel>{c.resSshTitle}</SectionLabel>
        <p className="text-[10px] font-mono text-[#706e68]">{c.resSshHint}</p>
        {sshProfiles.length === 0 && <p className="text-xs font-mono text-[#706e68]">{c.noSsh}</p>}
        <div className="space-y-2">
          {sshProfiles.map((p) => {
            const warn = !p.mcpEnabled ? c.sshNotExposed : !isSshExposed(p) ? c.sshUntrusted : '';
            const hint = [p.global ? c.alwaysVisible : '', warn].filter(Boolean).join(' · ');
            return (
              <Checkbox
                key={p.id}
                disabled={disabled || p.global}
                checked={p.global || value.sshProfileIds.includes(p.id)}
                onChange={(on) => onChange({ ...value, sshProfileIds: toggle(value.sshProfileIds, p.id, on) })}
                label={`${p.name} · ${p.username}@${p.host}`}
                hint={hint || undefined}
              />
            );
          })}
        </div>
      </div>
    </div>
  );
};
