import React, { useState } from 'react';
import {
  Server,
  Plus,
  Trash2,
  Edit3,
  ShieldCheck,
  ShieldAlert,
  Loader2,
  KeyRound,
  Lock,
  Fingerprint,
  Power,
} from 'lucide-react';
import { models } from '../../wailsjs/go/models';
import { TestSSHProfile, TrustSSHHostKey, SetSSHProfileMCPEnabled } from '../../wailsjs/go/main/App';
import { useI18n } from '../i18n/LanguageContext';

interface SshTabProps {
  profiles: models.SSHProfile[];
  onNew: () => void;
  onEdit: (profile: models.SSHProfile) => void;
  onDelete: (id: string) => Promise<void>;
  onChanged: () => Promise<void>;
}

const modeColor: Record<string, string> = {
  read_only: 'border-[#d9ff3f] text-[#d9ff3f]',
  allowlist: 'border-[#38bdf8] text-[#38bdf8]',
  full: 'border-[#e11d48] text-[#fb7185]',
};

export const SshTab: React.FC<SshTabProps> = ({ profiles, onNew, onEdit, onDelete, onChanged }) => {
  const { t } = useI18n();
  const [testingId, setTestingId] = useState<string | null>(null);
  const [results, setResults] = useState<Record<string, models.SSHTestResult>>({});
  const [errors, setErrors] = useState<Record<string, string>>({});

  const modeLabel = (mode: string) =>
    mode === 'full' ? t.ssh.modeFull : mode === 'allowlist' ? t.ssh.modeAllowlist : t.ssh.modeReadOnly;

  const setError = (id: string, msg: string) => setErrors((prev) => ({ ...prev, [id]: msg }));

  const handleTest = async (profile: models.SSHProfile) => {
    setTestingId(profile.id);
    setError(profile.id, '');
    try {
      const res = await TestSSHProfile(profile);
      setResults((prev) => ({ ...prev, [profile.id]: res }));
    } catch (err: any) {
      setError(profile.id, err?.message || String(err));
    } finally {
      setTestingId(null);
    }
  };

  const handleTrust = async (profile: models.SSHProfile, res: models.SSHTestResult) => {
    if (!confirm(t.ssh.trustConfirm(res.hostKeyFingerprint))) return;
    try {
      await TrustSSHHostKey(profile.id, res.hostKeyFingerprint, res.hostKeyAlgorithm);
      await onChanged();
      // Re-test so the operator sees authentication succeed with the pinned key.
      const updated = await TestSSHProfile({ ...profile, hostKeyFingerprint: res.hostKeyFingerprint } as models.SSHProfile);
      setResults((prev) => ({ ...prev, [profile.id]: updated }));
    } catch (err: any) {
      setError(profile.id, err?.message || String(err));
    }
  };

  const handleToggle = async (profile: models.SSHProfile) => {
    setError(profile.id, '');
    try {
      await SetSSHProfileMCPEnabled(profile.id, !profile.mcpEnabled);
      await onChanged();
    } catch (err: any) {
      setError(profile.id, err?.message || String(err));
    }
  };

  return (
    <div className="h-full flex flex-col p-6 overflow-y-auto">
      <div className="flex items-center justify-between pb-4 border-b border-[#2e2e2e]">
        <div>
          <div className="flex items-center gap-2">
            <span className="eyebrow">{t.ssh.subsystem}</span>
            <span className="text-[#a7a49c] text-xs font-mono">
              [{profiles.filter((p) => p.mcpEnabled).length}/{profiles.length} MCP]
            </span>
          </div>
          <h2 className="text-xl font-black font-mono text-[#f2efe6] tracking-wide mt-1">{t.ssh.title}</h2>
          <p className="text-xs text-[#a7a49c] font-mono mt-0.5 max-w-3xl">{t.ssh.description}</p>
        </div>
        <button onClick={onNew} className="brutal-button brutal-button--acid">
          <Plus className="w-4 h-4" />
          <span>{t.ssh.newBtn}</span>
        </button>
      </div>

      {profiles.length === 0 ? (
        <div className="flex-1 flex flex-col items-center justify-center border border-dashed border-[#2e2e2e] bg-[#0c0c0c] my-6 p-12 text-center">
          <Server className="w-12 h-12 text-[#2e2e2e] mb-3" />
          <h3 className="font-mono text-sm font-bold text-[#f2efe6] tracking-wider">{t.ssh.emptyTitle}</h3>
          <p className="text-xs font-mono text-[#a7a49c] max-w-md mt-1 mb-4">{t.ssh.emptyDesc}</p>
          <button onClick={onNew} className="brutal-button brutal-button--acid">
            <Plus className="w-4 h-4" />
            <span>{t.ssh.newBtn}</span>
          </button>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4 mt-6">
          {profiles.map((p) => {
            const res = results[p.id];
            const err = errors[p.id];
            const trusted = !!p.hostKeyFingerprint;
            const mode = p.policy?.mode || 'read_only';
            return (
              <div key={p.id} className={`brutal-card flex flex-col justify-between p-4 ${p.mcpEnabled ? 'brutal-card-selected' : ''}`}>
                <div>
                  <div className="flex items-center justify-between mb-2">
                    <span className={`px-1.5 py-0.5 border text-[10px] font-mono font-black ${modeColor[mode] || modeColor.read_only}`}>
                      {t.ssh.mode}: {modeLabel(mode)}
                    </span>
                    <button
                      onClick={() => handleToggle(p)}
                      title={t.ssh.mcpAccess}
                      className={`flex items-center gap-1.5 px-2 py-0.5 text-[10px] font-mono font-black border cursor-pointer transition-colors ${
                        p.mcpEnabled
                          ? 'bg-[#d9ff3f] text-[#050505] border-[#d9ff3f]'
                          : 'border-[#2e2e2e] text-[#a7a49c] hover:text-[#d9ff3f] hover:border-[#d9ff3f]'
                      }`}
                    >
                      <Power className="w-3 h-3" />
                      {p.mcpEnabled ? t.ssh.mcpOn : t.ssh.mcpOff}
                    </button>
                  </div>

                  <h3 className="font-mono text-sm font-bold text-[#f2efe6] tracking-wide truncate">{p.name}</h3>
                  {p.description && <p className="text-[10px] font-mono text-[#a7a49c] truncate">{p.description}</p>}

                  <div className="mt-3 space-y-1.5 text-xs font-mono text-[#a7a49c] bg-[#050505] p-2.5 border border-[#2e2e2e]">
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-[10px]">TARGET</span>
                      <span className="text-[#f2efe6] truncate">
                        <span className="text-[#38bdf8]">{p.username}</span>@{p.host}:{p.port || 22}
                      </span>
                    </div>
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-[10px]">{t.ssh.auth}</span>
                      <span className="flex items-center gap-1 text-[#f2efe6] truncate">
                        {p.authMethod === 'key' ? <KeyRound className="w-3 h-3 text-[#d9ff3f]" /> : <Lock className="w-3 h-3 text-[#a7a49c]" />}
                        {p.authMethod === 'key' ? `${t.ssh.authKey} · ${p.keyType || p.keyFormat || ''}` : t.ssh.authPassword}
                      </span>
                    </div>
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-[10px]">{t.ssh.hostKey}</span>
                      {trusted ? (
                        <span className="flex items-center gap-1 text-[#d9ff3f] truncate" title={p.hostKeyFingerprint}>
                          <Fingerprint className="w-3 h-3" />
                          {t.ssh.hostKeyTrusted} {p.hostKeyFingerprint.slice(7, 19)}…
                        </span>
                      ) : (
                        <span className="text-[#fbbf24] text-[10px] font-bold">{t.ssh.hostKeyMissing}</span>
                      )}
                    </div>
                  </div>

                  {res && (
                    <div
                      className={`mt-2 p-2 border text-[11px] font-mono space-y-1 ${
                        res.hostKeyStatus === 'mismatch'
                          ? 'border-[#e11d48] bg-[#e11d48]/15 text-[#fb7185]'
                          : res.success
                          ? 'border-[#d9ff3f] bg-[#d9ff3f]/10 text-[#d9ff3f]'
                          : res.hostKeyStatus === 'unknown'
                          ? 'border-[#fbbf24] bg-[#fbbf24]/10 text-[#fbbf24]'
                          : 'border-[#e11d48] bg-[#e11d48]/10 text-[#fb7185]'
                      }`}
                    >
                      <div className="flex items-center justify-between font-bold">
                        <span className="flex items-center gap-1">
                          {res.success ? <ShieldCheck className="w-3 h-3" /> : <ShieldAlert className="w-3 h-3" />}
                          {res.hostKeyStatus === 'mismatch' ? 'MISMATCH' : res.success ? 'OK' : res.hostKeyStatus === 'unknown' ? 'VERIFY' : 'ERROR'}
                        </span>
                        <span>{res.latencyMs}ms</span>
                      </div>
                      <div className="text-[10px] break-words">
                        {res.hostKeyStatus === 'mismatch' ? t.ssh.mismatchWarning : res.message}
                      </div>
                      {res.hostKeyFingerprint && res.hostKeyStatus !== 'trusted' && (
                        <div className="space-y-1 pt-1">
                          <div className="text-[10px] text-[#f2efe6] break-all select-all">
                            {res.hostKeyAlgorithm} {res.hostKeyFingerprint}
                          </div>
                          <div className="text-[9px] opacity-80">
                            {res.knownHostsMatch ? `✓ ${t.ssh.knownHostsMatch}` : t.ssh.knownHostsNoMatch}
                          </div>
                          <button
                            onClick={() => handleTrust(p, res)}
                            className={`w-full mt-1 py-1 text-[10px] font-black border cursor-pointer ${
                              res.hostKeyStatus === 'mismatch'
                                ? 'border-[#e11d48] text-[#fb7185] hover:bg-[#e11d48]/20'
                                : 'border-[#fbbf24] text-[#fbbf24] hover:bg-[#fbbf24]/20'
                            }`}
                          >
                            {t.ssh.trustBtn}
                          </button>
                        </div>
                      )}
                      {res.serverVersion && <div className="text-[9px] opacity-80 truncate">{res.serverVersion}</div>}
                    </div>
                  )}
                  {err && (
                    <div className="mt-2 p-2 border border-[#e11d48] bg-[#e11d48]/10 text-[#fb7185] text-[10px] font-mono break-words">{err}</div>
                  )}
                </div>

                <div className="flex items-center justify-between pt-3 mt-4 border-t border-[#2e2e2e]">
                  <button
                    onClick={() => handleTest(p)}
                    disabled={testingId === p.id}
                    className="brutal-button brutal-button--ghost py-1 px-3 min-h-[30px] text-xs"
                  >
                    {testingId === p.id ? <Loader2 className="w-3 h-3 animate-spin" /> : <ShieldCheck className="w-3 h-3 text-[#d9ff3f]" />}
                    <span>{testingId === p.id ? t.ssh.testing : t.ssh.testBtn}</span>
                  </button>
                  <div className="flex items-center gap-1">
                    <button onClick={() => onEdit(p)} className="p-1.5 text-[#a7a49c] hover:text-[#f2efe6] hover:bg-[#171717]" title={t.common.edit}>
                      <Edit3 className="w-3.5 h-3.5" />
                    </button>
                    <button onClick={() => onDelete(p.id)} className="p-1.5 text-[#a7a49c] hover:text-[#e11d48] hover:bg-[#171717]" title={t.common.delete}>
                      <Trash2 className="w-3.5 h-3.5" />
                    </button>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
};
