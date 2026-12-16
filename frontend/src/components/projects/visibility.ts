import { hardening, models } from '../../../wailsjs/go/models';

export const CONTEXT_KEY = 'dbridge_context';

export const readStoredContext = (): string => {
  try {
    return localStorage.getItem(CONTEXT_KEY) || '';
  } catch {
    return '';
  }
};

export const storeContext = (id: string) => {
  try {
    if (id) localStorage.setItem(CONTEXT_KEY, id);
    else localStorage.removeItem(CONTEXT_KEY);
  } catch {}
};

type Project = hardening.Workspace | null | undefined;

/** Global resources are visible everywhere; otherwise only to projects that link them. */
export const isConnectionVisible = (c: models.ConnectionProfile, project: Project) =>
  !!c.global || (!!project && (project.connectionIds || []).includes(c.id));

export const isSshLinked = (p: models.SSHProfile, project: Project) =>
  !!p.global || (!!project && (project.sshProfileIds || []).includes(p.id));

/** SSH hosts also need to be exposed and have a trusted host key. */
export const isSshExposed = (p: models.SSHProfile) => p.mcpEnabled && !!p.hostKeyFingerprint;

export const isSshVisible = (p: models.SSHProfile, project: Project) => isSshLinked(p, project) && isSshExposed(p);

/** Database an agent uses in this context: project default if visible, else the global active one if visible. */
export const agentConnection = (
  connections: models.ConnectionProfile[],
  active: models.ConnectionProfile | null,
  project: Project
): models.ConnectionProfile | null => {
  if (project?.defaultConnectionId) {
    const d = connections.find((c) => c.id === project.defaultConnectionId);
    if (d && isConnectionVisible(d, project)) return d;
  }
  if (active && isConnectionVisible(active, project)) return active;
  return null;
};

export const projectsLinking = (
  projects: hardening.Workspace[],
  kind: 'db' | 'ssh',
  id: string
): hardening.Workspace[] =>
  projects.filter((p) => ((kind === 'db' ? p.connectionIds : p.sshProfileIds) || []).includes(id));
