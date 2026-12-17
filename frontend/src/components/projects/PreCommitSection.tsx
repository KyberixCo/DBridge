import { useCallback, useEffect, useState } from 'react';
import { HarnessPreCommitStatuses, HarnessSetPreCommit } from '../../../wailsjs/go/main/App';
import type { repocheck } from '../../../wailsjs/go/models';
import { Button, InlineError, SectionLabel, errorText } from '../ui';
import { useI18n } from '../../i18n/LanguageContext';

export function PreCommitSection({ projectId }: { projectId: string }) {
  const { t } = useI18n();
  const h = t.hardening;
  const [rows, setRows] = useState<repocheck.HookStatus[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const load = useCallback(async () => setRows((await HarnessPreCommitStatuses(projectId)) ?? []), [projectId]);

  useEffect(() => {
    load().catch((err) => setError(errorText(err, t)));
  }, [load, t]);

  async function update(row: repocheck.HookStatus) {
    setBusy(true);
    setError('');
    try {
      await HarnessSetPreCommit(projectId, row.repository, row.state === 'available');
      await load();
    } catch (err) {
      setError(errorText(err, t));
    } finally {
      setBusy(false);
    }
  }

  const states: Record<string, string> = {
    available: h.preCommitAvailable,
    managed: h.preCommitManaged,
    inactive: h.preCommitInactive,
    external: h.preCommitExternal,
    blocked: h.preCommitManual,
  };

  return (
    <section className="border border-border rounded-lg p-4 space-y-2">
      <SectionLabel>{h.preCommitTitle}</SectionLabel>
      <p className="text-xs text-fg-muted">{h.preCommitDescription}</p>
      <InlineError message={error} />
      {rows.map((row) => (
        <div key={row.repository} className="flex justify-between items-center gap-2 border-b border-border-subtle py-1.5">
          <div className="min-w-0">
            <div className="text-xs break-all">{row.repository}</div>
            <div className="text-xs text-fg-muted" title={row.message}>{states[row.state]}</div>
            {(row.state === 'external' || row.state === 'blocked') && (
              <code className="text-xs">dbridge check --staged || exit $?</code>
            )}
          </div>
          {(row.state === 'available' || row.state === 'managed' || row.state === 'inactive') && (
            <Button size="sm" disabled={busy} onClick={() => update(row)}>
              {row.state === 'available' ? h.preCommitInstall : h.preCommitRemove}
            </Button>
          )}
        </div>
      ))}
    </section>
  );
}
