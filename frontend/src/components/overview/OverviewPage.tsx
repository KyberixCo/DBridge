import React, { useEffect, useState } from 'react';
import { hardening, models } from '../../../wailsjs/go/models';
import { DetectMCPClients } from '../../../wailsjs/go/main/App';
import { PageHeader } from '../ui/PageHeader';
import { StatusPill } from '../ui/StatusPill';
import { InfoRow } from '../ui/form';
import { useI18n } from '../../i18n/LanguageContext';
import { formatDate } from '../memory/ui';
import { PageId } from '../shell/nav';
import { Checklist } from './Checklist';
import { agentConnection, isSshVisible } from '../projects/visibility';

interface Props {
  active: boolean;
  status: models.MCPServerStatus | null;
  activeConnection: models.ConnectionProfile | null;
  connectionCount: number;
  connections: models.ConnectionProfile[];
  projects: hardening.Workspace[];
  /** Selected context: null = Global. */
  contextProject: hardening.Workspace | null;
  onOpenProject: (id: string) => void;
  onNewProject: () => void;
  sshProfiles: models.SSHProfile[];
  securityPolicy: models.SecurityPolicy | null;
  auditLogs: models.AuditLogEntry[];
  policyReviewed: boolean;
  onNavigate: (page: PageId) => void;
}

const Card: React.FC<{ title: string; action?: { label: string; onClick: () => void }; children: React.ReactNode }> = ({
  title,
  action,
  children,
}) => (
  <div className="border border-[#1f1f1f] p-4 space-y-2">
    <div className="flex items-center justify-between">
      <h3 className="text-[10px] font-mono font-black uppercase tracking-[0.14em] text-[#a7a49c]">{title}</h3>
      {action && (
        <button onClick={action.onClick} className="text-[10px] font-mono text-[#d9ff3f] hover:underline cursor-pointer">
          {action.label}
        </button>
      )}
    </div>
    {children}
  </div>
);

export const OverviewPage: React.FC<Props> = ({
  active,
  status,
  activeConnection,
  connectionCount,
  connections,
  projects,
  contextProject,
  onOpenProject,
  onNewProject,
  sshProfiles,
  securityPolicy,
  auditLogs,
  policyReviewed,
  onNavigate,
}) => {
  const { t } = useI18n();
  const [agentConnected, setAgentConnected] = useState(false);

  // Clients are configured from Settings: re-check every time Overview is shown.
  useEffect(() => {
    if (!active) return;
    DetectMCPClients('')
      .then((clients) => setAgentConnected((clients || []).some((c) => c.configured)))
      .catch(() => {});
  }, [active]);

  const exposed = sshProfiles.filter((p) => isSshVisible(p, contextProject));
  const agentDb = agentConnection(connections, activeConnection, contextProject);
  const contextName = contextProject ? contextProject.name : t.shell.ctx.selector.global;
  const readOnly = securityPolicy?.mode === 'read_only';
  const recent = auditLogs.slice(0, 8);
  const hasResource = connectionCount > 0 || sshProfiles.length > 0;

  const items = [
    {
      id: 'agent',
      label: t.shell.overview.stepAgent,
      hint: t.shell.overview.stepAgentHint,
      done: agentConnected,
      actionLabel: t.shell.overview.stepAgentAction,
      onAction: () => onNavigate('settings'),
    },
    {
      id: 'resource',
      label: t.shell.overview.stepResource,
      hint: t.shell.overview.stepResourceHint,
      done: hasResource,
      actionLabel: t.shell.overview.stepResourceAction,
      onAction: () => onNavigate('databases'),
    },
    {
      id: 'policy',
      label: t.shell.overview.stepPolicy,
      hint: t.shell.overview.stepPolicyHint,
      done: policyReviewed,
      actionLabel: t.shell.overview.stepPolicyAction,
      onAction: () => onNavigate('policies'),
    },
    {
      id: 'project',
      label: t.shell.ctx.overview.stepProject,
      hint: t.shell.ctx.overview.stepProjectHint,
      done: projects.length > 0,
      optional: true,
      actionLabel: t.shell.ctx.overview.stepProjectAction,
      onAction: onNewProject,
    },
  ];
  const incomplete = items.some((i) => !i.done && !i.optional);

  return (
    <div className="h-full flex flex-col overflow-hidden">
      <PageHeader title={t.shell.nav.overview} description={t.shell.overview.description} />
      <div className="flex-1 overflow-y-auto border-t border-[#1f1f1f]">
        <div className="max-w-5xl px-8 py-6 space-y-6">
          {incomplete && <Checklist title={t.shell.overview.checklistTitle} items={items} />}

          <div className="flex items-center justify-between gap-3">
            <h3 className="text-[10px] font-mono font-black uppercase tracking-[0.14em] text-[#a7a49c]">
              {t.shell.ctx.overview.contextTitle(contextName)}
            </h3>
            {contextProject && (
              <button onClick={() => onOpenProject(contextProject.id)} className="text-[10px] font-mono text-[#d9ff3f] hover:underline cursor-pointer">
                {t.shell.ctx.overview.switchTo}
              </button>
            )}
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <Card title={t.shell.overview.mcpServer} action={{ label: t.shell.nav.settings, onClick: () => onNavigate('settings') }}>
              <div className="flex items-center gap-2">
                <StatusPill tone={status?.running ? 'ok' : 'danger'}>{status?.running ? t.shell.settings.running : t.mcpModal.statusOffline}</StatusPill>
                <span className="text-xs font-mono text-[#a7a49c]">:{status?.port || 8085}</span>
              </div>
              <div>
                <InfoRow label={t.shell.overview.requests}>{status?.totalRequests ?? 0}</InfoRow>
                <InfoRow label={t.shell.overview.blocked}>{status?.blockedRequests ?? 0}</InfoRow>
              </div>
            </Card>

            <Card title={t.shell.overview.activeDb} action={{ label: t.shell.nav.databases, onClick: () => onNavigate('databases') }}>
              {agentDb ? (
                <div>
                  <div className="text-sm font-mono font-bold text-[#f2efe6]">{agentDb.name}</div>
                  <div className="text-xs font-mono text-[#706e68]">
                    {agentDb.username}@{agentDb.host}:{agentDb.port}
                  </div>
                </div>
              ) : (
                <p className="text-xs font-mono text-[#a7a49c]">{t.shell.overview.noActiveDb}</p>
              )}
            </Card>

            <Card title={t.shell.overview.sshExposed} action={{ label: t.shell.nav.ssh, onClick: () => onNavigate('ssh') }}>
              {exposed.length === 0 ? (
                <p className="text-xs font-mono text-[#a7a49c]">{t.shell.overview.noSshExposed}</p>
              ) : (
                <ul className="space-y-1">
                  {exposed.map((p) => (
                    <li key={p.id} className="text-xs font-mono text-[#f2efe6] flex items-center justify-between gap-2">
                      <span className="truncate">{p.name}</span>
                      <span className="text-[10px] text-[#706e68] shrink-0">
                        {p.policy?.mode === 'full' ? t.ssh.modeFull : p.policy?.mode === 'allowlist' ? t.ssh.modeAllowlist : t.ssh.modeReadOnly}
                      </span>
                    </li>
                  ))}
                </ul>
              )}
            </Card>

            <Card title={t.shell.overview.policy} action={{ label: t.shell.nav.policies, onClick: () => onNavigate('policies') }}>
              <div>
                <InfoRow label={t.shell.overview.dbMode}>
                  <span className={readOnly ? 'text-[#d9ff3f]' : 'text-[#fb7185]'}>{readOnly ? t.header.secReadOnly : t.header.secPermissive}</span>
                </InfoRow>
                <InfoRow label={t.shell.overview.plsql}>{securityPolicy?.allowPlsql ? t.shell.common.on : t.shell.common.off}</InfoRow>
                <InfoRow label={t.security.maxRowsTitle}>{securityPolicy?.maxRows ?? '—'}</InfoRow>
              </div>
            </Card>
          </div>

          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <h3 className="text-[10px] font-mono font-black uppercase tracking-[0.14em] text-[#a7a49c]">{t.shell.overview.recentActivity}</h3>
              <button onClick={() => onNavigate('activity')} className="text-[10px] font-mono text-[#d9ff3f] hover:underline cursor-pointer">
                {t.shell.common.viewAllActivity}
              </button>
            </div>
            {recent.length === 0 ? (
              <p className="text-xs font-mono text-[#706e68] py-3">{t.shell.overview.noActivity}</p>
            ) : (
              <div className="divide-y divide-[#1a1a1a] border-y border-[#1a1a1a]">
                {recent.map((l) => (
                  <div key={l.id} className="py-2 flex items-center gap-3 text-xs font-mono">
                    <span className={`w-1.5 h-1.5 rounded-full shrink-0 ${l.allowed ? 'bg-[#d9ff3f]' : 'bg-[#e11d48]'}`} />
                    <span className={`shrink-0 ${l.kind === 'ssh' ? 'text-[#38bdf8]' : 'text-[#a855f7]'}`}>{l.toolName}</span>
                    <span className="text-[#a7a49c] truncate flex-1">{l.query || l.reason}</span>
                    <span className="text-[10px] text-[#5a5a5a] shrink-0">{formatDate(l.timestamp)}</span>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
};
