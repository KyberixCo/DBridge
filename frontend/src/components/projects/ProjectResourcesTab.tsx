import React, { useState } from 'react';
import { hardening, models } from '../../../wailsjs/go/models';
import { InlineError } from '../ui/form';
import { errorMessage } from '../memory/ui';
import { ResourceLinks, LinkState } from './ResourceLinks';
import { saveProject } from './projectModel';

interface Props {
  project: hardening.Workspace;
  connections: models.ConnectionProfile[];
  sshProfiles: models.SSHProfile[];
  onChanged: () => Promise<void> | void;
}

/** Links save immediately on every change. */
export const ProjectResourcesTab: React.FC<Props> = ({ project, connections, sshProfiles, onChanged }) => {
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const value: LinkState = {
    connectionIds: project.connectionIds || [],
    sshProfileIds: project.sshProfileIds || [],
    defaultConnectionId: project.defaultConnectionId || '',
  };

  const change = async (next: LinkState) => {
    setBusy(true);
    setError('');
    try {
      await saveProject(project, next);
      await onChanged();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="max-w-xl space-y-4">
      <ResourceLinks connections={connections} sshProfiles={sshProfiles} value={value} onChange={change} disabled={busy} />
      <InlineError message={error} />
    </div>
  );
};
