import React from 'react';
import { CodeStatus } from '../../../wailsjs/go/main/App';
import { useI18n } from '../../i18n/LanguageContext';
import { RefreshCw } from '../../icons';
import { Button } from '../ui/Button';
import { StatusPill } from '../ui/StatusPill';
import { QueryState, SnapshotNotice } from './parts';
import { useCodeQuery } from './useCodeQuery';

interface Props {
  selectionId: number;
  root: string;
  generation: number;
  onRefresh: () => void;
  onRepositoryChanged: () => void;
}

export const StatusPanel: React.FC<Props> = ({ selectionId, root, generation, onRefresh, onRepositoryChanged }) => {
  const { t, language } = useI18n();
  const s = t.code.status;
  const query = useCodeQuery(`${generation}`, () => CodeStatus(selectionId), onRepositoryChanged);
  const status = query.data;
  const fact = (label: string, value: React.ReactNode) => (
    <div className="min-w-0">
      <dt className="text-[10px] uppercase tracking-wider text-fg-subtle">{label}</dt>
      <dd className="text-fg break-all">{value}</dd>
    </div>
  );

  return (
    <section className="px-8 py-3 border-t border-border-subtle space-y-2 shrink-0 font-mono text-xs">
      <div className="flex items-start justify-between gap-4">
        <dl className="flex flex-wrap gap-x-8 gap-y-2 min-w-0">
          {fact(s.root, root)}
          {status && (
            <>
              {fact(s.refreshedAt, new Date(status.refreshedAt).toLocaleString(language))}
              {fact(s.duration, `${status.durationMs} ms`)}
              {fact(s.files, status.files)}
              {fact(s.declarations, status.declarations)}
              {fact(s.references, status.references)}
              {fact(s.omitted, status.omittedCount)}
            </>
          )}
        </dl>
        <div className="flex items-center gap-2 shrink-0">
          {status && (
            <StatusPill tone={status.stale || status.incomplete ? 'warn' : 'ok'}>
              {status.stale ? s.stale : status.incomplete ? s.partial : s.complete}
            </StatusPill>
          )}
          <Button size="sm" icon={<RefreshCw className="w-3 h-3" />} onClick={onRefresh} disabled={query.loading}>
            {t.code.refresh}
          </Button>
        </div>
      </div>
      <QueryState query={query} />
      {status && <SnapshotNotice state={status} />}
      {status && status.partial.length > 0 && (
        <details>
          <summary className="cursor-pointer text-fg-muted">{s.partialList(status.partial.length, status.partialCount)}</summary>
          <ul className="mt-1 max-h-32 overflow-y-auto text-[11px] text-fg-muted select-text">
            {status.partial.map((path) => (
              <li key={path} className="break-all">
                {path}
              </li>
            ))}
          </ul>
        </details>
      )}
      {status && status.omissions.length > 0 && (
        <details>
          <summary className="cursor-pointer text-fg-muted">{s.omittedList(status.omissions.length, status.omittedCount)}</summary>
          <ul className="mt-1 max-h-32 overflow-y-auto text-[11px] text-fg-muted select-text">
            {status.omissions.map((o) => (
              <li key={`${o.path}:${o.reason}`} className="break-all">
                {o.path} — {o.reason}
              </li>
            ))}
          </ul>
        </details>
      )}
    </section>
  );
};
