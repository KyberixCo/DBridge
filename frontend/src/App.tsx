import React, { useState, useEffect } from 'react';
import { models } from '../wailsjs/go/models';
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
} from '../wailsjs/go/main/App';
import { EventsOn } from '../wailsjs/runtime/runtime';

import { Header } from './components/Header';
import { Sidebar } from './components/shell/Sidebar';
import { PageId, POLICIES_REVIEWED_KEY } from './components/shell/nav';
import { OverviewPage } from './components/overview/OverviewPage';
import { DatabasesPage } from './components/databases/DatabasesPage';
import { SshPage } from './components/ssh/SshPage';
import { SettingsPage } from './components/settings/SettingsPage';
import { QueryStudioTab } from './components/QueryStudioTab';
import { SecurityTab } from './components/SecurityTab';
import { AuditTab } from './components/AuditTab';
import { MemoryTab } from './components/MemoryTab';
import { HardeningTab } from './components/HardeningTab';

const readPoliciesReviewed = () => {
  try {
    return localStorage.getItem(POLICIES_REVIEWED_KEY) === '1';
  } catch {
    return false;
  }
};

export const App: React.FC = () => {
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
    <div className="h-screen w-screen flex flex-col bg-[#05090C] text-[#E0E6ED] overflow-hidden select-none font-sans">
      <Header
        activeConnection={activeConnection}
        sshExposedCount={sshProfiles.filter((p) => p.mcpEnabled).length}
        securityPolicy={securityPolicy}
        onOpenOverview={() => navigate('overview')}
      />

      <div className="flex-1 flex min-h-0">
        {/* contextSlot: reserved for the future context selector (Global / projects). */}
        <Sidebar current={currentPage} onNavigate={navigate} />

        <main className="flex-1 overflow-hidden relative">
          {page(
            'overview',
            <OverviewPage
              active={currentPage === 'overview'}
              status={serverStatus}
              activeConnection={activeConnection}
              connectionCount={connections.length}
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
            />
          )}
          {page('memory', <MemoryTab />)}
          {page('rules', <HardeningTab />)}
          {page('policies', <SecurityTab policy={securityPolicy} onSavePolicy={handleSavePolicy} />)}
          {page('activity', <AuditTab logs={auditLogs} onClearLogs={handleClearLogs} />)}
          {page('settings', <SettingsPage status={serverStatus} onRefreshStatus={refreshServerStatus} />)}
        </main>
      </div>
    </div>
  );
};

export default App;
