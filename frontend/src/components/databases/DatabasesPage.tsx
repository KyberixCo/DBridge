import React, { useEffect, useState } from 'react';
import { Database, Plus } from 'lucide-react';
import { hardening, models } from '../../../wailsjs/go/models';
import { PageHeader } from '../ui/PageHeader';
import { Button } from '../ui/Button';
import { EmptyState } from '../ui/EmptyState';
import { useI18n } from '../../i18n/LanguageContext';
import { DatabaseDetail } from './DatabaseDetail';
import { DatabaseWizard } from './DatabaseWizard';
import { VisibilityChip } from '../projects/VisibilityChip';
import { isConnectionVisible, projectsLinking } from '../projects/visibility';

interface Props {
  connections: models.ConnectionProfile[];
  activeConnectionId: string;
  onSetActive: (id: string) => Promise<void>;
  onSave: (profile: models.ConnectionProfile) => Promise<void>;
  onDelete: (id: string) => Promise<void>;
  onOpenInQuery: (id: string) => Promise<void>;
  projects: hardening.Workspace[];
  contextProject: hardening.Workspace | null;
  onSetGlobal: (id: string, value: boolean) => Promise<void>;
  onOpenProject: (id: string) => void;
}

export const DatabasesPage: React.FC<Props> = ({ connections, activeConnectionId, onSetActive, onSave, onDelete, onOpenInQuery, projects, contextProject, onSetGlobal, onOpenProject }) => {
  const { t } = useI18n();
  const [selectedId, setSelectedId] = useState('');
  const [wizardOpen, setWizardOpen] = useState(false);
  const [results, setResults] = useState<Record<string, models.ConnectionTestResult>>({});

  // Keep a valid selection: prefer the active connection, else the first one.
  useEffect(() => {
    if (connections.length === 0) {
      if (selectedId) setSelectedId('');
      return;
    }
    if (!connections.some((c) => c.id === selectedId)) {
      setSelectedId(connections.find((c) => c.id === activeConnectionId)?.id || connections[0].id);
    }
  }, [connections, activeConnectionId, selectedId]);

  const selected = connections.find((c) => c.id === selectedId);

  const newButton = (
    <Button variant="primary" icon={<Plus className="w-3.5 h-3.5" />} onClick={() => setWizardOpen(true)}>
      {t.connections.newConnectionBtn}
    </Button>
  );

  return (
    <div className="h-full flex flex-col overflow-hidden">
      <PageHeader title={t.connections.title} description={t.connections.description} actions={connections.length > 0 ? newButton : undefined} />

      {connections.length === 0 ? (
        <div className="flex-1 flex items-center justify-center">
          <EmptyState
            icon={<Database className="w-10 h-10" />}
            title={t.connections.noConnectionsTitle}
            description={t.connections.noConnectionsDesc}
            action={newButton}
          />
        </div>
      ) : (
        <div className="flex-1 flex min-h-0 border-t border-[#1f1f1f]">
          <div className="w-64 shrink-0 border-r border-[#1f1f1f] overflow-y-auto py-2">
            {connections.map((c) => {
              const active = c.id === activeConnectionId;
              return (
                <button
                  key={c.id}
                  onClick={() => setSelectedId(c.id)}
                  className={`w-full text-left px-4 py-2.5 border-l-2 cursor-pointer transition-colors ${
                    c.id === selectedId ? 'border-[#d9ff3f] bg-[#111]' : 'border-transparent hover:bg-[#0d0d0d]'
                  }`}
                >
                  <div className="flex items-center gap-2">
                    <span className={`w-1.5 h-1.5 rounded-full shrink-0 ${active ? 'bg-[#d9ff3f]' : 'bg-[#2e2e2e]'}`} title={active ? t.common.active : undefined} />
                    <span className="text-xs font-mono font-bold text-[#f2efe6] truncate">{c.name}</span>
                  </div>
                  <div className="text-[10px] font-mono text-[#706e68] truncate pl-3.5 mt-0.5">
                    {c.host}:{c.port} · {c.isSid ? c.sid : c.serviceName}
                  </div>
                  <div className="pl-3.5 mt-0.5">
                    <VisibilityChip
                      global={!!c.global}
                      linkedCount={projectsLinking(projects, 'db', c.id).length}
                      contextProject={contextProject}
                      visibleHere={isConnectionVisible(c, contextProject)}
                    />
                  </div>
                </button>
              );
            })}
          </div>
          <div className="flex-1 overflow-y-auto p-8">
            {selected && (
              <DatabaseDetail
                key={selected.id}
                connection={selected}
                isActive={selected.id === activeConnectionId}
                testResult={results[selected.id]}
                onTestResult={(id, r) => setResults((prev) => ({ ...prev, [id]: r }))}
                onSetActive={onSetActive}
                onOpenInQuery={onOpenInQuery}
                onSave={onSave}
                onDelete={onDelete}
                linkedProjects={projectsLinking(projects, 'db', selected.id)}
                onSetGlobal={onSetGlobal}
                onOpenProject={onOpenProject}
              />
            )}
          </div>
        </div>
      )}

      {wizardOpen && <DatabaseWizard onClose={() => setWizardOpen(false)} onSave={onSave} />}
    </div>
  );
};
