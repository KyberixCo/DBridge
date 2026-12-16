import React, { useCallback, useEffect, useState } from 'react';
import { memory } from '../../wailsjs/go/models';
import {
  MemoryListProjects,
  MemorySelectProjectFolder,
  MemoryOpenProject,
  MemoryForgetProject,
  MemoryStats,
} from '../../wailsjs/go/main/App';
import { useI18n } from '../i18n/LanguageContext';
import { ProjectList } from './memory/ProjectList';
import { ObservationsView } from './memory/ObservationsView';
import { SessionsView } from './memory/SessionsView';
import { RelationsView } from './memory/RelationsView';
import { InlineError, SubTab, errorMessage } from './memory/ui';

type View = 'observations' | 'sessions' | 'relations';

export const MemoryTab: React.FC = () => {
  const { t } = useI18n();
  const [projects, setProjects] = useState<memory.ProjectInfo[]>([]);
  const [selectedRoot, setSelectedRoot] = useState('');
  const [stats, setStats] = useState<memory.Stats | null>(null);
  const [view, setView] = useState<View>('observations');
  const [error, setError] = useState('');

  const loadProjects = useCallback(async () => {
    try {
      setProjects((await MemoryListProjects()) || []);
    } catch (e) {
      setError(errorMessage(e));
    }
  }, []);

  const loadStats = useCallback(async () => {
    if (!selectedRoot) {
      setStats(null);
      return;
    }
    try {
      setStats(await MemoryStats(selectedRoot));
      setError('');
    } catch (e) {
      setStats(null);
      setError(errorMessage(e));
    }
  }, [selectedRoot]);

  useEffect(() => {
    loadProjects();
  }, [loadProjects]);

  useEffect(() => {
    loadStats();
  }, [loadStats]);

  const handleAdd = async () => {
    try {
      const folder = await MemorySelectProjectFolder();
      if (!folder) return;
      const info = await MemoryOpenProject(folder);
      await loadProjects();
      setSelectedRoot(info.root);
      setError('');
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  const handleForget = async (root: string) => {
    try {
      await MemoryForgetProject(root);
      if (root === selectedRoot) setSelectedRoot('');
      await loadProjects();
    } catch (e) {
      setError(errorMessage(e));
    }
  };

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
    <div className="h-full flex flex-col">
      <div className="px-6 pt-5 pb-4 border-b border-[#2e2e2e]">
        <span className="eyebrow">{t.memory.subsystem}</span>
        <h2 className="text-xl font-black font-mono text-[#f2efe6] tracking-wide mt-1">{t.memory.title}</h2>
        <p className="text-xs text-[#a7a49c] font-mono mt-0.5">{t.memory.description}</p>
      </div>

      <div className="flex-1 flex min-h-0">
        <ProjectList
          projects={projects}
          selectedRoot={selectedRoot}
          onSelect={setSelectedRoot}
          onAdd={handleAdd}
          onForget={handleForget}
        />

        <div className="flex-1 flex flex-col min-w-0 min-h-0">
          {error && <div className="p-3"><InlineError message={error} /></div>}
          {!selectedRoot ? (
            <p className="p-6 text-xs font-mono text-[#a7a49c]">{t.memory.selectProject}</p>
          ) : (
            <>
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
              {view === 'observations' && <ObservationsView projectRoot={selectedRoot} onChanged={loadStats} />}
              {view === 'sessions' && <SessionsView projectRoot={selectedRoot} />}
              {view === 'relations' && <RelationsView projectRoot={selectedRoot} onChanged={loadStats} />}
            </>
          )}
        </div>
      </div>
    </div>
  );
};
