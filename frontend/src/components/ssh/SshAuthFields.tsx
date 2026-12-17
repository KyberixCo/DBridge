import React from 'react';
import { KeyRound, FileKey } from '../../icons';
import { models } from '../../../wailsjs/go/models';
import { StageSSHKeyFile } from '../../../wailsjs/go/main/App';
import { Field, SectionLabel, inputClass, textareaClass } from '../ui/form';
import { Segmented } from '../ui/Segmented';
import { Button } from '../ui/Button';
import { useI18n } from '../../i18n/LanguageContext';
import { errorText } from '../ui/errorText';

interface CommonProps {
  form: models.SSHProfile;
  onChange: (patch: Partial<models.SSHProfile>) => void;
}

export const SshConnectionFields: React.FC<CommonProps> = ({ form, onChange }) => {
  const { t } = useI18n();
  return (
    <section className="space-y-3">
      <SectionLabel>{t.shell.ssh.sectionConnection}</SectionLabel>
      <Field label={t.ssh.name}>
        <input className={inputClass} value={form.name} onChange={(e) => onChange({ name: e.target.value })} placeholder="web-staging-01" />
      </Field>
      <div className="grid grid-cols-6 gap-3">
        <Field label={t.ssh.host} className="col-span-4">
          <input className={inputClass} value={form.host} onChange={(e) => onChange({ host: e.target.value })} placeholder="10.0.0.12 / host.example.com" />
        </Field>
        <Field label={t.ssh.port} className="col-span-2">
          <input type="number" min={1} max={65535} className={inputClass} value={form.port || 22} onChange={(e) => onChange({ port: parseInt(e.target.value) || 22 })} />
        </Field>
      </div>
      <Field label={t.ssh.username}>
        <input className={inputClass} value={form.username} onChange={(e) => onChange({ username: e.target.value })} placeholder="deploy" autoComplete="off" />
      </Field>
      <Field label={t.ssh.descriptionLabel}>
        <input className={inputClass} value={form.description || ''} onChange={(e) => onChange({ description: e.target.value })} placeholder={t.ssh.descriptionHint} />
      </Field>
    </section>
  );
};

interface AuthProps extends CommonProps {
  staged: models.StagedSSHKey | null;
  onStage: (key: models.StagedSSHKey | null) => void;
  onError: (message: string) => void;
}

export const SshAuthFields: React.FC<AuthProps> = ({ form, onChange, staged, onStage, onError }) => {
  const { t } = useI18n();

  const loadKey = async () => {
    onError('');
    try {
      const res = await StageSSHKeyFile();
      if (res) {
        onStage(res);
        onChange({ privateKey: '' });
      }
    } catch (err: any) {
      onError(errorText(err, t));
    }
  };

  return (
    <section className="space-y-3">
      <div className="flex items-center justify-between">
        <SectionLabel>{t.shell.ssh.sectionAuth}</SectionLabel>
        <Segmented
          size="sm"
          value={form.authMethod === 'password' ? 'password' : 'key'}
          onChange={(m) => onChange({ authMethod: m })}
          items={[
            { id: 'key', label: t.ssh.authKey },
            { id: 'password', label: t.ssh.authPassword },
          ]}
        />
      </div>

      {form.authMethod === 'password' ? (
        <Field label={t.ssh.password}>
          <input
            type="password"
            autoComplete="new-password"
            className={inputClass}
            value={form.password || ''}
            onChange={(e) => onChange({ password: e.target.value })}
            placeholder={form.hasPassword ? t.ssh.passwordStored : ''}
          />
        </Field>
      ) : (
        <>
          <div className="space-y-2">
            <span className="text-[10px] text-fg-muted font-bold uppercase tracking-wider font-mono">{t.ssh.privateKey}</span>
            <div className="flex items-center gap-2 flex-wrap">
              <Button size="sm" icon={<FileKey className="w-3.5 h-3.5" />} onClick={loadKey}>
                {t.ssh.loadKeyFile}
              </Button>
              {staged && (
                <span className="text-[10px] font-mono text-accent break-all">
                  {staged.fileName} · {staged.format}
                  {staged.keyType ? ` · ${staged.keyType}` : ''}
                  {staged.encrypted ? ' · encrypted' : ''}
                  {staged.publicKeySha256 ? ` · ${staged.publicKeySha256}` : ''}
                </span>
              )}
              {!staged && form.hasPrivateKey && (
                <span className="text-[10px] font-mono text-fg-muted break-all">
                  <KeyRound className="w-3 h-3 inline mr-1 text-accent" />
                  {t.ssh.keyStored(form.keyFileName || form.keyType)} {form.publicKeySha256}
                </span>
              )}
            </div>
            {!staged && (
              <textarea
                className={`${textareaClass} h-20 text-[10px]`}
                value={form.privateKey || ''}
                onChange={(e) => onChange({ privateKey: e.target.value })}
                placeholder={t.ssh.pasteKey}
                spellCheck={false}
                autoComplete="off"
              />
            )}
            <p className="text-[10px] font-mono text-fg-subtle">{t.ssh.keyHint}</p>
          </div>
          <Field label={t.ssh.passphrase}>
            <input
              type="password"
              autoComplete="new-password"
              className={inputClass}
              value={form.keyPassphrase || ''}
              onChange={(e) => onChange({ keyPassphrase: e.target.value })}
              placeholder={form.hasPassphrase ? t.ssh.passphraseStored : ''}
            />
          </Field>
          {form.hasPassphrase && (
            <label className="flex items-center gap-1.5 text-[10px] font-mono text-fg-muted cursor-pointer">
              <input type="checkbox" className="accent-accent" checked={!!form.clearPassphrase} onChange={(e) => onChange({ clearPassphrase: e.target.checked })} />
              {t.ssh.clearPassphrase}
            </label>
          )}
        </>
      )}
    </section>
  );
};
