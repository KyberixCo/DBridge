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
        <section key={group.key} className="border border-[#262626] bg-[#0a0a0a] font-mono">
          {group.session && (
            <h3 className="flex flex-wrap items-center gap-2 border-b border-[#262626] px-3 py-1.5 text-[11px] text-[#a7a49c] bg-[#101010]">
              <span className="font-bold text-[#d9ff3f]">{labels.session}</span>
              <span className="break-all select-text">{group.session}</span>
              <StatusPill dot={false}>{group.entries[0].transport}</StatusPill>
            </h3>
          )}
          <ul className="divide-y divide-[#1f1f1f]">
            {group.entries.map(entry => {
              const open = entry.id === openId;
              const time = new Date(entry.timestamp);
              const secondary = [entry.agent || labels.unknownAgent, entry.project, entry.repo, !group.session && entry.transport].filter(Boolean);
              const outcome = Object.entries(labels.outcomes).find(([key]) => key === entry.outcome);
              return (
                <li key={entry.id}>
                  <button type="button" aria-expanded={open} aria-controls={open ? `trace-detail-${entry.id}` : undefined}
                    onClick={() => onToggle(entry.id)} className="w-full px-3 py-2 flex gap-2 items-start text-left hover:bg-[#141414] cursor-pointer">
                    {open ? <ChevronDown className="w-4 h-4 shrink-0 text-[#d9ff3f]" /> : <ChevronRight className="w-4 h-4 shrink-0 text-[#a7a49c]" />}
                    <span className="flex-1 min-w-0">
                      <span className="block text-xs font-bold text-[#f2efe6] break-words">{entry.tool || entry.method || labels.unknownMethod}</span>
                      <span className="block text-[11px] text-[#a7a49c] break-words">{secondary.join(' · ')}</span>
                    </span>
                    <span className="flex items-end flex-col gap-1 shrink-0">
                      <StatusPill tone={outcome ? tones[outcome[0]] : 'neutral'}>{outcome?.[1] ?? entry.outcome}</StatusPill>
                      {Number.isFinite(time.getTime()) && <time dateTime={time.toISOString()} className="text-[10px] text-[#a7a49c]">{time.toLocaleString(language)}</time>}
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
    <div id={`trace-detail-${id}`} className="border-t border-[#262626] p-3 space-y-3" aria-live="polite">
      {failed ? <InlineError message={labels.detailFailed} /> : !entry ? <p className="text-xs text-[#a7a49c]">{t.common.loading}</p> : (
        <>
          <dl className="grid grid-cols-2 lg:grid-cols-4 gap-2 text-xs select-text">
            {[[labels.method, entry.method], [labels.tool, entry.tool], [labels.target, entry.target],
              [labels.duration, `${entry.durationMs.toLocaleString(language)} ms`]].map(([label, value]) => (
              <div key={label} className="min-w-0">
                <dt className="text-[11px] text-[#a7a49c]">{label}</dt>
                <dd className="text-[#f2efe6] break-words">{value || '—'}</dd>
              </div>
            ))}
          </dl>
          <div className="grid grid-cols-1 xl:grid-cols-2 gap-3">
            {[[labels.request, entry.request], [labels.response, entry.response]].map(([label, value]) => (
              <div key={label} className="min-w-0 space-y-1">
                <SectionLabel>{label}</SectionLabel>
                <pre className="max-h-60 overflow-auto whitespace-pre-wrap break-words border border-[#262626] bg-[#101010] p-2 text-xs text-[#f2efe6] select-text">{value || labels.noSnapshot}</pre>
              </div>
            ))}
          </div>
        </>
      )}
    </div>
  );
}
