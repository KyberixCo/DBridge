import React, { useState } from 'react';
import { Loader2, ShieldCheck, PencilLine, FileText, Boxes } from '../../icons';
import { models } from '../../../wailsjs/go/models';
import { TestConnection } from '../../../wailsjs/go/main/App';
import { Modal } from '../ui/Modal';
import { Button } from '../ui/Button';
import { InlineError, InfoRow } from '../ui/form';
import { useI18n } from '../../i18n/LanguageContext';
import { errorText } from '../ui/errorText';
import { ConnectionFields, blankConnection, patchConnection } from './ConnectionFields';
import { ConnectionImport, ImportSource } from './ConnectionImport';
import { TestBanner } from './TestBanner';

interface Props {
  onClose: () => void;
  onSave: (profile: models.ConnectionProfile) => Promise<void>;
}

type Source = 'manual' | ImportSource;

export const DatabaseWizard: React.FC<Props> = ({ onClose, onSave }) => {
  const { t } = useI18n();
  const [step, setStep] = useState(1);
  const [source, setSource] = useState<Source>('manual');
  const [form, setForm] = useState<models.ConnectionProfile>(blankConnection());
  const [testing, setTesting] = useState(false);
  const [saving, setSaving] = useState(false);
  const [result, setResult] = useState<models.ConnectionTestResult | null>(null);
  const [error, setError] = useState('');

  const change = (patch: Partial<models.ConnectionProfile>) => {
    setForm((prev) => patchConnection(prev, patch));
    setResult(null);
    setError('');
  };

  const detailsValid = !!form.name.trim() && !!form.host.trim() && !!form.username.trim();

  const next = () => {
    if (step === 2 && !detailsValid) {
      setError(t.modal.requiredFieldsError);
      return;
    }
    setError('');
    setStep(step + 1);
  };

  const runTest = async () => {
    setTesting(true);
    setResult(null);
    setError('');
    try {
      setResult(await TestConnection(form));
    } catch (err: any) {
      setError(errorText(err, t));
    } finally {
      setTesting(false);
    }
  };

  const save = async () => {
    setSaving(true);
    setError('');
    try {
      await onSave(form);
      onClose();
    } catch (err: any) {
      setError(errorText(err, t));
    } finally {
      setSaving(false);
    }
  };

  const sources: { id: Source; label: string; desc: string; icon: React.ReactNode }[] = [
    { id: 'manual', label: t.shell.databases.sourceManual, desc: t.shell.databases.sourceManualDesc, icon: <PencilLine className="w-4 h-4" /> },
    { id: 'tns', label: t.shell.databases.sourceTns, desc: t.shell.databases.sourceTnsDesc, icon: <FileText className="w-4 h-4" /> },
    { id: 'dbeaver', label: t.shell.databases.sourceDbeaver, desc: t.shell.databases.sourceDbeaverDesc, icon: <Boxes className="w-4 h-4" /> },
  ];

  const stepTitles = [t.shell.databases.stepSource, t.shell.databases.stepDetails, t.shell.databases.stepTest];

  return (
    <Modal
      title={t.shell.databases.wizardTitle}
      size="lg"
      onClose={onClose}
      footer={
        <div className="flex items-center justify-between">
          <span className="text-[10px] font-mono text-fg-subtle">
            {t.shell.common.stepOf(step, 3)} · {stepTitles[step - 1]}
          </span>
          <div className="flex items-center gap-2">
            {step > 1 && <Button variant="ghost" onClick={() => setStep(step - 1)}>{t.shell.common.back}</Button>}
            {step < 3 && <Button variant="primary" onClick={next}>{t.shell.common.next}</Button>}
            {step === 3 && (
              <Button variant="primary" disabled={saving} onClick={save}>
                {saving ? t.modal.savingBtn : t.modal.saveBtn}
              </Button>
            )}
          </div>
        </div>
      }
    >
      {step === 1 && (
        <div className="space-y-4">
          <p className="text-fg-muted">{t.shell.databases.sourceQuestion}</p>
          <div className="grid grid-cols-3 gap-3">
            {sources.map((s) => (
              <button
                key={s.id}
                type="button"
                onClick={() => setSource(s.id)}
                className={`text-left p-3 border cursor-pointer transition-colors ${
                  source === s.id ? 'border-accent bg-accent/5' : 'border-border hover:border-border-strong'
                }`}
              >
                <div className={source === s.id ? 'text-accent' : 'text-fg-muted'}>{s.icon}</div>
                <div className="mt-2 text-xs font-bold text-fg">{s.label}</div>
                <div className="mt-0.5 text-[10px] text-fg-subtle leading-snug">{s.desc}</div>
              </button>
            ))}
          </div>
          {source !== 'manual' && (
            <div className="pt-3 border-t border-border-subtle">
              <ConnectionImport source={source} onApply={(fn) => setForm((prev) => patchConnection(prev, fn(prev)))} />
            </div>
          )}
        </div>
      )}

      {step === 2 && <ConnectionFields value={form} onChange={change} />}

      {step === 3 && (
        <div className="space-y-4">
          <div>
            <InfoRow label={t.modal.nameLabel}>{form.name}</InfoRow>
            <InfoRow label={t.connections.hostPort}>{form.host}:{form.port}</InfoRow>
            <InfoRow label={form.isSid ? t.modal.sidLabel : t.modal.serviceNameLabel}>{form.isSid ? form.sid : form.serviceName}</InfoRow>
            <InfoRow label={t.connections.user}>{form.username}</InfoRow>
          </div>
          <div className="flex items-center gap-3">
            <Button
              disabled={testing}
              onClick={runTest}
              icon={testing ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <ShieldCheck className="w-3.5 h-3.5" />}
            >
              {testing ? t.modal.testingBtn : t.modal.testBtn}
            </Button>
            <span className="text-[10px] text-fg-subtle">{t.shell.databases.testOptional}</span>
          </div>
          {result && <TestBanner result={result} />}
        </div>
      )}

      <InlineError message={error} />
    </Modal>
  );
};
