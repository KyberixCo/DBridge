import React, { useEffect, useState } from 'react';
import { memory } from '../../../wailsjs/go/models';
import { MemorySessions } from '../../../wailsjs/go/main/App';
import { BracketBadge } from '../atoms/BracketBadge';
import { useI18n } from '../../i18n/LanguageContext';
import { InlineError, errorMessage, formatDate } from './ui';

export const SessionsView: React.FC<{ projectRoot: string }> = ({ projectRoot }) => {
  const { t } = useI18n();
  const [items, setItems] = useState<memory.Session[]>([]);
  const [error, setError] = useState('');

  useEffect(() => {
    MemorySessions(projectRoot, 100)
      .then((r) => {
        setItems(r || []);
        setError('');
      })
      .catch((e) => setError(errorMessage(e)));
  }, [projectRoot]);

  return (
    <div className="flex-1 overflow-y-auto">
      {error && <div className="p-3"><InlineError message={error} /></div>}
      <table className="w-full text-xs font-mono">
        <thead className="sticky top-0 bg-bg text-[10px] text-fg-muted uppercase tracking-wider">
          <tr className="border-b border-border">
            <th className="text-left px-3 py-2">{t.memory.colSessionId}</th>
            <th className="text-left px-3 py-2">{t.memory.colStarted}</th>
            <th className="text-left px-3 py-2">{t.memory.colEnded}</th>
            <th className="text-left px-3 py-2">{t.memory.colObs}</th>
            <th className="text-left px-3 py-2">{t.memory.colSummary}</th>
          </tr>
        </thead>
        <tbody>
          {items.map((s) => (
            <tr key={s.id} className="border-b border-border-subtle align-top">
              <td className="px-3 py-2 text-fg break-all">{s.id}</td>
              <td className="px-3 py-2 text-fg-muted whitespace-nowrap">{formatDate(s.startedAt)}</td>
              <td className="px-3 py-2 text-fg-muted whitespace-nowrap">
                {s.endedAt ? formatDate(s.endedAt) : <BracketBadge label={t.memory.open} variant="mint" />}
              </td>
              <td className="px-3 py-2 text-fg-muted">{s.observations}</td>
              <td className="px-3 py-2 text-fg-muted whitespace-pre-wrap">{s.summary || '—'}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {items.length === 0 && !error && <p className="p-4 text-xs font-mono text-fg-muted">{t.memory.sessionsEmpty}</p>}
    </div>
  );
};
