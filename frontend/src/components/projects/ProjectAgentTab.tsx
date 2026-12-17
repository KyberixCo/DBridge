import React, { useState } from 'react';
import { hardening } from '../../../wailsjs/go/models';
import { ClientsSection } from '../settings/ClientsSection';
import { HarnessSection } from './HarnessSection';
import { PreCommitSection } from './PreCommitSection';
import { SessionCompliancePanel } from '../SessionCompliancePanel';
import { useI18n } from '../../i18n/LanguageContext';

/** Configure an agent client so it starts in this project's folder. */
export const ProjectAgentTab: React.FC<{ project: hardening.Workspace }> = ({ project }) => {
  const { t } = useI18n();
  const [inspectionMode, setInspectionMode] = useState(false);
  const [noSsh, setNoSsh] = useState(false);
  const roots = project.roots || [];
  return (
    <div className="max-w-3xl space-y-3">
      {roots.length === 0 && <p className="text-xs font-mono text-warn">{t.shell.ctx.projects.agentNoRepos}</p>}
      <HarnessSection project={project} />
      <PreCommitSection key={project.id} projectId={project.id} />
      <SessionCompliancePanel key={`compliance-${project.id}`} project={project.name} />
      <ClientsSection
        embedded
        roots={roots}
        inspectionMode={inspectionMode}
        noSsh={noSsh}
        onInspectionChange={setInspectionMode}
        onNoSshChange={setNoSsh}
      />
    </div>
  );
};
