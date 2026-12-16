import React, { useEffect, useState } from 'react';
import { X, KeyRound, FileKey, Loader2, ShieldAlert, Info } from 'lucide-react';
import { models } from '../../wailsjs/go/models';
import { StageSSHKeyFile, GetDefaultSSHPolicy } from '../../wailsjs/go/main/App';
import { TacticalButton } from './atoms/TacticalButton';
import { useI18n } from '../i18n/LanguageContext';

interface SshModalProps {
  isOpen: boolean;
  initialProfile: models.SSHProfile | null;
  onClose: () => void;
  onSave: (profile: models.SSHProfile) => Promise<void>;
}

const inputClass =
  'w-full bg-[#121212] border border-[#2e2e2e] px-2.5 py-1.5 text-xs text-[#f2efe6] font-mono focus:border-[#d9ff3f] focus:outline-none';
const labelClass = 'block text-[10px] text-[#a7a49c] font-black uppercase tracking-wider mb-1';

const blank = (policy?: models.SSHPolicy) =>
  models.SSHProfile.createFrom({
    id: '',
    name: '',
    host: '',
    port: 22,
    username: '',
    authMethod: 'key',
    description: '',
    mcpEnabled: false,
    policy: policy || { mode: 'read_only', allowedCommands: [], deniedPatterns: [], allowFileRead: true, timeoutSeconds: 30, maxOutputKb: 64, maxCommandsPerMinute: 30 },
  });

export const SshModal: React.FC<SshModalProps> = ({ isOpen, initialProfile, onClose, onSave }) => {
  const { t } = useI18n();
  const [form, setForm] = useState<models.SSHProfile>(blank());
  const [staged, setStaged] = useState<models.StagedSSHKey | null>(null);
  const [allowedText, setAllowedText] = useState('');
  const [deniedText, setDeniedText] = useState('');
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!isOpen) return;
    setError('');
    setStaged(null);
    const init = async () => {
      let profile = initialProfile ? models.SSHProfile.createFrom({ ...initialProfile }) : null;
      if (!profile) {
        const policy = await GetDefaultSSHPolicy().catch(() => undefined);
        profile = blank(policy);
      }
      setForm(profile);
      setAllowedText((profile.policy?.allowedCommands || []).join('\n'));
      setDeniedText((profile.policy?.deniedPatterns || []).join('\n'));
    };
    init();
  }, [isOpen, initialProfile]);

  if (!isOpen) return null;

  const set = (field: keyof models.SSHProfile, value: any) =>
    setForm((prev) => models.SSHProfile.createFrom({ ...prev, [field]: value }));
  const setPolicy = (field: keyof models.SSHPolicy, value: any) =>
    setForm((prev) => models.SSHProfile.createFrom({ ...prev, policy: { ...prev.policy, [field]: value } }));

  const handleLoadKey = async () => {
    setError('');
    try {
      const res = await StageSSHKeyFile();
      if (res) {
        setStaged(res);
        set('privateKey', '');
      }
    } catch (err: any) {
      setError(err?.message || String(err));
    }
  };

  const handleMode = (mode: string) => {
    if (mode === 'full' && form.policy?.mode !== 'full' && !confirm(t.ssh.confirmFull)) return;
    setPolicy('mode', mode);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.name.trim() || !form.host.trim() || !form.username.trim()) {
      setError(t.ssh.requiredError);
      return;
    }
    const lines = (text: string) => text.split('\n').map((l) => l.trim()).filter(Boolean);
    const payload = models.SSHProfile.createFrom({
      ...form,
      stagedKeyToken: staged?.token || '',
      policy: { ...form.policy, allowedCommands: lines(allowedText), deniedPatterns: lines(deniedText) },
    });
    setSaving(true);
    setError('');
    try {
      await onSave(payload);
      onClose();
    } catch (err: any) {
      setError(err?.message || String(err));
    } finally {
      setSaving(false);
    }
  };

  const mode = form.policy?.mode || 'read_only';
  const modes: { id: string; label: string; desc: string; tone: string }[] = [
    { id: 'read_only', label: t.ssh.modeReadOnly, desc: t.ssh.modeReadOnlyDesc, tone: 'border-[#d9ff3f] text-[#d9ff3f]' },
    { id: 'allowlist', label: t.ssh.modeAllowlist, desc: t.ssh.modeAllowlistDesc, tone: 'border-[#38bdf8] text-[#38bdf8]' },
    { id: 'full', label: t.ssh.modeFull, desc: t.ssh.modeFullDesc, tone: 'border-[#e11d48] text-[#fb7185]' },
  ];

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-xs p-4">
      <div className="brutal-card w-full max-w-2xl bg-[#0c0c0c] border-2 border-[#2e2e2e] text-[#f2efe6] shadow-[8px_8px_0_#050505]">
        <div className="flex items-center justify-between px-5 py-3 border-b border-[#2e2e2e] bg-[#050505]">
          <span className="eyebrow text-xs font-black">{form.id ? t.ssh.modalEdit : t.ssh.modalNew}</span>
          <button onClick={onClose} className="text-[#a7a49c] hover:text-white cursor-pointer">
            <X className="w-4 h-4" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="p-5 space-y-4 text-xs font-mono max-h-[82vh] overflow-y-auto">
          <div className="grid grid-cols-6 gap-3">
            <div className="col-span-6">
              <label className={labelClass}>{t.ssh.name}</label>
              <input className={inputClass} value={form.name} onChange={(e) => set('name', e.target.value)} placeholder="web-staging-01" />
            </div>
            <div className="col-span-4">
              <label className={labelClass}>{t.ssh.host}</label>
              <input className={inputClass} value={form.host} onChange={(e) => set('host', e.target.value)} placeholder="10.0.0.12 / host.example.com" />
            </div>
            <div className="col-span-2">
              <label className={labelClass}>{t.ssh.port}</label>
              <input type="number" min={1} max={65535} className={inputClass} value={form.port || 22} onChange={(e) => set('port', parseInt(e.target.value) || 22)} />
            </div>
            <div className="col-span-3">
              <label className={labelClass}>{t.ssh.username}</label>
              <input className={inputClass} value={form.username} onChange={(e) => set('username', e.target.value)} placeholder="deploy" autoComplete="off" />
            </div>
            <div className="col-span-3">
              <label className={labelClass}>{t.ssh.auth}</label>
              <div className="flex">
                {(['key', 'password'] as const).map((m) => (
                  <button
                    type="button"
                    key={m}
                    onClick={() => set('authMethod', m)}
                    className={`flex-1 py-1.5 text-[10px] font-black border cursor-pointer ${
                      form.authMethod === m ? 'border-[#d9ff3f] bg-[#d9ff3f] text-[#050505]' : 'border-[#2e2e2e] text-[#a7a49c] hover:text-[#f2efe6]'
                    }`}
                  >
                    {m === 'key' ? t.ssh.authKey : t.ssh.authPassword}
                  </button>
                ))}
              </div>
            </div>
            <div className="col-span-6">
              <label className={labelClass}>{t.ssh.descriptionLabel}</label>
              <input className={inputClass} value={form.description || ''} onChange={(e) => set('description', e.target.value)} placeholder={t.ssh.descriptionHint} />
            </div>
          </div>

          {/* Credentials */}
          <div className="p-3 bg-[#080808] border border-[#2e2e2e] space-y-3">
            {form.authMethod === 'password' ? (
              <div>
                <label className={labelClass}>{t.ssh.password}</label>
                <input
                  type="password"
                  autoComplete="new-password"
                  className={inputClass}
                  value={form.password || ''}
                  onChange={(e) => set('password', e.target.value)}
                  placeholder={form.hasPassword ? t.ssh.passwordStored : ''}
                />
              </div>
            ) : (
              <>
                <div>
                  <label className={labelClass}>{t.ssh.privateKey}</label>
                  <div className="flex items-center gap-2 flex-wrap">
                    <button
                      type="button"
                      onClick={handleLoadKey}
                      className="flex items-center gap-1.5 px-2.5 py-1 bg-[#141414] hover:bg-[#1f1f1f] border border-[#2e2e2e] text-[#f2efe6] font-bold text-[10px] cursor-pointer"
                    >
                      <FileKey className="w-3.5 h-3.5 text-[#d9ff3f]" />
                      {t.ssh.loadKeyFile}
                    </button>
                    {staged && (
                      <span className="text-[10px] text-[#d9ff3f] break-all">
                        ✓ {staged.fileName} · {staged.format}
                        {staged.keyType ? ` · ${staged.keyType}` : ''}
                        {staged.encrypted ? ' · 🔒' : ''}
                        {staged.publicKeySha256 ? ` · ${staged.publicKeySha256}` : ''}
                      </span>
                    )}
                    {!staged && form.hasPrivateKey && (
                      <span className="text-[10px] text-[#a7a49c] break-all">
                        <KeyRound className="w-3 h-3 inline mr-1 text-[#d9ff3f]" />
                        {t.ssh.keyStored(form.keyFileName || form.keyType)} {form.publicKeySha256}
                      </span>
                    )}
                  </div>
                  {!staged && (
                    <textarea
                      className={`${inputClass} mt-2 h-20 text-[10px]`}
                      value={form.privateKey || ''}
                      onChange={(e) => set('privateKey', e.target.value)}
                      placeholder={t.ssh.pasteKey}
                      spellCheck={false}
                      autoComplete="off"
                    />
                  )}
                  <p className="text-[9px] text-[#a7a49c] mt-1">{t.ssh.keyHint}</p>
                </div>
                <div>
                  <label className={labelClass}>{t.ssh.passphrase}</label>
                  <input
                    type="password"
                    autoComplete="new-password"
                    className={inputClass}
                    value={form.keyPassphrase || ''}
                    onChange={(e) => set('keyPassphrase', e.target.value)}
                    placeholder={form.hasPassphrase ? t.ssh.passphraseStored : ''}
                  />
                  {form.hasPassphrase && (
                    <label className="flex items-center gap-1.5 mt-1 text-[10px] text-[#a7a49c] cursor-pointer">
                      <input type="checkbox" checked={!!form.clearPassphrase} onChange={(e) => set('clearPassphrase', e.target.checked)} />
                      {t.ssh.clearPassphrase}
                    </label>
                  )}
                </div>
              </>
            )}
          </div>

          {/* Policy */}
          <div className="p-3 bg-[#080808] border border-[#2e2e2e] space-y-3">
            <span className="text-[10px] text-[#a7a49c] font-black uppercase tracking-wider">{t.ssh.policyTitle}</span>
            <div className="grid grid-cols-3 gap-2">
              {modes.map((m) => (
                <button
                  type="button"
                  key={m.id}
                  onClick={() => handleMode(m.id)}
                  className={`text-left p-2 border cursor-pointer transition-colors ${
                    mode === m.id ? `${m.tone} bg-[#141414]` : 'border-[#2e2e2e] text-[#a7a49c] hover:text-[#f2efe6]'
                  }`}
                >
                  <div className="font-black text-[11px]">{m.label}</div>
                  <div className="text-[9px] mt-1 leading-snug text-[#a7a49c]">{m.desc}</div>
                </button>
              ))}
            </div>

            {mode === 'allowlist' && (
              <div>
                <label className={labelClass}>{t.ssh.allowedCommands}</label>
                <textarea className={`${inputClass} h-20`} value={allowedText} onChange={(e) => setAllowedText(e.target.value)} placeholder={t.ssh.allowedCommandsHint} spellCheck={false} />
              </div>
            )}
            {mode === 'full' && (
              <div className="flex items-start gap-2 p-2 border border-[#e11d48] bg-[#e11d48]/10 text-[#fb7185] text-[10px]">
                <ShieldAlert className="w-3.5 h-3.5 shrink-0" />
                <span>{t.ssh.confirmFull}</span>
              </div>
            )}

            <div>
              <label className={labelClass}>{t.ssh.deniedPatterns}</label>
              <textarea className={`${inputClass} h-24 text-[10px]`} value={deniedText} onChange={(e) => setDeniedText(e.target.value)} spellCheck={false} />
              <p className="text-[9px] text-[#a7a49c] mt-1">{t.ssh.deniedPatternsHint}</p>
            </div>

            <div className="grid grid-cols-4 gap-2 items-end">
              <div>
                <label className={labelClass}>{t.ssh.timeout}</label>
                <input type="number" min={1} max={600} className={inputClass} value={form.policy?.timeoutSeconds || 30} onChange={(e) => setPolicy('timeoutSeconds', parseInt(e.target.value) || 30)} />
              </div>
              <div>
                <label className={labelClass}>{t.ssh.maxOutput}</label>
                <input type="number" min={1} max={4096} className={inputClass} value={form.policy?.maxOutputKb || 64} onChange={(e) => setPolicy('maxOutputKb', parseInt(e.target.value) || 64)} />
              </div>
              <div>
                <label className={labelClass}>{t.ssh.rate}</label>
                <input type="number" min={1} max={600} className={inputClass} value={form.policy?.maxCommandsPerMinute || 30} onChange={(e) => setPolicy('maxCommandsPerMinute', parseInt(e.target.value) || 30)} />
              </div>
              <label className="flex items-center gap-1.5 text-[10px] text-[#a7a49c] cursor-pointer pb-2">
                <input type="checkbox" checked={!!form.policy?.allowFileRead} onChange={(e) => setPolicy('allowFileRead', e.target.checked)} />
                {t.ssh.allowFileRead}
              </label>
            </div>
          </div>

          <div className="flex items-start gap-2 text-[10px] text-[#a7a49c]">
            <Info className="w-3.5 h-3.5 shrink-0 text-[#38bdf8]" />
            <span>{t.ssh.securityNote}</span>
          </div>

          {error && <div className="p-2 border border-[#e11d48] bg-[#e11d48]/10 text-[#fb7185] text-[11px] break-words">{error}</div>}

          <div className="flex items-center justify-end gap-2 pt-2 border-t border-[#2e2e2e]">
            <TacticalButton type="button" variant="ghost" onClick={onClose}>
              {t.common.cancel}
            </TacticalButton>
            <TacticalButton type="submit" variant="acid" disabled={saving} icon={saving ? <Loader2 className="w-3 h-3 animate-spin" /> : undefined}>
              {saving ? t.ssh.saving : t.common.save}
            </TacticalButton>
          </div>
        </form>
      </div>
    </div>
  );
};
