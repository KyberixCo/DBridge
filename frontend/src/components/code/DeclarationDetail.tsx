import React from 'react';
import { coderepo } from '../../../wailsjs/go/models';
import { CodeDeclaration } from '../../../wailsjs/go/main/App';
import { useI18n } from '../../i18n/LanguageContext';
import { SectionLabel } from '../ui/form';
import { location, Muted, QueryState, SnapshotNotice, Warning } from './parts';
import { useCodeQuery } from './useCodeQuery';

interface Props {
  selectionId: number;
  generation: number;
  selected: coderepo.Declaration;
  onSelect: (declaration: coderepo.Declaration) => void;
  onRepositoryChanged: () => void;
}

const identity = (d: coderepo.Declaration) => `${d.path}:${d.line}:${d.column}:${d.kind}:${d.name}:${d.version}`;

/** Source with its line numbers, which stay out of a text selection. */
const SourceView: React.FC<{ source: string; firstLine: number }> = ({ source, firstLine }) => {
  const text = source.replace(/\n$/, '');
  const numbers = text.split('\n').map((_, i) => firstLine + i);
  return (
    <div className="flex max-h-80 overflow-auto bg-bg border border-border-subtle text-[11px] font-mono leading-relaxed">
      <pre aria-hidden className="sticky left-0 self-start shrink-0 px-2 py-3 text-right text-fg-subtle bg-bg select-none">
        {numbers.join('\n')}
      </pre>
      <pre className="p-3 text-fg select-text">{text}</pre>
    </div>
  );
};

export const DeclarationDetail: React.FC<Props> = ({ selectionId, generation, selected, onSelect, onRepositoryChanged }) => {
  const { t } = useI18n();
  const c = t.code;
  const query = useCodeQuery(`${generation}:${identity(selected)}`, () => CodeDeclaration(selectionId, selected), onRepositoryChanged);
  const detail = query.data;

  /** A related declaration, opened by its identity and never by its name. */
  const link = (d: coderepo.Declaration) => (
    <button onClick={() => onSelect(d)} className="text-left text-accent hover:underline cursor-pointer break-all">
      {d.name} <span className="text-[10px] text-fg-subtle">{location(d)}</span>
    </button>
  );

  const section = (
    title: string,
    rows: coderepo.Use[],
    confirmed: boolean,
    row: (use: coderepo.Use) => React.ReactNode,
    empty?: React.ReactNode,
  ) => (
    <div className={`space-y-1 border-l-2 pl-3 ${confirmed ? 'border-accent' : 'border-dashed border-warn'}`}>
      <SectionLabel>
        {title} ({rows.length})
      </SectionLabel>
      {confirmed ? (
        <div className="text-[10px] font-mono text-accent">{c.confirmed}</div>
      ) : (
        rows.length > 0 && <Muted>{c.unprovenHint}</Muted>
      )}
      {rows.length === 0 && (empty || <Muted>{detail?.incomplete ? c.noneIncomplete : c.none}</Muted>)}
      <ul className="space-y-0.5 text-xs font-mono">
        {rows.map((use, i) => (
          <li key={i} className="flex flex-wrap items-baseline gap-x-2">
            {row(use)}
          </li>
        ))}
      </ul>
    </div>
  );

  const site = (use: coderepo.Use) => <span className="text-[10px] text-fg-muted break-all select-text">{location(use)}</span>;
  const occurrence = (use: coderepo.Use) => (
    <>
      <span className="text-fg break-all">{use.name}</span>
      <span className="text-[10px] text-fg-subtle">{use.kind}</span>
      {site(use)}
    </>
  );
  const caller = (use: coderepo.Use) => (
    <>
      {use.from ? link(use.from) : <span className="text-fg-muted">{c.outside}</span>}
      {site(use)}
    </>
  );

  return (
    <div className="space-y-4">
      <div>
        <h3 className="text-sm font-mono font-black text-fg break-all">{selected.name}</h3>
        <div className="text-[11px] font-mono text-fg-muted break-all select-text">
          {selected.kind} · {selected.language} · {location(selected)}
        </div>
      </div>
      <QueryState query={query} />
      {detail && (
        <>
          <SnapshotNotice state={detail} />
          {detail.source ? (
            <SourceView source={detail.source} firstLine={Math.min(selected.startLine || selected.line, selected.line)} />
          ) : (
            <Warning>{c.noSource}</Warning>
          )}
          {detail.sourceTruncated && <Muted>{c.sourceTruncated}</Muted>}
          {detail.truncated && <Warning>{c.truncated}</Warning>}

          {section(c.references, detail.references, true, occurrence)}
          {section(c.unprovenReferences, detail.unprovenReferences, false, occurrence)}
          {section(c.callers, detail.callers, true, caller)}
          {section(c.unprovenCallers, detail.unprovenCallers, false, caller)}
          {section(c.calls, detail.calls, true, (use) => (
            <>
              {use.target ? link(use.target) : <span className="text-fg">{use.name}</span>}
              {site(use)}
            </>
          ))}
          {section(c.unresolvedCalls, detail.unresolvedCalls, false, occurrence)}
          {section(
            c.impact,
            detail.impact,
            true,
            (use) => (
              <>
                <span className="text-[10px] text-fg-subtle">{c.depth(use.depth || 0)}</span>
                {caller(use)}
              </>
            ),
            <Warning>{c.impactEmpty}</Warning>,
          )}
          <Muted>{c.impactHint}</Muted>
        </>
      )}
    </div>
  );
};
