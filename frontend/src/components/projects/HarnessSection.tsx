import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { hardening, harness } from '../../../wailsjs/go/models';
import {
  HarnessInstall,
  HarnessPreview,
  HarnessSaveSettings,
  HarnessStatus,
  HarnessSync,
  HarnessUninstall,
} from '../../../wailsjs/go/main/App';
import { EventsOn } from '../../../wailsjs/runtime/runtime';
import {
  Button,
  Checkbox,
  InlineError,
  InlineNotice,
  Modal,
  Segmented,
  SectionLabel,
  StatusPill,
  inputClass,
  errorText,
  textareaClass,
  useConfirm,
  type PillTone,
} from '../ui';
import { useI18n } from '../../i18n/LanguageContext';

const statusTone: Record<string, PillTone> = {
  current: 'ok',
  outdated: 'warn',
  modified: 'info',
  stale: 'warn',
  missing: 'neutral',
  broken: 'danger',
};

type Draft = Omit<harness.Settings, 'convertValues'>;

const roleIds = ['orchestrator', 'explorer', 'implementer', 'verifier', 'reviewer'] as const;
type RoleId = (typeof roleIds)[number];
const efforts = ['', 'low', 'medium', 'high'] as const;

/** Suggestions only: the exact names come from Copilot's model picker and change over time. */
const modelSuggestions = [
  'Claude Sonnet 4.5 (copilot)',
  'Claude Haiku 4.5 (copilot)',
  'GPT-5 (copilot)',
  'GPT-5 mini (copilot)',
  'Gemini 2.5 Pro (copilot)',
];

const sameSettings = (a: Draft | null, b: Draft | null) => JSON.stringify(a) === JSON.stringify(b);

/** Shows a path relative to the project root that contains it. */
const relativeTo = (roots: string[], path: string) => {
  const root = roots
    .filter((r) => path === r || path.startsWith(r.endsWith('/') || r.endsWith('\\') ? r : r + '/') || path.startsWith(r + '\\'))
    .sort((a, b) => b.length - a.length)[0];
  if (!root) return path;
  const base = root.split(/[\\/]/).filter(Boolean).pop() || root;
  return `${base}/${path.slice(root.length).replace(/^[\\/]/, '').replace(/\\/g, '/')}`;
};

/** Agent harness: master contract injection into the project's instruction files. */
export const HarnessSection: React.FC<{ project: hardening.Workspace }> = ({ project }) => {
  const { t } = useI18n();
  const h = t.shell.ctx.harness;
  const { confirm, dialog } = useConfirm();
  const [saved, setSaved] = useState<Draft | null>(null);
  const [draft, setDraft] = useState<Draft | null>(null);
  const [files, setFiles] = useState<harness.FileStatus[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [preview, setPreview] = useState<{ path: string; content: string } | null>(null);
  const roots = project.roots || [];

  const load = useCallback(async () => {
    try {
      const st = await HarnessStatus(project.id);
      setSaved(st.settings);
      // Keep unsaved edits; installation state always comes from the backend.
      setDraft((d) => (d ? { ...d, enabled: st.settings.enabled } : st.settings));
      setFiles(st.files || []);
    } catch (err) {
      setError(errorText(err, t));
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [project.id]);

  useEffect(() => {
    setDraft(null);
    setSaved(null);
    setNotice('');
    setError('');
    load();
  }, [load]);

  useEffect(() => EventsOn('harness:synced', () => load()), [load]);

  const summarize = (res: harness.FileStatus[] | null) => {
    const list = res || [];
    const count = (a: string) => list.filter((r) => r.action === a).length;
    const failed = list.filter((r) => r.action === 'failed');
    setNotice(`${h.result(count('written') + count('removed'), count('skipped'), failed.length)}. ${h.reloadHint}`);
    if (failed.length) setError(failed.map((f) => `${f.path}: ${f.error}`).join('\n'));
  };

  const run = async (action: () => Promise<harness.FileStatus[] | null | void>, report = true) => {
    setBusy(true);
    setError('');
    setNotice('');
    try {
      const res = await action();
      if (report && Array.isArray(res)) summarize(res);
      await load();
    } catch (err) {
      setError(errorText(err, t));
    } finally {
      setBusy(false);
    }
  };

  const dirty = !!draft && !sameSettings(draft, saved);
  const installed = !!saved?.enabled;

  const save = () =>
    draft &&
    run(async () => {
      const st = await HarnessSaveSettings(project.id, harness.Settings.createFrom(draft));
      setSaved(st.settings);
      setDraft(st.settings);
      setNotice(h.saved);
    }, false);

  const uninstall = async () => {
    if (await confirm({ title: h.uninstallConfirm, message: h.uninstallMsg, confirmLabel: h.uninstall, tone: 'danger' })) {
      run(() => HarnessUninstall(project.id, false));
    }
  };

  const forceSync = async () => {
    if (await confirm({ title: h.forceConfirm, message: h.forceMsg, confirmLabel: h.forceSync, tone: 'danger' })) {
      run(() => HarnessSync(project.id, true));
    }
  };

  const openPreview = async (path: string) => {
    try {
      setPreview({ path, content: await HarnessPreview(project.id, path) });
    } catch (err) {
      setError(errorText(err, t));
    }
  };

  const set = <K extends keyof Draft>(key: K, value: Draft[K]) => setDraft((d) => (d ? { ...d, [key]: value } : d));
  const setTarget = (key: keyof harness.Targets, v: boolean) =>
    setDraft((d) => (d ? { ...d, targets: { ...d.targets, [key]: v } as harness.Targets } : d));
  const setMethod = (key: keyof harness.Methodology, v: boolean) =>
    setDraft((d) => (d ? { ...d, methodology: { ...d.methodology, [key]: v } as harness.Methodology } : d));
  const setRole = (id: RoleId, patch: Partial<harness.RoleConfig>) =>
    setDraft((d) => (d ? { ...d, agents: { ...d.agents, [id]: { ...d.agents[id], ...patch } } as harness.AgentRoles } : d));

  const sortedFiles = useMemo(
    () => [...files].sort((a, b) => (a.level === b.level ? a.path.localeCompare(b.path) : a.level === 'repo' ? 1 : -1)),
    [files]
  );

  if (!draft) {
    return error ? <InlineError message={error} /> : null;
  }

  return (
    <div className="border border-border-subtle p-4 space-y-4">
      <div className="flex flex-wrap items-center gap-2">
        <SectionLabel>{h.title}</SectionLabel>
        <StatusPill tone={installed ? 'ok' : 'neutral'}>{installed ? h.installed : h.notInstalled}</StatusPill>
        <div className="ml-auto flex flex-wrap gap-2">
          {!installed && (
            <Button size="sm" variant="primary" disabled={busy || roots.length === 0} onClick={() => run(() => HarnessInstall(project.id))}>
              {h.install}
            </Button>
          )}
          {installed && (
            <>
              <Button size="sm" disabled={busy} onClick={() => run(() => HarnessSync(project.id, false))}>
                {h.sync}
              </Button>
              <Button size="sm" variant="ghost" disabled={busy} onClick={forceSync}>
                {h.forceSync}
              </Button>
              <Button size="sm" variant="danger" disabled={busy} onClick={uninstall}>
                {h.uninstall}
              </Button>
            </>
          )}
        </div>
      </div>
      <p className="text-[11px] font-mono text-fg-subtle leading-snug">{h.desc}</p>

      <div className="grid gap-4 lg:grid-cols-3 [&>div]:min-w-0 [overflow-wrap:anywhere]">
        <div className="space-y-2">
          <SectionLabel>{h.behaviour}</SectionLabel>
          <Checkbox checked={draft.autoSync} onChange={(v) => set('autoSync', v)} label={h.autoSync} hint={h.autoSyncHint} />
          <Checkbox checked={draft.embedMustRules} onChange={(v) => set('embedMustRules', v)} label={h.embedMust} hint={h.embedMustHint} />
          <Checkbox checked={draft.localOnly} onChange={(v) => set('localOnly', v)} label={h.localOnly} hint={h.localOnlyHint} />
        </div>
        <div className="space-y-2">
          <SectionLabel>{h.targets}</SectionLabel>
          <Checkbox checked={draft.targets.copilotInstructions} onChange={(v) => setTarget('copilotInstructions', v)} label={h.tCopilot} hint={h.tCopilotHint} />
          <Checkbox checked={draft.targets.agentsMd} onChange={(v) => setTarget('agentsMd', v)} label={h.tAgents} hint={h.tAgentsHint} />
          <Checkbox checked={draft.targets.repoInstructions} onChange={(v) => setTarget('repoInstructions', v)} label={h.tRepo} hint={h.tRepoHint} />
          <Checkbox checked={draft.targets.agents} onChange={(v) => setTarget('agents', v)} label={h.tRoles} hint={h.tRolesHint} />
          <Checkbox checked={draft.targets.copilotHook} onChange={(v) => setTarget('copilotHook', v)} label={h.tCopilotHook} hint={h.tCopilotHookHint} />
        </div>
        <div className="space-y-2">
          <SectionLabel>{h.methodology}</SectionLabel>
          <Checkbox checked={draft.methodology.odd} onChange={(v) => setMethod('odd', v)} label={h.mOdd} hint={h.mOddHint} />
          <Checkbox checked={draft.methodology.testFirst} onChange={(v) => setMethod('testFirst', v)} label={h.mTest} hint={h.mTestHint} />
          <Checkbox checked={draft.methodology.memory} onChange={(v) => setMethod('memory', v)} label={h.mMemory} hint={h.mMemoryHint} />
          <Checkbox checked={draft.methodology.closeReport} onChange={(v) => setMethod('closeReport', v)} label={h.mClose} hint={h.mCloseHint} />
        </div>
      </div>

      {draft.targets.agents && (
        <div className="space-y-2">
          <SectionLabel>{h.roles}</SectionLabel>
          <p className="text-[10px] font-mono text-fg-subtle leading-snug">{h.rolesHint}</p>
          <datalist id="dbridge-model-suggestions">
            {modelSuggestions.map((m) => (
              <option key={m} value={m} />
            ))}
          </datalist>
          <table className="w-full text-xs font-mono">
            <thead>
              <tr className="text-left text-fg-subtle border-b border-border-subtle">
                <th className="py-1.5 pr-2 font-normal">{h.role}</th>
                <th className="py-1.5 pr-2 font-normal">{h.enabled}</th>
                <th className="py-1.5 font-normal">{h.models}</th>
              </tr>
            </thead>
            <tbody>
              {roleIds.map((id) => {
                const role = draft.agents[id];
                return (
                  <tr key={id} className="border-b border-border-subtle last:border-b-0 align-top">
                    <td className="py-2 pr-2 min-w-[9rem]">
                      <span className="text-fg font-bold">{h.roleNames[id]}</span>
                      <span className="block text-[10px] text-fg-subtle leading-snug">{h.roleHints[id]}</span>
                    </td>
                    <td className="py-2 pr-2">
                      <input
                        type="checkbox"
                        aria-label={`${h.enabled}: ${h.roleNames[id]}`}
                        checked={role.enabled}
                        onChange={(e) => setRole(id, { enabled: e.target.checked })}
                        className="mt-1 accent-accent cursor-pointer"
                      />
                    </td>
                    <td className="py-2 w-full space-y-1.5">
                      <input
                        className={inputClass}
                        list="dbridge-model-suggestions"
                        aria-label={`${h.models}: ${h.roleNames[id]}`}
                        disabled={!role.enabled}
                        placeholder={h.modelPlaceholder}
                        value={(role.models || []).join(',')}
                        onChange={(e) => setRole(id, { models: e.target.value === '' ? [] : e.target.value.split(',') })}
                      />
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="text-[10px] text-fg-subtle">{h.effort}</span>
                        <Segmented
                          size="sm"
                          items={efforts.map((e) => ({ id: e, label: e || h.effortInherit }))}
                          value={(efforts as readonly string[]).includes(role.effort) ? (role.effort as (typeof efforts)[number]) : ''}
                          onChange={(e) => role.enabled && setRole(id, { effort: e })}
                        />
                      </div>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}

      <label className="block space-y-1">
        <SectionLabel>{h.exemption}</SectionLabel>
        <textarea className={textareaClass} rows={2} value={draft.exemption} onChange={(e) => set('exemption', e.target.value)} />
        <span className="block text-[10px] text-fg-subtle font-mono leading-snug">{h.exemptionHint}</span>
      </label>

      <div className="flex justify-end">
        <Button size="sm" variant="primary" disabled={busy || !dirty} onClick={save}>
          {h.saveSettings}
        </Button>
      </div>

      <InlineNotice message={notice} />
      <InlineError message={error} />

      <div className="space-y-2">
        <SectionLabel>{h.files}</SectionLabel>
        {sortedFiles.length === 0 ? (
          <p className="text-xs font-mono text-fg-subtle">{h.noFiles}</p>
        ) : (
          <table className="w-full text-xs font-mono">
            <thead>
              <tr className="text-left text-fg-subtle border-b border-border-subtle">
                <th className="py-1.5 pr-2 font-normal">{h.level}</th>
                <th className="py-1.5 pr-2 font-normal">{h.file}</th>
                <th className="py-1.5 pr-2 font-normal">{h.status}</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {sortedFiles.map((f) => (
                <tr key={f.path} className="border-b border-border-subtle last:border-b-0">
                  <td className="py-1.5 pr-2 text-fg-muted whitespace-nowrap">{h.levels[f.level] || f.level}</td>
                  <td className="py-1.5 pr-2 text-fg break-all" title={f.path}>
                    {relativeTo(roots, f.path)}
                  </td>
                  <td className="py-1.5 pr-2 whitespace-nowrap">
                    <StatusPill tone={statusTone[f.status] || 'neutral'} title={f.error || undefined}>
                      {h.statuses[f.status] || f.status}
                    </StatusPill>
                  </td>
                  <td className="py-1.5 text-right">
                    {f.status !== 'stale' && (
                      <Button size="sm" variant="ghost" onClick={() => openPreview(f.path)}>
                        {h.preview}
                      </Button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      {preview && (
        <Modal title={relativeTo(roots, preview.path)} size="xl" onClose={() => setPreview(null)}>
          <pre className="whitespace-pre-wrap break-words text-[11px] leading-relaxed text-fg">{preview.content}</pre>
        </Modal>
      )}
      {dialog}
    </div>
  );
};
