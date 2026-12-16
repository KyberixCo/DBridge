import React, { useState } from 'react';
import { ShieldAlert } from 'lucide-react';
import { models } from '../../../wailsjs/go/models';
import { Field, Checkbox, SectionLabel, inputClass, textareaClass } from '../ui/form';
import { Collapsible } from '../ui/Collapsible';
import { useConfirm } from '../ui/ConfirmDialog';
import { useI18n } from '../../i18n/LanguageContext';

interface Props {
  policy: models.SSHPolicy;
  /** Host name the operator must type to enable "full" mode. */
  hostLabel: string;
  onChange: (policy: models.SSHPolicy) => void;
}

const lines = (text: string) => text.split('\n').map((l) => l.trim()).filter(Boolean);

export const SshPolicyEditor: React.FC<Props> = ({ policy, hostLabel, onChange }) => {
  const { t } = useI18n();
  const { confirm, dialog } = useConfirm();
  const [allowedText, setAllowedText] = useState((policy.allowedCommands || []).join('\n'));
  const [deniedText, setDeniedText] = useState((policy.deniedPatterns || []).join('\n'));
  const [rootsText, setRootsText] = useState((policy.remoteRoots || []).join('\n'));

  const patch = (p: Partial<models.SSHPolicy>) => onChange(models.SSHPolicy.createFrom({ ...policy, ...p }));
  const num = (v: string, fallback: number) => parseInt(v) || fallback;
  const mode = policy.mode || 'read_only';

  const selectMode = async (next: string) => {
    if (next === mode) return;
    if (next === 'full') {
      const ok = await confirm({
        title: t.shell.ssh.fullConfirmTitle,
        message: t.ssh.confirmFull,
        confirmLabel: t.shell.ssh.fullConfirmBtn,
        tone: 'danger',
        requireText: hostLabel,
      });
      if (!ok) return;
    }
    patch({ mode: next });
  };

  const modes = [
    { id: 'read_only', label: t.ssh.modeReadOnly, desc: t.ssh.modeReadOnlyDesc, tone: 'border-[#d9ff3f] bg-[#d9ff3f]/5' },
    { id: 'allowlist', label: t.ssh.modeAllowlist, desc: t.ssh.modeAllowlistDesc, tone: 'border-[#38bdf8] bg-[#38bdf8]/5' },
    { id: 'full', label: t.ssh.modeFull, desc: t.ssh.modeFullDesc, tone: 'border-[#e11d48] bg-[#e11d48]/5' },
  ];

  return (
    <div className="space-y-5">
      <section className="space-y-3">
        <SectionLabel>{t.shell.ssh.commandMode}</SectionLabel>
        <div className="grid grid-cols-3 gap-2">
          {modes.map((m) => (
            <button
              type="button"
              key={m.id}
              onClick={() => selectMode(m.id)}
              className={`text-left p-3 border cursor-pointer transition-colors ${mode === m.id ? m.tone : 'border-[#262626] hover:border-[#383838]'}`}
            >
              <div className="text-xs font-bold font-mono text-[#f2efe6]">{m.label}</div>
              <div className="text-[10px] font-mono mt-1 leading-snug text-[#706e68]">{m.desc}</div>
            </button>
          ))}
        </div>
        {mode === 'full' && (
          <div className="flex items-start gap-2 p-2.5 border border-[#e11d48]/60 bg-[#e11d48]/10 text-[#fb7185] text-[11px] font-mono">
            <ShieldAlert className="w-3.5 h-3.5 shrink-0 mt-0.5" />
            <span>{t.ssh.confirmFull}</span>
          </div>
        )}
        {mode === 'allowlist' && (
          <Field label={t.ssh.allowedCommands}>
            <textarea
              className={`${textareaClass} h-24`}
              value={allowedText}
              onChange={(e) => {
                setAllowedText(e.target.value);
                patch({ allowedCommands: lines(e.target.value) });
              }}
              placeholder={t.ssh.allowedCommandsHint}
              spellCheck={false}
            />
          </Field>
        )}
        <Field label={t.ssh.deniedPatterns} hint={t.ssh.deniedPatternsHint}>
          <textarea
            className={`${textareaClass} h-24 text-[10px]`}
            value={deniedText}
            onChange={(e) => {
              setDeniedText(e.target.value);
              patch({ deniedPatterns: lines(e.target.value) });
            }}
            spellCheck={false}
          />
        </Field>
      </section>

      <section className="space-y-3">
        <SectionLabel>{t.shell.ssh.filePolicy}</SectionLabel>
        <div className="space-y-2">
          <Checkbox checked={!!policy.allowFileRead} onChange={(v) => patch({ allowFileRead: v })} label={t.ssh.allowFileRead} />
          <Checkbox checked={!!policy.allowFileWrite} onChange={(v) => patch({ allowFileWrite: v })} label={t.shell.ssh.allowFileWrite} />
          <Checkbox checked={!!policy.allowFileTransfer} onChange={(v) => patch({ allowFileTransfer: v })} label={t.shell.ssh.allowFileTransfer} />
        </div>
        <Field label={t.shell.ssh.remoteRoots} hint={t.shell.ssh.remoteRootsHint}>
          <textarea
            className={`${textareaClass} h-16 text-[10px]`}
            value={rootsText}
            onChange={(e) => {
              setRootsText(e.target.value);
              patch({ remoteRoots: lines(e.target.value) });
            }}
            placeholder="/var/log&#10;/srv/app"
            spellCheck={false}
          />
        </Field>
      </section>

      <Collapsible title={t.shell.common.advanced} description={t.shell.ssh.limitsHint}>
        <div className="grid grid-cols-3 gap-3">
          <Field label={t.ssh.timeout}>
            <input type="number" min={1} max={600} className={inputClass} value={policy.timeoutSeconds || 30} onChange={(e) => patch({ timeoutSeconds: num(e.target.value, 30) })} />
          </Field>
          <Field label={t.ssh.maxOutput}>
            <input type="number" min={1} max={4096} className={inputClass} value={policy.maxOutputKb || 64} onChange={(e) => patch({ maxOutputKb: num(e.target.value, 64) })} />
          </Field>
          <Field label={t.ssh.rate}>
            <input type="number" min={1} max={600} className={inputClass} value={policy.maxCommandsPerMinute || 30} onChange={(e) => patch({ maxCommandsPerMinute: num(e.target.value, 30) })} />
          </Field>
          <Field label={t.shell.ssh.maxTransferMb} hint={t.shell.ssh.zeroDefault}>
            <input type="number" min={0} className={inputClass} value={policy.maxTransferMb || 0} onChange={(e) => patch({ maxTransferMb: parseInt(e.target.value) || 0 })} />
          </Field>
          <Field label={t.shell.ssh.transferTimeout} hint={t.shell.ssh.zeroDefault}>
            <input type="number" min={0} className={inputClass} value={policy.transferTimeoutSeconds || 0} onChange={(e) => patch({ transferTimeoutSeconds: parseInt(e.target.value) || 0 })} />
          </Field>
        </div>
      </Collapsible>
      {dialog}
    </div>
  );
};
