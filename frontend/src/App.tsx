import React, { useState, useEffect } from 'react';
import { hardening, models } from '../wailsjs/go/models';
import {
  GetConnections,
  GetActiveConnection,
  SaveConnection,
  DeleteConnection,
  SetActiveConnection,
  GetSecurityPolicy,
  SaveSecurityPolicy,
  GetMCPServerStatus,
  GetAuditLogs,
  ClearAuditLogs,
  GetSSHProfiles,
  SaveSSHProfile,
  DeleteSSHProfile,
  HardeningListWorkspaces,
  SetConnectionGlobal,
  SetSSHGlobal,
} from '../wailsjs/go/main/App';
import { useI18n } from './i18n/LanguageContext';
import { EventsOn } from '../wailsjs/runtime/runtime';

import { Header } from './components/Header';
import { Sidebar } from './components/shell/Sidebar';
import { ContextSelector } from './components/shell/ContextSelector';
import { ProjectsPage } from './components/projects/ProjectsPage';
import { agentConnection, isSshVisible, readStoredContext, storeContext } from './components/projects/visibility';
import { PageId, POLICIES_REVIEWED_KEY } from './components/shell/nav';
import { OverviewPage } from './components/overview/OverviewPage';
import { DatabasesPage } from './components/databases/DatabasesPage';
import { SshPage } from './components/ssh/SshPage';
import { SettingsPage } from './components/settings/SettingsPage';
import { QueryStudioTab } from './components/QueryStudioTab';
import { SecurityTab } from './components/SecurityTab';
import { AuditTab } from './components/AuditTab';
import { MemoryTab } from './components/MemoryTab';
import { CodePage } from './components/code/CodePage';
import { HardeningTab } from './components/HardeningTab';

const readPoliciesReviewed = () => {
  try {
    return localStorage.getItem(POLICIES_REVIEWED_KEY) === '1';
  } catch {
    return false;
  }
};

export const App: React.FC = () => {
  const { t } = useI18n();
  const [currentPage, setCurrentPage] = useState<PageId>('overview');
  // Pages stay mounted once visited so their local state survives navigation.
  const [visited, setVisited] = useState<Set<PageId>>(new Set<PageId>(['overview']));
  const [policiesReviewed, setPoliciesReviewed] = useState<boolean>(readPoliciesReviewed);

  // Application Data States
  const [connections, setConnections] = useState<models.ConnectionProfile[]>([]);
  const [activeConnection, setActiveConnection] = useState<models.ConnectionProfile | null>(null);
  const [securityPolicy, setSecurityPolicy] = useState<models.SecurityPolicy>(models.SecurityPolicy.createFrom());
  const [serverStatus, setServerStatus] = useState<models.MCPServerStatus | null>(null);
  const [auditLogs, setAuditLogs] = useState<models.AuditLogEntry[]>([]);
  const [sshProfiles, setSshProfiles] = useState<models.SSHProfile[]>([]);

  // Context: '' = Global, otherwise a project id (persisted).
  const [projects, setProjects] = useState<hardening.Workspace[]>([]);
  const [projectsLoaded, setProjectsLoaded] = useState(false);
  const [contextId, setContextId] = useState<string>(readStoredContext);
  const [projectWizardOpen, setProjectWizardOpen] = useState(false);
  const [projectFocus, setProjectFocus] = useState('');

  const contextProject = projects.find((p) => p.id === contextId) || null;
  const selectContext = (id: string) => {
    setContextId(id);
    storeContext(id);
  };

  const refreshProjects = async () => {
    try {
      setProjects((await HardeningListWorkspaces()) || []);
    } catch (err) {
      console.error(err);
    } finally {
      setProjectsLoaded(true);
    }
  };

  // A stored project that no longer exists falls back to Global.
  useEffect(() => {
    if (projectsLoaded && contextId && !projects.some((p) => p.id === contextId)) selectContext('');
  }, [projectsLoaded, projects, contextId]);

  const openProject = (id: string) => {
    setProjectFocus(id);
    navigate('projects');
  };

  const openNewProject = () => {
    setProjectWizardOpen(true);
    navigate('projects');
  };

  const navigate = (page: PageId) => {
    setVisited((prev) => (prev.has(page) ? prev : new Set(prev).add(page)));
    setCurrentPage(page);
    if (page === 'policies') {
      try {
        localStorage.setItem(POLICIES_REVIEWED_KEY, '1');
      } catch {}
      setPoliciesReviewed(true);
    }
  };

  useEffect(() => {
    loadAllData();
    refreshProjects();

    // Listen to real-time incoming MCP calls via Wails event bus
    const unbind = EventsOn('mcp:audit', (entry: any) => {
      const parsedEntry = models.AuditLogEntry.createFrom(entry);
      setAuditLogs((prev) => [parsedEntry, ...prev.slice(0, 499)]);
      refreshServerStatus();
    });

    return () => {
      unbind();
    };
  }, []);

  const loadAllData = async () => {
    try {
      const [conns, active, policy, status, logs, ssh] = await Promise.all([
        GetConnections(),
        GetActiveConnection(),
        GetSecurityPolicy(),
        GetMCPServerStatus(),
        GetAuditLogs(),
        GetSSHProfiles(),
      ]);
      setSshProfiles(ssh || []);
      setConnections(conns || []);
      setActiveConnection(active || null);
      if (policy) setSecurityPolicy(policy);
      setServerStatus(status || null);
      setAuditLogs(logs || []);
    } catch (err) {
      console.error('Error loading initial data:', err);
    }
  };

  const refreshServerStatus = async () => {
    try {
      setServerStatus(await GetMCPServerStatus());
    } catch (err) {
      console.error(err);
    }
  };

  // Connection Handlers
  const handleSaveConnection = async (profile: models.ConnectionProfile) => {
    await SaveConnection(profile);
    await loadAllData();
  };

  const handleDeleteConnection = async (id: string) => {
    await DeleteConnection(id);
    await loadAllData();
  };

  const handleSetActiveConnection = async (id: string) => {
    await SetActiveConnection(id);
    setActiveConnection(await GetActiveConnection());
    await refreshServerStatus();
  };

  const handleOpenInQuery = async (id: string) => {
    if (activeConnection?.id !== id) await handleSetActiveConnection(id);
    navigate('query');
  };

  // SSH Handlers
  const refreshSsh = async () => {
    setSshProfiles((await GetSSHProfiles()) || []);
    await refreshServerStatus();
  };

  const handleSaveSsh = async (profile: models.SSHProfile) => {
    const saved = await SaveSSHProfile(profile);
    await refreshSsh();
    return saved;
  };

  const handleDeleteSsh = async (id: string) => {
    await DeleteSSHProfile(id);
    await refreshSsh();
  };

  const handleSetConnectionGlobal = async (id: string, value: boolean) => {
    await SetConnectionGlobal(id, value);
    await loadAllData();
  };

  const handleSetSshGlobal = async (id: string, value: boolean) => {
    await SetSSHGlobal(id, value);
    await refreshSsh();
  };

  // Security Policy Handlers
  const handleSavePolicy = async (newPolicy: models.SecurityPolicy) => {
    await SaveSecurityPolicy(newPolicy);
    setSecurityPolicy(newPolicy);
  };

  // Audit Handlers
  const handleClearLogs = async () => {
    await ClearAuditLogs();
    setAuditLogs([]);
  };

  const page = (id: PageId, node: React.ReactNode) =>
    visited.has(id) ? (
      <div key={id} className={currentPage === id ? 'h-full' : 'hidden'}>
        {node}
      </div>
    ) : null;

  return (
    <div className="h-screen w-screen flex flex-col bg-bg text-fg overflow-hidden select-none font-sans">
      <Header
        contextName={contextProject ? contextProject.name : t.shell.ctx.pill.global}
        agentConnection={agentConnection(connections, activeConnection, contextProject)}
        sshExposedCount={sshProfiles.filter((p) => isSshVisible(p, contextProject)).length}
        securityPolicy={securityPolicy}
        onOpenOverview={() => navigate('overview')}
      />

      <div className="flex-1 flex min-h-0">
        <Sidebar
          current={currentPage}
          onNavigate={navigate}
          contextSlot={
            <ContextSelector projects={projects} value={contextId} onChange={selectContext} onNewProject={openNewProject} />
          }
        />

        <main className="flex-1 overflow-hidden relative">
          {page(
            'overview',
            <OverviewPage
              active={currentPage === 'overview'}
              status={serverStatus}
              activeConnection={activeConnection}
              connectionCount={connections.length}
              connections={connections}
              projects={projects}
              contextProject={contextProject}
              onOpenProject={openProject}
              onNewProject={openNewProject}
              sshProfiles={sshProfiles}
              securityPolicy={securityPolicy}
              auditLogs={auditLogs}
              policyReviewed={policiesReviewed}
              onNavigate={navigate}
            />
          )}
          {page(
            'databases',
            <DatabasesPage
              connections={connections}
              activeConnectionId={activeConnection?.id || ''}
              onSetActive={handleSetActiveConnection}
              onSave={handleSaveConnection}
              onDelete={handleDeleteConnection}
              onOpenInQuery={handleOpenInQuery}
              projects={projects}
              contextProject={contextProject}
              onSetGlobal={handleSetConnectionGlobal}
              onOpenProject={openProject}
            />
          )}
          {page(
            'query',
            <QueryStudioTab
              activeConnection={activeConnection}
              connections={connections}
              onSelectConnection={handleSetActiveConnection}
              onGoToDatabases={() => navigate('databases')}
            />
          )}
          {page(
            'ssh',
            <SshPage
              profiles={sshProfiles}
              auditLogs={auditLogs}
              onSave={handleSaveSsh}
              onDelete={handleDeleteSsh}
              onChanged={refreshSsh}
              onOpenActivity={() => navigate('activity')}
              projects={projects}
              contextProject={contextProject}
              onSetGlobal={handleSetSshGlobal}
              onOpenProject={openProject}
            />
          )}
          {page(
            'projects',
            <ProjectsPage
              projects={projects}
              connections={connections}
              sshProfiles={sshProfiles}
              activeConnection={activeConnection}
              securityPolicy={securityPolicy}
              contextId={contextId}
              focusId={projectFocus}
              wizardOpen={projectWizardOpen}
              onOpenWizard={() => setProjectWizardOpen(true)}
              onCloseWizard={() => setProjectWizardOpen(false)}
              onUseContext={selectContext}
              onChanged={refreshProjects}
            />
          )}
          {page('code', <CodePage />)}
          {page('memory', <MemoryTab project={contextProject} projects={projects} active={currentPage === 'memory'} />)}
          {page('rules', <HardeningTab onWorkspacesChanged={refreshProjects} />)}
          {page('policies', <SecurityTab policy={securityPolicy} onSavePolicy={handleSavePolicy} />)}
          {page('activity', <AuditTab active={currentPage === 'activity'} logs={auditLogs} onClearLogs={handleClearLogs} />)}
          {page('settings', <SettingsPage status={serverStatus} onRefreshStatus={refreshServerStatus} />)}
        </main>
      </div>
    </div>
  );
};

export default App;
