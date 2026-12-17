import React, { useEffect, useState } from 'react';
import { models } from '../../../wailsjs/go/models';
import { GetDefaultSSHPolicy } from '../../../wailsjs/go/main/App';
import { Modal } from '../ui/Modal';
import { Button } from '../ui/Button';
import { InlineError, InfoRow } from '../ui/form';
import { useI18n } from '../../i18n/LanguageContext';
import { errorText } from '../ui/errorText';
import { SshConnectionFields, SshAuthFields } from './SshAuthFields';
import { SshPolicyEditor } from './SshPolicyEditor';
import { blankSsh, patchSsh, sshPayload } from './sshModel';

interface Props {
  onClose: () => void;
  /** Resolves with the saved profile so the page can open it and run the first test. */
  onSave: (profile: models.SSHProfile) => Promise<models.SSHProfile | void>;
  onCreated: (profile: models.SSHProfile) => void;
}

export const SshWizard: React.FC<Props> = ({ onClose, onSave, onCreated }) => {
  const { t } = useI18n();
  const [step, setStep] = useState(1);
  const [form, setForm] = useState<models.SSHProfile>(blankSsh());
  const [staged, setStaged] = useState<models.StagedSSHKey | null>(null);
  const [policyKey, setPolicyKey] = useState(0);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    GetDefaultSSHPolicy()
      .then((policy) => {
        if (policy) {
          setForm((prev) => patchSsh(prev, { policy }));
          setPolicyKey((k) => k + 1);
        }
      })
      .catch(() => {});
  }, []);

  const change = (patch: Partial<models.SSHProfile>) => {
    setForm((prev) => patchSsh(prev, patch));
    setError('');
  };

  const next = () => {
    if (step === 1 && (!form.name.trim() || !form.host.trim() || !form.username.trim())) {
      setError(t.ssh.requiredError);
      return;
    }
    setError('');
    setStep(step + 1);
  };

  const save = async () => {
    setSaving(true);
    setError('');
    try {
      const saved = await onSave(sshPayload(form, staged));
      if (saved) onCreated(saved);
      onClose();
    } catch (err: any) {
      setError(errorText(err, t));
    } finally {
      setSaving(false);
    }
  };

  const titles = [t.shell.ssh.stepConnection, t.shell.ssh.stepAuth, t.shell.ssh.stepPolicy, t.shell.ssh.stepSave];
  const mode = form.policy?.mode || 'read_only';
  const modeLabel = mode === 'full' ? t.ssh.modeFull : mode === 'allowlist' ? t.ssh.modeAllowlist : t.ssh.modeReadOnly;

  return (
    <Modal
      title={t.ssh.modalNew}
      size="lg"
      onClose={onClose}
      footer={
        <div className="flex items-center justify-between">
          <span className="text-[10px] font-mono text-fg-subtle">
            {t.shell.common.stepOf(step, 4)} · {titles[step - 1]}
          </span>
          <div className="flex items-center gap-2">
            {step > 1 && <Button variant="ghost" onClick={() => setStep(step - 1)}>{t.shell.common.back}</Button>}
            {step < 4 && <Button variant="primary" onClick={next}>{t.shell.common.next}</Button>}
            {step === 4 && (
              <Button variant="primary" disabled={saving} onClick={save}>
                {saving ? t.ssh.saving : t.shell.ssh.saveAndTest}
              </Button>
            )}
          </div>
        </div>
      }
    >
      {step === 1 && <SshConnectionFields form={form} onChange={change} />}
      {step === 2 && <SshAuthFields form={form} onChange={change} staged={staged} onStage={setStaged} onError={setError} />}
      {step === 3 && (
        <SshPolicyEditor
          key={policyKey}
          policy={form.policy}
          hostLabel={form.name || form.host}
          onChange={(policy) => change({ policy })}
        />
      )}
      {step === 4 && (
        <div className="space-y-4">
          <div>
            <InfoRow label={t.ssh.name}>{form.name}</InfoRow>
            <InfoRow label={t.shell.ssh.target}>{form.username}@{form.host}:{form.port || 22}</InfoRow>
            <InfoRow label={t.ssh.auth}>{form.authMethod === 'key' ? t.ssh.authKey : t.ssh.authPassword}</InfoRow>
            <InfoRow label={t.ssh.mode}>{modeLabel}</InfoRow>
          </div>
          <p className="text-fg-muted leading-relaxed">{t.shell.ssh.saveAndTestHint}</p>
          <p className="text-[10px] text-fg-subtle">{t.ssh.securityNote}</p>
        </div>
      )}
      <InlineError message={error} />
    </Modal>
  );
};
