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
        <thead className="sticky top-0 bg-[#050505] text-[10px] text-[#a7a49c] uppercase tracking-wider">
          <tr className="border-b border-[#2e2e2e]">
            <th className="text-left px-3 py-2">{t.memory.colSessionId}</th>
            <th className="text-left px-3 py-2">{t.memory.colStarted}</th>
            <th className="text-left px-3 py-2">{t.memory.colEnded}</th>
            <th className="text-left px-3 py-2">{t.memory.colObs}</th>
            <th className="text-left px-3 py-2">{t.memory.colSummary}</th>
          </tr>
        </thead>
        <tbody>
          {items.map((s) => (
            <tr key={s.id} className="border-b border-[#1e1e1e] align-top">
              <td className="px-3 py-2 text-[#f2efe6] break-all">{s.id}</td>
              <td className="px-3 py-2 text-[#a7a49c] whitespace-nowrap">{formatDate(s.startedAt)}</td>
              <td className="px-3 py-2 text-[#a7a49c] whitespace-nowrap">
                {s.endedAt ? formatDate(s.endedAt) : <BracketBadge label={t.memory.open} variant="mint" />}
              </td>
              <td className="px-3 py-2 text-[#a7a49c]">{s.observations}</td>
              <td className="px-3 py-2 text-[#a7a49c] whitespace-pre-wrap">{s.summary || '—'}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {items.length === 0 && !error && <p className="p-4 text-xs font-mono text-[#a7a49c]">{t.memory.sessionsEmpty}</p>}
    </div>
  );
};
