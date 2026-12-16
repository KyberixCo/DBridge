import React, { useState } from 'react';
import { Eye, EyeOff } from 'lucide-react';
import { models } from '../../../wailsjs/go/models';
import { Field, Checkbox, SectionLabel, inputClass } from '../ui/form';
import { Collapsible } from '../ui/Collapsible';
import { Segmented } from '../ui/Segmented';
import { useI18n } from '../../i18n/LanguageContext';

export const blankConnection = () =>
  models.ConnectionProfile.createFrom({
    id: '',
    name: '',
    host: 'localhost',
    port: 1521,
    serviceName: 'XEPDB1',
    sid: '',
    isSid: false,
    username: '',
    password: '',
    ssl: false,
    walletPath: '',
    createdAt: null,
    updatedAt: null,
  });

export const patchConnection = (prev: models.ConnectionProfile, patch: Partial<models.ConnectionProfile>) =>
  models.ConnectionProfile.createFrom({ ...prev, ...patch });

interface ConnectionFieldsProps {
  value: models.ConnectionProfile;
  onChange: (patch: Partial<models.ConnectionProfile>) => void;
}

/** The connection form, split in sections. SSL / wallet live under "Advanced". */
export const ConnectionFields: React.FC<ConnectionFieldsProps> = ({ value, onChange }) => {
  const { t } = useI18n();
  const [showPassword, setShowPassword] = useState(false);

  return (
    <div className="space-y-5">
      <section className="space-y-3">
        <SectionLabel>{t.shell.databases.sectionGeneral}</SectionLabel>
        <Field label={t.modal.nameLabel}>
          <input className={inputClass} value={value.name} onChange={(e) => onChange({ name: e.target.value })} placeholder={t.modal.namePlaceholder} />
        </Field>
      </section>

      <section className="space-y-3">
        <SectionLabel>{t.shell.databases.sectionNetwork}</SectionLabel>
        <div className="grid grid-cols-3 gap-3">
          <Field label={t.modal.hostLabel} className="col-span-2">
            <input className={inputClass} value={value.host} onChange={(e) => onChange({ host: e.target.value })} placeholder="localhost" />
          </Field>
          <Field label={t.modal.portLabel}>
            <input
              type="number"
              className={inputClass}
              value={value.port}
              onChange={(e) => onChange({ port: parseInt(e.target.value) || 1521 })}
            />
          </Field>
        </div>
        <div className="space-y-1.5">
          <div className="flex items-center justify-between">
            <span className="text-[10px] text-[#a7a49c] font-bold uppercase tracking-wider font-mono">{t.modal.idTypeLabel}</span>
            <Segmented
              size="sm"
              value={value.isSid ? 'sid' : 'service'}
              onChange={(v) => onChange({ isSid: v === 'sid' })}
              items={[
                { id: 'service', label: t.modal.serviceNameOption },
                { id: 'sid', label: t.modal.sidOption },
              ]}
            />
          </div>
          {value.isSid ? (
            <input className={inputClass} value={value.sid} onChange={(e) => onChange({ sid: e.target.value })} placeholder="XE, ORCL, FREE" />
          ) : (
            <input className={inputClass} value={value.serviceName} onChange={(e) => onChange({ serviceName: e.target.value })} placeholder="FREEPDB1, XEPDB1, ORCL" />
          )}
        </div>
      </section>

      <section className="space-y-3">
        <SectionLabel>{t.shell.databases.sectionCredentials}</SectionLabel>
        <div className="grid grid-cols-2 gap-3">
          <Field label={t.modal.usernameLabel}>
            <input className={inputClass} value={value.username} onChange={(e) => onChange({ username: e.target.value })} placeholder="SYSTEM / HR" autoComplete="off" />
          </Field>
          <Field label={t.modal.passwordLabel}>
            <div className="relative">
              <input
                type={showPassword ? 'text' : 'password'}
                className={`${inputClass} pr-8`}
                value={value.password}
                onChange={(e) => onChange({ password: e.target.value })}
                placeholder="••••••••"
                autoComplete="new-password"
              />
              <button
                type="button"
                onClick={() => setShowPassword(!showPassword)}
                className="absolute right-2 top-2 text-[#a7a49c] hover:text-white cursor-pointer"
              >
                {showPassword ? <EyeOff className="w-3.5 h-3.5" /> : <Eye className="w-3.5 h-3.5" />}
              </button>
            </div>
          </Field>
        </div>
        <p className="text-[10px] font-mono text-[#706e68]">{t.modal.passwordVaultNotice}</p>
      </section>

      <Collapsible title={t.shell.common.advanced} description={t.shell.databases.advancedHint}>
        <Checkbox checked={!!value.ssl} onChange={(v) => onChange({ ssl: v })} label={t.modal.sslLabel} />
        <Field label={t.modal.walletLabel} hint={t.modal.walletNotice}>
          <input
            className={inputClass}
            value={value.walletPath || ''}
            onChange={(e) => onChange({ walletPath: e.target.value })}
            placeholder={t.modal.walletPlaceholder}
          />
        </Field>
      </Collapsible>
    </div>
  );
};
