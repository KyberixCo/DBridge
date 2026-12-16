import React, { useEffect, useState } from 'react';
import { ChevronDown, ChevronRight } from 'lucide-react';
import { GetTrace } from '../../wailsjs/go/main/App';
import { models } from '../../wailsjs/go/models';
import { useI18n } from '../i18n/LanguageContext';
import { InlineError, SectionLabel } from './ui/form';
import { PillTone, StatusPill } from './ui/StatusPill';

const tones: Record<string, PillTone> = { success: 'ok', blocked: 'warn', error: 'danger', cancelled: 'neutral', notification: 'info' };

interface Group {
  key: string;
  session: string;
  entries: models.TraceEntry[];
}

function groupEntries(entries: models.TraceEntry[]) {
  const groups = new Map<string, Group>();
  for (const entry of entries) {
    // No session ID means no correlation, even if the client name matches.
    const key = entry.sessionId ? `session:${entry.sessionId}` : `entry:${entry.id}`;
    const existing = groups.get(key);
    if (existing) existing.entries.push(entry);
    else groups.set(key, { key, session: entry.sessionId, entries: [entry] });
  }
  return Array.from(groups.values());
}

interface Props { entries: models.TraceEntry[]; openId: number | null; onToggle: (id: number) => void }

export function TraceTimeline({ entries, openId, onToggle }: Props) {
  const { t, language } = useI18n();
  const labels = t.shell.trace;
  return (
    <div className="space-y-2">
      {groupEntries(entries).map(group => (
        <section key={group.key} className="border border-border bg-surface-1 font-mono">
          {group.session && (
            <h3 className="flex flex-wrap items-center gap-2 border-b border-border px-3 py-1.5 text-[11px] text-fg-muted bg-surface-1">
              <span className="font-bold text-accent">{labels.session}</span>
              <span className="break-all select-text">{group.session}</span>
              <StatusPill dot={false}>{group.entries[0].transport}</StatusPill>
            </h3>
          )}
          <ul className="divide-y divide-border-subtle">
            {group.entries.map(entry => {
              const open = entry.id === openId;
              const time = new Date(entry.timestamp);
              const secondary = [entry.agent || labels.unknownAgent, entry.project, entry.repo, !group.session && entry.transport].filter(Boolean);
              const outcome = Object.entries(labels.outcomes).find(([key]) => key === entry.outcome);
              return (
                <li key={entry.id}>
                  <button type="button" aria-expanded={open} aria-controls={open ? `trace-detail-${entry.id}` : undefined}
                    onClick={() => onToggle(entry.id)} className="w-full px-3 py-2 flex gap-2 items-start text-left hover:bg-surface-3 cursor-pointer">
                    {open ? <ChevronDown className="w-4 h-4 shrink-0 text-accent" /> : <ChevronRight className="w-4 h-4 shrink-0 text-fg-muted" />}
                    <span className="flex-1 min-w-0">
                      <span className="block text-xs font-bold text-fg break-words">{entry.tool || entry.method || labels.unknownMethod}</span>
                      <span className="block text-[11px] text-fg-muted break-words">{secondary.join(' · ')}</span>
                    </span>
                    <span className="flex items-end flex-col gap-1 shrink-0">
                      <StatusPill tone={outcome ? tones[outcome[0]] : 'neutral'}>{outcome?.[1] ?? entry.outcome}</StatusPill>
                      {Number.isFinite(time.getTime()) && <time dateTime={time.toISOString()} className="text-[10px] text-fg-muted">{time.toLocaleString(language)}</time>}
                    </span>
                  </button>
                  {open && <TraceDetail key={entry.id} id={entry.id} />}
                </li>
              );
            })}
          </ul>
        </section>
      ))}
    </div>
  );
}

function TraceDetail({ id }: { id: number }) {
  const { t, language } = useI18n();
  const labels = t.shell.trace;
  const [entry, setEntry] = useState<models.TraceEntry | null>(null);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    let ignore = false;
    GetTrace(id).then(detail => { if (!ignore) setEntry(detail); }).catch(() => { if (!ignore) setFailed(true); });
    return () => { ignore = true; };
  }, [id]);

  return (
    <div id={`trace-detail-${id}`} className="border-t border-border p-3 space-y-3" aria-live="polite">
      {failed ? <InlineError message={labels.detailFailed} /> : !entry ? <p className="text-xs text-fg-muted">{t.common.loading}</p> : (
        <>
          <dl className="grid grid-cols-2 lg:grid-cols-4 gap-2 text-xs select-text">
            {[[labels.method, entry.method], [labels.tool, entry.tool], [labels.target, entry.target],
              [labels.duration, `${entry.durationMs.toLocaleString(language)} ms`]].map(([label, value]) => (
              <div key={label} className="min-w-0">
                <dt className="text-[11px] text-fg-muted">{label}</dt>
                <dd className="text-fg break-words">{value || '—'}</dd>
              </div>
            ))}
          </dl>
          <div className="grid grid-cols-1 xl:grid-cols-2 gap-3">
            {[[labels.request, entry.request], [labels.response, entry.response]].map(([label, value]) => (
              <div key={label} className="min-w-0 space-y-1">
                <SectionLabel>{label}</SectionLabel>
                <pre className="max-h-60 overflow-auto whitespace-pre-wrap break-words border border-border bg-surface-1 p-2 text-xs text-fg select-text">{value || labels.noSnapshot}</pre>
              </div>
            ))}
          </div>
        </>
      )}
    </div>
  );
}
