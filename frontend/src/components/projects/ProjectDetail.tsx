import React, { useEffect, useMemo, useState } from 'react';
import { Plus } from '../../icons';
import { hardening, models } from '../../../wailsjs/go/models';
import { HardeningDeleteWorkspace } from '../../../wailsjs/go/main/App';
import { Tabs } from '../ui/Tabs';
import { Button } from '../ui/Button';
import { StatusPill } from '../ui/StatusPill';
import { InlineError } from '../ui/form';
import { useConfirm } from '../ui/ConfirmDialog';
import { errorMessage } from '../memory/ui';
import { ObservationsView } from '../memory/ObservationsView';
import { projectApi } from '../memory/api';
import { RulesSection } from '../hardening/RulesSection';
import { useI18n } from '../../i18n/LanguageContext';
import { ProjectOverviewTab } from './ProjectOverviewTab';
import { ProjectResourcesTab } from './ProjectResourcesTab';
import { ProjectAgentTab } from './ProjectAgentTab';

type Tab = 'overview' | 'resources' | 'memory' | 'rules' | 'agent';

interface Props {
  project: hardening.Workspace;
  projects: hardening.Workspace[];
  connections: models.ConnectionProfile[];
  sshProfiles: models.SSHProfile[];
  activeConnection: models.ConnectionProfile | null;
  securityPolicy: models.SecurityPolicy | null;
  isCurrent: boolean;
  onUseContext: () => void;
  onChanged: () => Promise<void> | void;
  onDeleted: () => void;
}

export const ProjectDetail: React.FC<Props> = ({
  project,
  projects,
  connections,
  sshProfiles,
  activeConnection,
  securityPolicy,
  isCurrent,
  onUseContext,
  onChanged,
  onDeleted,
}) => {
  const { t } = useI18n();
  const c = t.shell.ctx.projects;
  const { confirm, dialog } = useConfirm();
  const [tab, setTab] = useState<Tab>('overview');
  const [error, setError] = useState('');
  const memApi = useMemo(() => projectApi(project.id), [project.id]);

  useEffect(() => {
    setTab('overview');
    setError('');
  }, [project.id]);

  const remove = async () => {
    const ok = await confirm({
      title: c.delete,
      message: `${c.deleteConfirm}\n\n${project.name}`,
      confirmLabel: c.delete,
      tone: 'danger',
    });
    if (!ok) return;
    try {
      await HardeningDeleteWorkspace(project.id);
      onDeleted();
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-start justify-between gap-x-4 gap-y-3">
        <div className="min-w-0 flex-1 basis-[14rem]">
          <div className="flex items-center gap-2">
            <h3 className="text-base font-black font-mono text-fg truncate">{project.name}</h3>
            {isCurrent && <StatusPill tone="ok">{c.currentContext}</StatusPill>}
          </div>
          {project.description && <p className="text-xs font-mono text-fg-subtle mt-0.5">{project.description}</p>}
        </div>
        {!isCurrent && (
          <Button variant="primary" onClick={onUseContext}>{c.useContext}</Button>
        )}
      </div>

      <Tabs
        value={tab}
        onChange={setTab}
        items={[
          { id: 'overview', label: c.tabOverview },
          { id: 'resources', label: c.tabResources },
          { id: 'memory', label: c.tabMemory },
          { id: 'rules', label: c.tabRules },
          { id: 'agent', label: c.tabAgent },
        ]}
      />
      <InlineError message={error} />

      {tab === 'overview' && (
        <ProjectOverviewTab
          project={project}
          connections={connections}
          sshProfiles={sshProfiles}
          activeConnection={activeConnection}
          securityPolicy={securityPolicy}
          onChanged={onChanged}
          onDelete={remove}
        />
      )}
      {tab === 'resources' && (
        <ProjectResourcesTab project={project} connections={connections} sshProfiles={sshProfiles} onChanged={onChanged} />
      )}
      {tab === 'memory' && (
        <div className="space-y-2">
          <p className="text-[11px] font-mono text-fg-subtle">{c.memoryHint}</p>
          <div className="h-[34rem] flex border border-border-subtle">
            <ObservationsView api={memApi} onChanged={() => {}} />
          </div>
        </div>
      )}
      {tab === 'rules' && (
        <div className="space-y-2">
          <p className="text-[11px] font-mono text-fg-subtle">{c.rulesHint}</p>
          <RulesSection workspaces={projects} reloadKey={0} fixedWorkspaceId={project.id} />
        </div>
      )}
      {tab === 'agent' && <ProjectAgentTab project={project} />}
      {dialog}
    </div>
  );
};
