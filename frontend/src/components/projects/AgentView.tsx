import React, { useEffect, useState } from 'react';
import { hardening, models } from '../../../wailsjs/go/models';
import { HardeningListRules } from '../../../wailsjs/go/main/App';
import { InfoRow, SectionLabel } from '../ui/form';
import { useI18n } from '../../i18n/LanguageContext';
import { agentConnection, isConnectionVisible, isSshVisible } from './visibility';

interface Props {
  project: hardening.Workspace | null;
  connections: models.ConnectionProfile[];
  sshProfiles: models.SSHProfile[];
  activeConnection: models.ConnectionProfile | null;
  securityPolicy: models.SecurityPolicy | null;
  title?: string;
}

/** Summary of what an agent sees in a context (mirrors the backend visibility rule). */
export const AgentView: React.FC<Props> = ({ project, connections, sshProfiles, activeConnection, securityPolicy, title }) => {
  const { t } = useI18n();
  const c = t.shell.ctx.projects;
  const [ruleCount, setRuleCount] = useState<number | null>(null);

  useEffect(() => {
    if (!project) {
      setRuleCount(null);
      return;
    }
    HardeningListRules(hardening.RuleFilter.createFrom({ scope: 'workspace', workspaceId: project.id, path: '', query: '', includeDisabled: false }))
      .then((r) => setRuleCount((r || []).length))
      .catch(() => setRuleCount(null));
  }, [project?.id]);

  const dbs = connections.filter((x) => isConnectionVisible(x, project));
  const used = agentConnection(connections, activeConnection, project);
  const ssh = sshProfiles.filter((p) => isSshVisible(p, project));
  const list = (names: string[]) => (names.length ? names.join(', ') : c.none);
  const mode = securityPolicy?.mode === 'read_only' ? t.header.secReadOnly : t.header.secPermissive;

  return (
    <div>
      <SectionLabel>{title || c.sees}</SectionLabel>
      <div className="mt-2">
        <InfoRow label={c.seesDb}>{list(dbs.map((x) => (x.global ? `${x.name} (${c.seesGlobal})` : x.name)))}</InfoRow>
        <InfoRow label={c.seesDefault}>{used ? used.name : c.none}</InfoRow>
        <InfoRow label={c.seesSsh}>{list(ssh.map((p) => (p.global ? `${p.name} (${c.seesGlobal})` : p.name)))}</InfoRow>
        <InfoRow label={t.shell.overview.dbMode}>{mode}</InfoRow>
        {project && ruleCount !== null && <InfoRow label={c.seesRules}>{ruleCount}</InfoRow>}
        <InfoRow label={c.seesMemory}>{project ? c.memoryLayers : t.shell.ctx.memory.layerGlobal}</InfoRow>
      </div>
    </div>
  );
};
