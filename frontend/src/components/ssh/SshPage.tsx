import React, { useEffect, useState } from 'react';
import { Server, Plus } from 'lucide-react';
import { hardening, models } from '../../../wailsjs/go/models';
import { PageHeader } from '../ui/PageHeader';
import { Button } from '../ui/Button';
import { EmptyState } from '../ui/EmptyState';
import { useI18n } from '../../i18n/LanguageContext';
import { SshDetail } from './SshDetail';
import { SshWizard } from './SshWizard';
import { VisibilityChip } from '../projects/VisibilityChip';
import { isSshVisible, projectsLinking } from '../projects/visibility';

interface Props {
  profiles: models.SSHProfile[];
  auditLogs: models.AuditLogEntry[];
  onSave: (profile: models.SSHProfile) => Promise<models.SSHProfile | void>;
  onDelete: (id: string) => Promise<void>;
  onChanged: () => Promise<void>;
  onOpenActivity: () => void;
  projects: hardening.Workspace[];
  contextProject: hardening.Workspace | null;
  onSetGlobal: (id: string, value: boolean) => Promise<void>;
  onOpenProject: (id: string) => void;
}

export const SshPage: React.FC<Props> = ({ profiles, auditLogs, onSave, onDelete, onChanged, onOpenActivity, projects, contextProject, onSetGlobal, onOpenProject }) => {
  const { t } = useI18n();
  const [selectedId, setSelectedId] = useState('');
  const [wizardOpen, setWizardOpen] = useState(false);
  const [autoTestId, setAutoTestId] = useState('');

  useEffect(() => {
    if (profiles.length === 0) {
      if (selectedId) setSelectedId('');
    } else if (!profiles.some((p) => p.id === selectedId)) {
      setSelectedId(profiles[0].id);
    }
  }, [profiles, selectedId]);

  const selected = profiles.find((p) => p.id === selectedId);
  const exposed = profiles.filter((p) => p.mcpEnabled).length;

  const newButton = (
    <Button variant="primary" icon={<Plus className="w-3.5 h-3.5" />} onClick={() => setWizardOpen(true)}>
      {t.ssh.newBtn}
    </Button>
  );

  return (
    <div className="h-full flex flex-col overflow-hidden">
      <PageHeader
        title={t.ssh.title}
        description={`${t.ssh.description}${profiles.length > 0 ? ` ${t.shell.ssh.exposedCount(exposed, profiles.length)}` : ''}`}
        actions={profiles.length > 0 ? newButton : undefined}
      />

      {profiles.length === 0 ? (
        <div className="flex-1 flex items-center justify-center">
          <EmptyState icon={<Server className="w-10 h-10" />} title={t.ssh.emptyTitle} description={t.ssh.emptyDesc} action={newButton} />
        </div>
      ) : (
        <div className="flex-1 flex min-h-0 border-t border-[#1f1f1f]">
          <div className="w-64 shrink-0 border-r border-[#1f1f1f] overflow-y-auto py-2">
            {profiles.map((p) => (
              <button
                key={p.id}
                onClick={() => setSelectedId(p.id)}
                className={`w-full text-left px-4 py-2.5 border-l-2 cursor-pointer transition-colors ${
                  p.id === selectedId ? 'border-[#d9ff3f] bg-[#111]' : 'border-transparent hover:bg-[#0d0d0d]'
                }`}
              >
                <div className="flex items-center gap-2">
                  <span
                    className={`w-1.5 h-1.5 rounded-full shrink-0 ${p.mcpEnabled ? 'bg-[#d9ff3f]' : 'bg-[#2e2e2e]'}`}
                    title={p.mcpEnabled ? t.shell.ssh.exposeToAgent : undefined}
                  />
                  <span className="text-xs font-mono font-bold text-[#f2efe6] truncate">{p.name}</span>
                </div>
                <div className="text-[10px] font-mono text-[#706e68] truncate pl-3.5 mt-0.5">
                  {p.username}@{p.host}
                </div>
                <div className="pl-3.5 mt-0.5">
                  <VisibilityChip
                    global={!!p.global}
                    linkedCount={projectsLinking(projects, 'ssh', p.id).length}
                    contextProject={contextProject}
                    visibleHere={isSshVisible(p, contextProject)}
                  />
                </div>
              </button>
            ))}
          </div>
          <div className="flex-1 overflow-y-auto p-8">
            {selected && (
              <SshDetail
                key={selected.id}
                profile={selected}
                auditLogs={auditLogs}
                autoTest={autoTestId === selected.id}
                onSave={onSave}
                onDelete={onDelete}
                onChanged={onChanged}
                onOpenActivity={onOpenActivity}
                linkedProjects={projectsLinking(projects, 'ssh', selected.id)}
                onSetGlobal={onSetGlobal}
                onOpenProject={onOpenProject}
              />
            )}
          </div>
        </div>
      )}

      {wizardOpen && (
        <SshWizard
          onClose={() => setWizardOpen(false)}
          onSave={onSave}
          onCreated={(p) => {
            setSelectedId(p.id);
            setAutoTestId(p.id);
          }}
        />
      )}
    </div>
  );
};
