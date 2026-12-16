import React, { useCallback, useEffect, useRef, useState } from 'react';
import { Search, Plus, Pin } from 'lucide-react';
import { memory } from '../../../wailsjs/go/models';
import { MemoryApi, MemoryRow } from './api';
import { BracketBadge } from '../atoms/BracketBadge';
import { TacticalButton } from '../atoms/TacticalButton';
import { useI18n } from '../../i18n/LanguageContext';
import { InlineError, errorMessage, formatDate, inputClass } from './ui';
import { MEMORY_TYPES, ObservationForm } from './ObservationForm';
import { ObservationDetail } from './ObservationDetail';

interface Props {
  api: MemoryApi;
  /** Hide the "new" button (read-only aggregate views). */
  canCreate?: boolean;
  onChanged: () => void;
}

export const ObservationsView: React.FC<Props> = ({ api, canCreate = true, onChanged }) => {
  const { t } = useI18n();
  const [query, setQuery] = useState('');
  const [type, setType] = useState('');
  const [scope, setScope] = useState('');
  const [includeDeleted, setIncludeDeleted] = useState(false);
  const [items, setItems] = useState<MemoryRow[]>([]);
  const [error, setError] = useState('');
  const [selected, setSelected] = useState<{ id: number; layer: string } | null>(null);
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<{ row: memory.Observation; api: MemoryApi; layer: string } | null>(null);
  const [refreshKey, setRefreshKey] = useState(0);

  const generation = useRef(0);
  const load = useCallback(async () => {
    const request = ++generation.current;
    try {
      const res = await api.list(
        memory.ListInput.createFrom({ query: query.trim(), type, scope, includeDeleted, limit: 200, offset: 0 })
      );
      if (request !== generation.current) return;
      setItems(res || []);
      setError('');
    } catch (err) {
      if (request !== generation.current) return;
      setError(errorMessage(err));
      setItems([]);
    }
  }, [api.key, query, type, scope, includeDeleted]);

  useEffect(() => {
    const h = setTimeout(load, 200);
    return () => {
      clearTimeout(h);
      generation.current++;
    };
  }, [load]);

  useEffect(() => {
    setSelected(null);
  }, [api.key]);

  const layerLabel = (l?: string) =>
    l === 'global' ? t.shell.ctx.memory.layerGlobal : l === 'project' ? t.shell.ctx.memory.layerProject : t.shell.ctx.memory.layerRepo;

  const changed = () => {
    setRefreshKey((k) => k + 1);
    load();
    onChanged();
  };

  return (
    <div className="flex-1 flex min-h-0">
      <div className="flex-1 flex flex-col min-w-0 min-h-0">
        <div className="p-3 border-b border-[#2e2e2e] flex flex-wrap items-center gap-2">
          <div className="relative flex-1 min-w-[12rem]">
            <Search className="w-3.5 h-3.5 absolute left-2.5 top-1/2 -translate-y-1/2 text-[#a7a49c]" />
            <input
              className={`${inputClass} pl-8`}
              placeholder={t.memory.searchPlaceholder}
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </div>
          <select className={`${inputClass} !w-auto`} value={type} onChange={(e) => setType(e.target.value)}>
            <option value="">{t.memory.allTypes}</option>
            {[...MEMORY_TYPES, 'session_summary'].map((x) => (
              <option key={x} value={x}>{x}</option>
            ))}
          </select>
          {api.showScope && (
            <select className={`${inputClass} !w-auto`} value={scope} onChange={(e) => setScope(e.target.value)}>
              <option value="">{t.memory.allScopes}</option>
              <option value="project">{t.memory.scopeProject}</option>
              <option value="personal">{t.memory.scopePersonal}</option>
            </select>
          )}
          <label className="flex items-center gap-1.5 text-[11px] font-mono text-[#a7a49c] cursor-pointer">
            <input type="checkbox" checked={includeDeleted} onChange={(e) => setIncludeDeleted(e.target.checked)} />
            {t.memory.includeDeleted}
          </label>
          {canCreate && (
            <TacticalButton
              size="sm"
              icon={<Plus className="w-3.5 h-3.5" />}
              onClick={() => {
                setEditing(null);
                setFormOpen(true);
              }}
            >
              {t.memory.newMemory}
            </TacticalButton>
          )}
        </div>
        {error && <div className="p-3"><InlineError message={error} /></div>}
        <div className="flex-1 overflow-y-auto">
          <table className="w-full text-xs font-mono">
            <thead className="sticky top-0 bg-[#050505] text-[10px] text-[#a7a49c] uppercase tracking-wider">
              <tr className="border-b border-[#2e2e2e]">
                {api.inherited && <th className="text-left px-3 py-2">{t.shell.ctx.memory.layerBadge}</th>}
                <th className="text-left px-3 py-2">{t.memory.colType}</th>
                <th className="text-left px-3 py-2">{t.memory.colTitle}</th>
                <th className="text-left px-3 py-2">{t.memory.colTopicKey}</th>
                <th className="text-left px-3 py-2">{t.memory.colRevisions}</th>
                <th className="text-left px-3 py-2">{t.memory.colUpdated}</th>
              </tr>
            </thead>
            <tbody>
              {items.map((o) => (
                <tr
                  key={`${o.layer || ''}:${o.id}`}
                  onClick={api.inherited ? undefined : () => setSelected({ id: o.id, layer: o.layer || 'repo' })}
                  className={`border-b border-[#1e1e1e] ${api.inherited ? '' : 'cursor-pointer'} hover:bg-[#141414] ${
                    selected?.id === o.id && selected.layer === (o.layer || 'repo') ? 'bg-[#141414]' : ''
                  } ${o.deletedAt ? 'opacity-50' : api.inherited && o.layer !== 'repo' ? 'opacity-60' : ''}`}
                >
                  {api.inherited && (
                    <td className="px-3 py-2">
                      <BracketBadge label={layerLabel(o.layer).toUpperCase()} variant={o.layer === 'global' ? 'purple' : o.layer === 'project' ? 'amber' : 'acid'} />
                    </td>
                  )}
                  <td className="px-3 py-2"><BracketBadge label={o.type} variant="cyan" /></td>
                  <td className="px-3 py-2 text-[#f2efe6]">
                    {api.inherited ? (
                      <details>
                        <summary className="cursor-pointer">{o.title}</summary>
                        <div className="mt-2 max-w-xl whitespace-pre-wrap break-words select-text">{o.content}</div>
                      </details>
                    ) : (
                      <span className="inline-flex items-center gap-1.5">
                        {o.pinned && <Pin className="w-3 h-3 text-[#d9ff3f]" />}
                        {o.title}
                        {o.deletedAt && <BracketBadge label={t.memory.deleted} variant="danger" />}
                      </span>
                    )}
                  </td>
                  <td className="px-3 py-2 text-[#a7a49c]">{o.topicKey || '—'}</td>
                  <td className="px-3 py-2 text-[#a7a49c]">{o.revisionCount}</td>
                  <td className="px-3 py-2 text-[#a7a49c] whitespace-nowrap">{formatDate(o.updatedAt)}</td>
                </tr>
              ))}
            </tbody>
          </table>
          {items.length === 0 && !error && (
            <p className="p-4 text-xs font-mono text-[#a7a49c]">{t.memory.noObservations}</p>
          )}
        </div>
      </div>

      {!api.inherited && selected !== null && (
        <ObservationDetail
          key={JSON.stringify([api.key, selected.id])}
          api={api}
          id={selected.id}
          refreshKey={refreshKey}
          onClose={() => setSelected(null)}
          onEdit={(o) => {
            setEditing({ row: o, api, layer: selected.layer });
            setFormOpen(true);
          }}
          onChanged={changed}
        />
      )}

      {!api.inherited && formOpen && (
        <ObservationForm
          api={editing?.api ?? api}
          editing={editing?.row ?? null}
          onClose={() => setFormOpen(false)}
          onSaved={(o) => {
            changed();
            if (editing) setSelected({ id: o.id, layer: editing.layer });
          }}
        />
      )}
    </div>
  );
};
