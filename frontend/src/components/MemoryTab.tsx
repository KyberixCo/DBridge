import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { hardening, memory } from '../../wailsjs/go/models';
import { MemoryProposals } from '../../wailsjs/go/main/App';
import { useI18n } from '../i18n/LanguageContext';
import { PageHeader } from './ui/PageHeader';
import { Tabs } from './ui/Tabs';
import { ObservationsView } from './memory/ObservationsView';
import { RepositoriesBrowser } from './memory/RepositoriesBrowser';
import { ProposalsView } from './memory/ProposalsView';
import { ProjectMemoryView } from './memory/ProjectMemoryView';
import { globalApi } from './memory/api';

type GlobalTab = 'global' | 'proposals' | 'repos';

interface Props {
  /** Selected context: null = Global. */
  project: hardening.Workspace | null;
  projects: hardening.Workspace[];
  /** Bumped by the shell when memory-related data may have changed. */
  active: boolean;
}

export const MemoryTab: React.FC<Props> = ({ project, projects, active }) => {
  const { t } = useI18n();
  const [tab, setTab] = useState<GlobalTab>('global');
  const [proposals, setProposals] = useState<memory.Observation[]>([]);
  const [loadError, setLoadError] = useState('');
  const [revision, setRevision] = useState(0);
  const loadProposals = useCallback(() => setRevision((v) => v + 1), []);
  const api = useMemo(() => globalApi(), []);

  useEffect(() => {
    if (!active || project) return;
    let current = true;
    MemoryProposals().then((rows) => {
      if (!current) return;
      setProposals(rows || []);
      setLoadError('');
    }).catch((err) => {
      if (!current) return;
      setProposals([]);
      setLoadError(String(err));
    });
    return () => { current = false; };
  }, [active, project, tab, revision]);

  return (
    <div className="h-full flex flex-col">
      <PageHeader
        title={t.memory.title}
        description={project ? t.shell.ctx.memory.projectLayerOf(project.name) : t.shell.ctx.memory.globalHint}
      />
      {project ? (
        <div className="flex-1 flex flex-col min-h-0 border-t border-border-subtle">
          <ProjectMemoryView key={project.id} project={project} />
        </div>
      ) : (
        <>
          <div className="px-8">
            <Tabs
              value={tab}
              onChange={setTab}
              items={[
                { id: 'global', label: t.shell.ctx.memory.tabGlobal },
                { id: 'proposals', label: t.shell.ctx.memory.tabProposals(proposals.length) },
                { id: 'repos', label: t.shell.ctx.memory.tabRepos },
              ]}
            />
          </div>
          <div className="flex-1 flex flex-col min-h-0">
            {tab === 'global' && <ObservationsView api={api} onChanged={loadProposals} />}
            {tab === 'proposals' && <ProposalsView items={proposals} loadError={loadError} onChanged={loadProposals} />}
            {tab === 'repos' && <RepositoriesBrowser projectRoots={projects.flatMap((p) => p.roots || [])} />}
          </div>
        </>
      )}
    </div>
  );
};
