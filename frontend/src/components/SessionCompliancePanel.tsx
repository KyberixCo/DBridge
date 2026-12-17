import { useCallback, useEffect, useState } from 'react';
import { ListSessionCompliance } from '../../wailsjs/go/main/App';
import { models } from '../../wailsjs/go/models';
import { InlineError, SectionLabel, StatusPill, errorText, type PillTone } from './ui';
import { useI18n } from '../i18n/LanguageContext';

const statusTone: Record<string, PillTone> = {
  observed: 'ok',
  not_observed: 'warn',
  insufficient: 'neutral',
};

const toolTone: Record<string, PillTone> = {
  success: 'ok',
  late: 'warn',
  failed: 'danger',
  missing: 'neutral',
};

/** Session-start compliance derived only from recorded DBridge MCP traces. */
export function SessionCompliancePanel({
  project = '',
  refreshKey = 0,
  active = true,
}: {
  project?: string;
  refreshKey?: number;
  active?: boolean;
}) {
  const { t, language } = useI18n();
  const labels = t.shell.trace.compliance;
  const [rows, setRows] = useState<models.SessionCompliance[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState('');

  const load = useCallback(async () => {
    try {
      setRows((await ListSessionCompliance(project)) ?? []);
      setError('');
    } catch (err) {
      setError(errorText(err, t));
    } finally {
      setLoaded(true);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [project]);

  useEffect(() => {
    if (!active) return;
    setLoaded(false);
    load();
  }, [active, load, refreshKey]);

  return (
    <section className="border border-border-subtle p-4 space-y-2">
      <SectionLabel>{labels.title}</SectionLabel>
      <p className="text-[11px] font-mono text-fg-subtle leading-snug">{labels.description}</p>
      <InlineError message={error} />
      {loaded && !error && rows.length === 0 && <p className="text-xs font-mono text-fg-subtle">{labels.empty}</p>}
      {rows.length > 0 && (
        <div className="overflow-x-auto">
          <table className="w-full text-xs font-mono">
            <thead>
              <tr className="text-left text-fg-subtle border-b border-border-subtle">
                <th className="py-1.5 pr-2 font-normal">{labels.session}</th>
                <th className="py-1.5 pr-2 font-normal">{labels.agent}</th>
                <th className="py-1.5 pr-2 font-normal">{labels.started}</th>
                <th className="py-1.5 pr-2 font-normal">{labels.status}</th>
                <th className="py-1.5 pr-2 font-normal">{labels.hardeningRules}</th>
                <th className="py-1.5 pr-2 font-normal">{labels.memContext}</th>
                <th className="py-1.5 font-normal">{labels.firstOtherTool}</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((row) => (
                <tr key={row.sessionId} className="border-b border-border-subtle last:border-b-0 align-top">
                  <td className="py-1.5 pr-2 text-fg break-all" title={row.sessionId}>
                    {row.sessionId.slice(0, 12)}
                  </td>
                  <td className="py-1.5 pr-2 text-fg-muted">{row.agent || t.shell.trace.unknownAgent}</td>
                  <td className="py-1.5 pr-2 text-fg-muted whitespace-nowrap">
                    {new Date(row.startedAt).toLocaleString(language)}
                  </td>
                  <td className="py-1.5 pr-2">
                    <StatusPill tone={statusTone[row.status] || 'neutral'} title={row.reason || undefined}>
                      {labels.statuses[row.status as keyof typeof labels.statuses] || row.status}
                    </StatusPill>
                  </td>
                  <td className="py-1.5 pr-2">
                    <StatusPill tone={toolTone[row.hardeningRules] || 'neutral'}>
                      {labels.toolStates[row.hardeningRules as keyof typeof labels.toolStates] || row.hardeningRules}
                    </StatusPill>
                  </td>
                  <td className="py-1.5 pr-2">
                    <StatusPill tone={toolTone[row.memContext] || 'neutral'}>
                      {labels.toolStates[row.memContext as keyof typeof labels.toolStates] || row.memContext}
                    </StatusPill>
                  </td>
                  <td className="py-1.5 text-fg-muted break-all">{row.firstOtherTool || labels.none}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
