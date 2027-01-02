import React from 'react';
import { coderepo } from '../../../wailsjs/go/models';
import { CodeCancel } from '../../../wailsjs/go/main/App';
import { useI18n } from '../../i18n/LanguageContext';
import { Button } from '../ui/Button';
import { InlineError } from '../ui/form';
import { CodeQuery } from './useCodeQuery';

export const location = (row: { path: string; line: number }) => `${row.path}:${row.line}`;

export const Muted: React.FC<{ children: React.ReactNode }> = ({ children }) => (
  <p className="text-[11px] font-mono text-fg-muted leading-relaxed">{children}</p>
);

export const Warning: React.FC<{ children: React.ReactNode }> = ({ children }) => (
  <div className="p-2.5 bg-warn/10 border border-warn/50 text-warn font-mono text-xs break-words">{children}</div>
);

/** Loading, cancel and error states of one query. Renders nothing once answered. */
export function QueryState<T>({ query }: { query: CodeQuery<T> }) {
  const { t } = useI18n();
  if (query.loading) {
    return (
      <div className="flex items-center gap-3" role="status">
        <Muted>{t.code.loading}</Muted>
        <Button size="sm" variant="ghost" onClick={() => { query.cancel(); CodeCancel(); }}>
          {t.code.cancel}
        </Button>
      </div>
    );
  }
  if (!query.error) return null;
  return (
    <div className="space-y-2">
      {query.error === 'canceled' ? <Muted>{t.code.canceled}</Muted> : <InlineError message={t.code.errors[query.error]} />}
      <Button size="sm" onClick={query.retry}>
        {t.code.retry}
      </Button>
    </div>
  );
}

/** What the snapshot behind an answer is worth. */
export const SnapshotNotice: React.FC<{ state: { stale: boolean; incomplete: boolean; omittedCount: number; partialCount: number } }> = ({ state }) => {
  const { t } = useI18n();
  return (
    <>
      {state.stale && <Warning>{t.code.notice.stale}</Warning>}
      {state.omittedCount > 0 && <Warning>{t.code.notice.incomplete(state.omittedCount)}</Warning>}
      {state.partialCount > 0 && <Warning>{t.code.notice.partial(state.partialCount)}</Warning>}
    </>
  );
};

export const sameDeclaration = (a?: coderepo.Declaration, b?: coderepo.Declaration) =>
  !!a && !!b && a.path === b.path && a.line === b.line && a.column === b.column && a.name === b.name && a.kind === b.kind && a.version === b.version;

/** Declarations identified by location, so that same-named ones stay distinct. */
export const DeclarationList: React.FC<{
  rows: coderepo.SourcedDeclaration[];
  selected?: coderepo.Declaration;
  onSelect: (declaration: coderepo.Declaration) => void;
}> = ({ rows, selected, onSelect }) => (
  <ul className="space-y-2">
    {rows.map(({ declaration: d, source }) => (
      <li key={`${d.path}:${d.line}:${d.column}:${d.kind}:${d.name}:${d.version}`}>
        <button
          onClick={() => onSelect(d)}
          className={`w-full text-left border p-2 cursor-pointer transition-colors ${
            sameDeclaration(d, selected) ? 'border-accent bg-surface-2' : 'border-border-subtle hover:border-border-strong'
          }`}
        >
          <div className="flex items-baseline justify-between gap-2">
            <span className="text-xs font-mono font-bold text-fg break-all">{d.name}</span>
            <span className="text-[10px] font-mono text-fg-subtle shrink-0">
              {d.kind} · {d.language}
            </span>
          </div>
          <div className="text-[10px] font-mono text-fg-muted break-all">{location(d)}</div>
          {source && <pre className="mt-1 text-[10px] font-mono text-fg-muted overflow-hidden whitespace-pre max-h-12">{source}</pre>}
        </button>
      </li>
    ))}
  </ul>
);
