import { hardening } from '../../../wailsjs/go/models';
import { HardeningSaveWorkspace } from '../../../wailsjs/go/main/App';

export type ProjectPatch = Partial<
  Pick<hardening.Workspace, 'name' | 'description' | 'roots' | 'connectionIds' | 'sshProfileIds' | 'defaultConnectionId'>
>;

/** Saves a project with the given fields replaced; everything else is preserved. */
export const saveProject = (ws: hardening.Workspace, patch: ProjectPatch) =>
  HardeningSaveWorkspace(
    hardening.Workspace.createFrom({
      id: ws.id,
      name: ws.name,
      description: ws.description,
      roots: ws.roots || [],
      connectionIds: ws.connectionIds || [],
      sshProfileIds: ws.sshProfileIds || [],
      defaultConnectionId: ws.defaultConnectionId || '',
      ...patch,
    })
  );

export const overlapMessage = (msg: string, hint: string) => (/overlaps/i.test(msg) ? `${hint} ${msg}` : msg);
