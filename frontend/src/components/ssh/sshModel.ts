import { models } from '../../../wailsjs/go/models';

export const fallbackPolicy = () =>
  models.SSHPolicy.createFrom({
    mode: 'read_only',
    allowedCommands: [],
    deniedPatterns: [],
    allowFileRead: true,
    timeoutSeconds: 30,
    maxOutputKb: 64,
    maxCommandsPerMinute: 30,
    allowFileWrite: false,
    allowFileTransfer: false,
    remoteRoots: [],
    maxTransferMb: 0,
    transferTimeoutSeconds: 0,
  });

export const blankSsh = (policy?: models.SSHPolicy) =>
  models.SSHProfile.createFrom({
    id: '',
    name: '',
    host: '',
    port: 22,
    username: '',
    authMethod: 'key',
    description: '',
    mcpEnabled: false,
    policy: policy || fallbackPolicy(),
  });

export const patchSsh = (prev: models.SSHProfile, patch: Partial<models.SSHProfile>) =>
  models.SSHProfile.createFrom({ ...prev, ...patch });

export const sshPayload = (form: models.SSHProfile, staged: models.StagedSSHKey | null) =>
  models.SSHProfile.createFrom({ ...form, stagedKeyToken: staged?.token || '' });

/** The audit target of an SSH entry is "<name> (<user>@<host>:<port>)" (or just the name for operator actions). */
export const auditMatchesHost = (entry: models.AuditLogEntry, profile: models.SSHProfile) =>
  entry.kind === 'ssh' && !!entry.target && (entry.target === profile.name || entry.target.startsWith(`${profile.name} (`));

/** Server-side public key file holding the host key of the given SSH algorithm. */
export const hostKeyFile = (algorithm: string) => {
  const alg = (algorithm || '').toLowerCase();
  const type = alg.includes('ed25519') ? 'ed25519' : alg.includes('ecdsa') ? 'ecdsa' : alg.includes('rsa') ? 'rsa' : 'ed25519';
  return `/etc/ssh/ssh_host_${type}_key.pub`;
};
