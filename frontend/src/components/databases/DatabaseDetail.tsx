import React, { useEffect, useState } from 'react';
import { Loader2, ShieldCheck, TerminalSquare, Trash2, Check } from '../../icons';
import { hardening, models } from '../../../wailsjs/go/models';
import { TestConnection } from '../../../wailsjs/go/main/App';
import { Tabs } from '../ui/Tabs';
import { Button } from '../ui/Button';
import { StatusPill } from '../ui/StatusPill';
import { InfoRow, InlineError, SectionLabel } from '../ui/form';
import { useConfirm } from '../ui/ConfirmDialog';
import { useI18n } from '../../i18n/LanguageContext';
import { errorText } from '../ui/errorText';
import { ConnectionFields, patchConnection } from './ConnectionFields';
import { TestBanner, failedTest } from './TestBanner';
import { VisibilityBlock } from '../projects/VisibilityBlock';

interface Props {
  connection: models.ConnectionProfile;
  isActive: boolean;
  testResult?: models.ConnectionTestResult;
  onTestResult: (id: string, result: models.ConnectionTestResult) => void;
  onSetActive: (id: string) => Promise<void>;
  onOpenInQuery: (id: string) => Promise<void>;
  onSave: (profile: models.ConnectionProfile) => Promise<void>;
  onDelete: (id: string) => Promise<void>;
  linkedProjects: hardening.Workspace[];
  onSetGlobal: (id: string, value: boolean) => Promise<void>;
  onOpenProject: (id: string) => void;
}

type DetailTab = 'overview' | 'settings';

export const DatabaseDetail: React.FC<Props> = ({
  connection,
  isActive,
  testResult,
  onTestResult,
  onSetActive,
  onOpenInQuery,
  onSave,
  onDelete,
  linkedProjects,
  onSetGlobal,
  onOpenProject,
}) => {
  const { t } = useI18n();
  const { confirm, dialog } = useConfirm();
  const [tab, setTab] = useState<DetailTab>('overview');
  const [testing, setTesting] = useState(false);
  const [draft, setDraft] = useState(connection);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    setDraft(connection);
    setError('');
  }, [connection]);

  useEffect(() => {
    setTab('overview');
  }, [connection.id]);

  const runTest = async (profile: models.ConnectionProfile) => {
    setTesting(true);
    try {
      onTestResult(connection.id, await TestConnection(profile));
    } catch (err: any) {
      onTestResult(connection.id, failedTest(err?.message || String(err)));
    } finally {
      setTesting(false);
    }
  };

  const handleSave = async () => {
    if (!draft.name.trim() || !draft.host.trim() || !draft.username.trim()) {
      setError(t.modal.requiredFieldsError);
      return;
    }
    setSaving(true);
    setError('');
    try {
      await onSave(draft);
    } catch (err: any) {
      setError(errorText(err, t));
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async () => {
    const ok = await confirm({
      title: t.connections.deleteTooltip,
      message: `${t.connections.confirmDelete}\n\n${connection.name}`,
      confirmLabel: t.common.delete,
      tone: 'danger',
    });
    if (ok) await onDelete(connection.id);
  };

  const testButton = (profile: models.ConnectionProfile) => (
    <Button
      disabled={testing}
      onClick={() => runTest(profile)}
      icon={testing ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <ShieldCheck className="w-3.5 h-3.5" />}
    >
      {testing ? t.connections.testing : t.connections.testBtn}
    </Button>
  );

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-start justify-between gap-x-4 gap-y-3">
        <div className="min-w-0 flex-1 basis-[14rem]">
          <div className="flex items-center gap-2">
            <h3 className="text-base font-black font-mono text-fg truncate">{connection.name}</h3>
            {isActive && <StatusPill tone="ok">{t.common.active}</StatusPill>}
          </div>
          <p className="text-xs font-mono text-fg-subtle mt-0.5 truncate">
            {connection.username}@{connection.host}:{connection.port}
          </p>
        </div>
        <div className="flex items-center gap-2 shrink-0">
          <Button icon={<TerminalSquare className="w-3.5 h-3.5" />} onClick={() => onOpenInQuery(connection.id)}>
            {t.shell.databases.openInQuery}
          </Button>
          {isActive ? (
            <Button variant="ghost" disabled icon={<Check className="w-3.5 h-3.5" />}>
              {t.shell.databases.activeForAgent}
            </Button>
          ) : (
            <Button variant="primary" onClick={() => onSetActive(connection.id)} title={t.connections.activateTooltip}>
              {t.shell.databases.setActive}
            </Button>
          )}
        </div>
      </div>

      <Tabs
        value={tab}
        onChange={setTab}
        items={[
          { id: 'overview', label: t.shell.common.overview },
          { id: 'settings', label: t.shell.common.settings },
        ]}
      />

      {tab === 'overview' && (
        <div className="space-y-5 max-w-xl">
          <div>
            <SectionLabel>{t.shell.databases.connectionInfo}</SectionLabel>
            <div className="mt-2">
              <InfoRow label={t.connections.hostPort}>{connection.host}:{connection.port}</InfoRow>
              <InfoRow label={connection.isSid ? t.modal.sidLabel : t.modal.serviceNameLabel}>
                {connection.isSid ? connection.sid : connection.serviceName}
              </InfoRow>
              <InfoRow label={t.connections.user}>{connection.username}</InfoRow>
              <InfoRow label={t.connections.encryption}>{connection.ssl ? 'SSL/TLS' : t.shell.databases.noEncryption}</InfoRow>
            </div>
          </div>
          <VisibilityBlock
            global={!!connection.global}
            linkedProjects={linkedProjects}
            onToggleGlobal={(v) => onSetGlobal(connection.id, v)}
            onOpenProject={onOpenProject}
          />
          <div className="space-y-3">
            {testButton(connection)}
            {testResult && <TestBanner result={testResult} />}
          </div>
        </div>
      )}

      {tab === 'settings' && (
        <div className="space-y-5 max-w-xl">
          <ConnectionFields value={draft} onChange={(patch) => setDraft((prev) => patchConnection(prev, patch))} />
          <InlineError message={error} />
          <div className="flex items-center justify-between pt-4 border-t border-border-subtle">
            <Button variant="danger" icon={<Trash2 className="w-3.5 h-3.5" />} onClick={handleDelete}>
              {t.common.delete}
            </Button>
            <div className="flex items-center gap-2">
              {testButton(draft)}
              <Button variant="primary" disabled={saving} onClick={handleSave}>
                {saving ? t.modal.savingBtn : t.modal.saveBtn}
              </Button>
            </div>
          </div>
          {testResult && <TestBanner result={testResult} />}
        </div>
      )}
      {dialog}
    </div>
  );
};
