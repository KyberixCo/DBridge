import React, { useEffect, useRef, useState } from 'react';
import { Loader2, ShieldCheck, Trash2, Fingerprint, KeyRound, Lock } from '../../icons';
import { hardening, models } from '../../../wailsjs/go/models';
import { TestSSHProfile, TrustSSHHostKey, SetSSHProfileMCPEnabled } from '../../../wailsjs/go/main/App';
import { Tabs } from '../ui/Tabs';
import { Button } from '../ui/Button';
import { StatusPill } from '../ui/StatusPill';
import { InfoRow, InlineError, SectionLabel, Checkbox } from '../ui/form';
import { useConfirm } from '../ui/ConfirmDialog';
import { useI18n } from '../../i18n/LanguageContext';
import { errorText } from '../ui/errorText';
import { formatDate } from '../memory/ui';
import { SshConnectionFields, SshAuthFields } from './SshAuthFields';
import { SshPolicyEditor } from './SshPolicyEditor';
import { SshTestBanner } from './SshTestBanner';
import { VisibilityBlock } from '../projects/VisibilityBlock';
import { auditMatchesHost, hostKeyFile, patchSsh, sshPayload } from './sshModel';

interface Props {
  profile: models.SSHProfile;
  auditLogs: models.AuditLogEntry[];
  autoTest?: boolean;
  onSave: (profile: models.SSHProfile) => Promise<unknown>;
  onDelete: (id: string) => Promise<void>;
  onChanged: () => Promise<void>;
  onOpenActivity: () => void;
  linkedProjects: hardening.Workspace[];
  onSetGlobal: (id: string, value: boolean) => Promise<void>;
  onOpenProject: (id: string) => void;
}

type DetailTab = 'overview' | 'policy' | 'activity' | 'settings';

export const SshDetail: React.FC<Props> = ({ profile, auditLogs, autoTest, onSave, onDelete, onChanged, onOpenActivity, linkedProjects, onSetGlobal, onOpenProject }) => {
  const { t } = useI18n();
  const { confirm, dialog } = useConfirm();
  const [tab, setTab] = useState<DetailTab>('overview');
  const [draft, setDraft] = useState(profile);
  const [staged, setStaged] = useState<models.StagedSSHKey | null>(null);
  const [result, setResult] = useState<models.SSHTestResult | null>(null);
  const [testing, setTesting] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const autoRan = useRef(false);

  useEffect(() => {
    setDraft(profile);
    setStaged(null);
  }, [profile]);

  const message = (err: any) => errorText(err, t);

  const runTest = async (p: models.SSHProfile = profile) => {
    setTesting(true);
    setError('');
    try {
      setResult(await TestSSHProfile(p));
    } catch (err) {
      setError(message(err));
    } finally {
      setTesting(false);
    }
  };

  useEffect(() => {
    if (autoTest && !autoRan.current) {
      autoRan.current = true;
      runTest(profile);
    }
  }, [autoTest]);

  const trust = async () => {
    if (!result) return;
    const ok = await confirm({
      title: t.ssh.trustBtn,
      message: t.ssh.trustConfirm(result.hostKeyFingerprint, hostKeyFile(result.hostKeyAlgorithm)),
      confirmLabel: t.ssh.trustBtn,
    });
    if (!ok) return;
    try {
      await TrustSSHHostKey(profile.id, result.hostKeyFingerprint, result.hostKeyAlgorithm);
      await onChanged();
      // Re-test so the operator sees authentication succeed with the pinned key.
      setResult(await TestSSHProfile({ ...profile, hostKeyFingerprint: result.hostKeyFingerprint } as models.SSHProfile));
    } catch (err) {
      setError(message(err));
    }
  };

  const toggleExpose = async (enabled: boolean) => {
    setError('');
    try {
      await SetSSHProfileMCPEnabled(profile.id, enabled);
      await onChanged();
    } catch (err) {
      setError(message(err));
    }
  };

  const save = async () => {
    if (!draft.name.trim() || !draft.host.trim() || !draft.username.trim()) {
      setError(t.ssh.requiredError);
      return;
    }
    setSaving(true);
    setError('');
    try {
      await onSave(sshPayload(draft, staged));
    } catch (err) {
      setError(message(err));
    } finally {
      setSaving(false);
    }
  };

  const remove = async () => {
    const ok = await confirm({
      title: t.common.delete,
      message: `${t.ssh.confirmDelete}\n\n${profile.name}`,
      confirmLabel: t.common.delete,
      tone: 'danger',
    });
    if (ok) await onDelete(profile.id);
  };

  const mode = profile.policy?.mode || 'read_only';
  const modeLabel = mode === 'full' ? t.ssh.modeFull : mode === 'allowlist' ? t.ssh.modeAllowlist : t.ssh.modeReadOnly;
  const trusted = !!profile.hostKeyFingerprint;
  const hostLogs = auditLogs.filter((l) => auditMatchesHost(l, profile)).slice(0, 50);

  const saveBar = (
    <div className="flex items-center justify-between pt-4 border-t border-border-subtle">
      <Button variant="danger" icon={<Trash2 className="w-3.5 h-3.5" />} onClick={remove}>
        {t.common.delete}
      </Button>
      <Button variant="primary" disabled={saving} onClick={save}>
        {saving ? t.ssh.saving : t.common.save}
      </Button>
    </div>
  );

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-start justify-between gap-x-4 gap-y-3">
        <div className="min-w-0 flex-1 basis-[14rem]">
          <div className="flex items-center gap-2">
            <h3 className="text-base font-black font-mono text-fg truncate">{profile.name}</h3>
            <StatusPill tone={mode === 'full' ? 'danger' : mode === 'allowlist' ? 'info' : 'ok'}>{modeLabel}</StatusPill>
          </div>
          <p className="text-xs font-mono text-fg-subtle mt-0.5">
            {profile.username}@{profile.host}:{profile.port || 22}
          </p>
          {profile.description && <p className="text-xs font-mono text-fg-muted mt-1">{profile.description}</p>}
        </div>
      </div>

      <Tabs
        value={tab}
        onChange={setTab}
        items={[
          { id: 'overview', label: t.shell.common.overview },
          { id: 'policy', label: t.shell.ssh.tabPolicy },
          { id: 'activity', label: t.shell.nav.activity, count: hostLogs.length },
          { id: 'settings', label: t.shell.common.settings },
        ]}
      />

      {tab === 'overview' && (
        <div className="space-y-5 max-w-xl">
          <div className="p-3 border border-border-subtle">
            <Checkbox
              checked={profile.mcpEnabled}
              onChange={toggleExpose}
              label={t.shell.ssh.exposeToAgent}
              hint={profile.mcpEnabled ? t.shell.ssh.exposedHint : t.shell.ssh.notExposedHint}
            />
          </div>

          <VisibilityBlock
            global={!!profile.global}
            linkedProjects={linkedProjects}
            onToggleGlobal={(v) => onSetGlobal(profile.id, v)}
            onOpenProject={onOpenProject}
          />

          <div>
            <SectionLabel>{t.shell.ssh.target}</SectionLabel>
            <div className="mt-2">
              <InfoRow label={t.shell.ssh.target}>
                {profile.username}@{profile.host}:{profile.port || 22}
              </InfoRow>
              <InfoRow label={t.ssh.auth}>
                <span className="inline-flex items-center gap-1">
                  {profile.authMethod === 'key' ? <KeyRound className="w-3 h-3 text-accent" /> : <Lock className="w-3 h-3 text-fg-muted" />}
                  {profile.authMethod === 'key' ? `${t.ssh.authKey}${profile.keyType || profile.keyFormat ? ` · ${profile.keyType || profile.keyFormat}` : ''}` : t.ssh.authPassword}
                </span>
              </InfoRow>
              <InfoRow label={t.ssh.hostKey}>
                {trusted ? (
                  <span className="inline-flex items-center gap-1 text-accent" title={profile.hostKeyFingerprint}>
                    <Fingerprint className="w-3 h-3" />
                    {t.ssh.hostKeyTrusted} {profile.hostKeyFingerprint.slice(7, 19)}…
                  </span>
                ) : (
                  <span className="text-warn">{t.ssh.hostKeyMissing}</span>
                )}
              </InfoRow>
              {trusted && <InfoRow label={t.shell.ssh.trustedAt}>{formatDate(profile.hostKeyTrustedAt)}</InfoRow>}
            </div>
          </div>

          <div className="space-y-3">
            <Button
              disabled={testing}
              onClick={() => runTest()}
              icon={testing ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <ShieldCheck className="w-3.5 h-3.5" />}
            >
              {testing ? t.ssh.testing : t.ssh.testBtn}
            </Button>
            {result && <SshTestBanner result={result} onTrust={trust} />}
          </div>
          <InlineError message={error} />
        </div>
      )}

      {tab === 'policy' && (
        <div className="max-w-2xl space-y-5">
          <SshPolicyEditor
            key={profile.id}
            policy={draft.policy}
            hostLabel={profile.name}
            onChange={(policy) => setDraft((prev) => patchSsh(prev, { policy }))}
          />
          <InlineError message={error} />
          {saveBar}
        </div>
      )}

      {tab === 'activity' && (
        <div className="max-w-3xl">
          {hostLogs.length === 0 ? (
            <p className="text-xs font-mono text-fg-subtle py-6">{t.shell.ssh.noActivity}</p>
          ) : (
            <div className="divide-y divide-border-subtle">
              {hostLogs.map((l) => (
                <div key={l.id} className="py-2 flex items-center gap-3 text-xs font-mono">
                  <span className={`w-1.5 h-1.5 rounded-full shrink-0 ${l.allowed ? 'bg-accent' : 'bg-danger'}`} />
                  <span className="text-info shrink-0">{l.toolName}</span>
                  <span className="text-fg-muted truncate flex-1">{l.query}</span>
                  <span className="text-[10px] text-fg-disabled shrink-0">{formatDate(l.timestamp)}</span>
                </div>
              ))}
            </div>
          )}
          <button onClick={onOpenActivity} className="mt-3 text-[11px] font-mono text-accent hover:underline cursor-pointer">
            {t.shell.common.viewAllActivity}
          </button>
        </div>
      )}

      {tab === 'settings' && (
        <div className="max-w-xl space-y-6">
          <SshConnectionFields form={draft} onChange={(patch) => setDraft((prev) => patchSsh(prev, patch))} />
          <SshAuthFields
            form={draft}
            onChange={(patch) => setDraft((prev) => patchSsh(prev, patch))}
            staged={staged}
            onStage={setStaged}
            onError={setError}
          />
          <InlineError message={error} />
          {saveBar}
        </div>
      )}
      {dialog}
    </div>
  );
};
