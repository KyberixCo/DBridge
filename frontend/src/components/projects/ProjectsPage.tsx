import React, { useEffect, useState } from 'react';
import { FolderGit2, Plus } from 'lucide-react';
import { hardening, models } from '../../../wailsjs/go/models';
import { PageHeader } from '../ui/PageHeader';
import { Button } from '../ui/Button';
import { EmptyState } from '../ui/EmptyState';
import { useI18n } from '../../i18n/LanguageContext';
import { ProjectDetail } from './ProjectDetail';
import { ProjectWizard } from './ProjectWizard';

interface Props {
  projects: hardening.Workspace[];
  connections: models.ConnectionProfile[];
  sshProfiles: models.SSHProfile[];
  activeConnection: models.ConnectionProfile | null;
  securityPolicy: models.SecurityPolicy | null;
  /** Selected context: '' = Global, else a project id. */
  contextId: string;
  /** Project id requested from elsewhere (resource visibility links); '' when none. */
  focusId: string;
  wizardOpen: boolean;
  onOpenWizard: () => void;
  onCloseWizard: () => void;
  onUseContext: (id: string) => void;
  onChanged: () => Promise<void> | void;
}

export const ProjectsPage: React.FC<Props> = ({
  projects,
  connections,
  sshProfiles,
  activeConnection,
  securityPolicy,
  contextId,
  focusId,
  wizardOpen,
  onOpenWizard,
  onCloseWizard,
  onUseContext,
  onChanged,
}) => {
  const { t } = useI18n();
  const c = t.shell.ctx.projects;
  const [selectedId, setSelectedId] = useState('');

  useEffect(() => {
    if (focusId && projects.some((p) => p.id === focusId)) setSelectedId(focusId);
  }, [focusId, projects]);

  useEffect(() => {
    if (projects.length === 0) {
      if (selectedId) setSelectedId('');
    } else if (!projects.some((p) => p.id === selectedId)) {
      setSelectedId(projects.find((p) => p.id === contextId)?.id || projects[0].id);
    }
  }, [projects, selectedId, contextId]);

  const selected = projects.find((p) => p.id === selectedId);

  const newButton = (
    <Button variant="primary" icon={<Plus className="w-3.5 h-3.5" />} onClick={onOpenWizard}>
      {c.newBtn}
    </Button>
  );

  return (
    <div className="h-full flex flex-col overflow-hidden">
      <PageHeader title={c.title} description={c.description} actions={projects.length > 0 ? newButton : undefined} />

      {projects.length === 0 ? (
        <div className="flex-1 flex items-center justify-center border-t border-border-subtle">
          <EmptyState icon={<FolderGit2 className="w-10 h-10" />} title={c.emptyTitle} description={c.emptyDesc} action={newButton} />
        </div>
      ) : (
        <div className="flex-1 flex min-h-0 border-t border-border-subtle">
          <div className="w-64 shrink-0 border-r border-border-subtle overflow-y-auto py-2">
            {projects.map((p) => (
              <button
                key={p.id}
                onClick={() => setSelectedId(p.id)}
                className={`w-full text-left px-4 py-2.5 border-l-2 cursor-pointer transition-colors ${
                  p.id === selectedId ? 'border-accent bg-surface-2' : 'border-transparent hover:bg-surface-1'
                }`}
              >
                <div className="flex items-center gap-2">
                  <span className={`w-1.5 h-1.5 rounded-full shrink-0 ${p.id === contextId ? 'bg-accent' : 'bg-fg-disabled'}`} title={p.id === contextId ? c.currentContext : undefined} />
                  <span className="text-xs font-mono font-bold text-fg truncate">{p.name}</span>
                </div>
                <div className="text-[10px] font-mono text-fg-subtle truncate pl-3.5 mt-0.5">
                  {(p.roots || []).length} {c.repos.toLowerCase()}
                </div>
              </button>
            ))}
          </div>
          <div className="flex-1 overflow-y-auto p-8">
            {selected && (
              <ProjectDetail
                project={selected}
                projects={projects}
                connections={connections}
                sshProfiles={sshProfiles}
                activeConnection={activeConnection}
                securityPolicy={securityPolicy}
                isCurrent={selected.id === contextId}
                onUseContext={() => onUseContext(selected.id)}
                onChanged={onChanged}
                onDeleted={async () => {
                  if (selected.id === contextId) onUseContext('');
                  await onChanged();
                }}
              />
            )}
          </div>
        </div>
      )}

      {wizardOpen && (
        <ProjectWizard
          connections={connections}
          sshProfiles={sshProfiles}
          onClose={onCloseWizard}
          onCreated={async (ws) => {
            await onChanged();
            setSelectedId(ws.id);
            onUseContext(ws.id);
          }}
        />
      )}
    </div>
  );
};
