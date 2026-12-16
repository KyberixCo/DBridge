import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { memory } from '../../../wailsjs/go/models';
import { MemoryStats } from '../../../wailsjs/go/main/App';
import { useI18n } from '../../i18n/LanguageContext';
import { ObservationsView } from './ObservationsView';
import { SessionsView } from './SessionsView';
import { RelationsView } from './RelationsView';
import { InlineError, SubTab, errorMessage } from './ui';
import { repoApi } from './api';

type View = 'observations' | 'sessions' | 'relations';

interface Props {
  root: string;
  /** The repo belongs to a project, so entries can be promoted to it. */
  inProject: boolean;
}

/** Repo-layer memory: stats, observations, sessions and relations of one repository. */
export const RepoMemoryPane: React.FC<Props> = ({ root, inProject }) => {
  const { t } = useI18n();
  const [stats, setStats] = useState<memory.Stats | null>(null);
  const [view, setView] = useState<View>('observations');
  const [error, setError] = useState('');
  const api = useMemo(() => repoApi(root, inProject), [root, inProject]);

  const loadStats = useCallback(async () => {
    try {
      setStats(await MemoryStats(root));
      setError('');
    } catch (e) {
      setStats(null);
      setError(errorMessage(e));
    }
  }, [root]);

  useEffect(() => {
    loadStats();
  }, [loadStats]);

  const statItems = stats
    ? [
        [t.memory.statObservations, stats.observations],
        [t.memory.statDeleted, stats.deleted],
        [t.memory.statSessions, stats.sessions],
        [t.memory.statOpenSessions, stats.openSessions],
        [t.memory.statPending, stats.pendingRelations],
        [t.memory.statPrompts, stats.prompts],
      ]
    : [];

  return (
    <div className="flex-1 flex flex-col min-w-0 min-h-0">
      {error && <div className="p-3"><InlineError message={error} /></div>}
      <div className="grid grid-cols-3 lg:grid-cols-6 gap-px bg-[#2e2e2e] border-b border-[#2e2e2e]">
        {statItems.map(([label, value]) => (
          <div key={label as string} className="bg-[#0c0c0c] px-3 py-2">
            <div className="text-[9px] font-mono font-black text-[#a7a49c] tracking-wider">{label}</div>
            <div className="text-lg font-mono font-black text-[#d9ff3f]">{value}</div>
          </div>
        ))}
      </div>
      <div className="px-3 py-2 border-b border-[#2e2e2e] flex gap-2">
        <SubTab active={view === 'observations'} onClick={() => setView('observations')}>{t.memory.viewObservations}</SubTab>
        <SubTab active={view === 'sessions'} onClick={() => setView('sessions')}>{t.memory.viewSessions}</SubTab>
        <SubTab active={view === 'relations'} onClick={() => setView('relations')}>{t.memory.viewRelations}</SubTab>
      </div>
      {view === 'observations' && <ObservationsView api={api} onChanged={loadStats} />}
      {view === 'sessions' && <SessionsView projectRoot={root} />}
      {view === 'relations' && <RelationsView projectRoot={root} onChanged={loadStats} />}
    </div>
  );
};
