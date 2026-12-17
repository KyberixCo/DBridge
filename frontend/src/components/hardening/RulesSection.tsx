import React, { useCallback, useEffect, useState } from 'react';
import { Plus, Pencil, Trash2 } from '../../icons';
import { hardening } from '../../../wailsjs/go/models';
import { HardeningListRules, HardeningSetRuleEnabled, HardeningDeleteRule } from '../../../wailsjs/go/main/App';
import { BracketBadge } from '../atoms/BracketBadge';
import { TacticalButton } from '../atoms/TacticalButton';
import { useI18n } from '../../i18n/LanguageContext';
import { InlineError, errorMessage, inputClass } from '../memory/ui';
import { RuleModal } from './RuleModal';
import { useConfirm } from '../ui/ConfirmDialog';
import { Select } from '../ui/Select';

export const SeverityBadge: React.FC<{ severity: string }> = ({ severity }) => (
  <BracketBadge
    label={severity.toUpperCase()}
    variant={severity === 'must' ? 'danger' : severity === 'should' ? 'amber' : 'cyan'}
  />
);

interface Props {
  workspaces: hardening.Workspace[];
  reloadKey: number;
  /** Show only the rules of this project (project page). */
  fixedWorkspaceId?: string;
}

export const RulesSection: React.FC<Props> = ({ workspaces, reloadKey, fixedWorkspaceId }) => {
  const { t } = useI18n();
  const [scope, setScope] = useState(fixedWorkspaceId ? 'workspace' : '');
  const [workspaceId, setWorkspaceId] = useState(fixedWorkspaceId || '');
  const [query, setQuery] = useState('');
  const [includeDisabled, setIncludeDisabled] = useState(true);
  const [rules, setRules] = useState<hardening.Rule[]>([]);
  const [error, setError] = useState('');
  const [modal, setModal] = useState<{ rule: hardening.Rule | null } | null>(null);
  const { confirm, dialog } = useConfirm();

  const load = useCallback(async () => {
    try {
      const res = await HardeningListRules(
        hardening.RuleFilter.createFrom({ scope, workspaceId, path: '', query: query.trim(), includeDisabled })
      );
      setRules(res || []);
      setError('');
    } catch (e) {
      setError(errorMessage(e));
    }
  }, [scope, workspaceId, query, includeDisabled]);

  useEffect(() => {
    const h = setTimeout(load, 200);
    return () => clearTimeout(h);
  }, [load, reloadKey]);

  const wsName = (id: string) => workspaces.find((w) => w.id === id)?.name || id;
  const source = (r: hardening.Rule) =>
    r.scope === 'workspace' ? `workspace:${wsName(r.workspaceId)}` : r.scope === 'path' ? `path:${r.path}` : 'global';

  const toggle = async (r: hardening.Rule) => {
    try {
      await HardeningSetRuleEnabled(r.id, !r.enabled);
      await load();
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  const remove = async (r: hardening.Rule) => {
    const ok = await confirm({ title: t.hardening.deleteBtn, message: `${t.hardening.deleteRuleConfirm}\n\n${r.title}`, confirmLabel: t.hardening.deleteBtn, tone: 'danger' });
    if (!ok) return;
    try {
      await HardeningDeleteRule(r.id);
      await load();
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  return (
    <section className="space-y-3">
      <div className="flex items-center justify-between">
        <span className="eyebrow text-xs">{t.hardening.rules}</span>
        <TacticalButton size="sm" icon={<Plus className="w-3.5 h-3.5" />} onClick={() => setModal({ rule: null })}>
          {t.hardening.newRule}
        </TacticalButton>
      </div>
      <div className="flex flex-wrap items-center gap-2">
        {!fixedWorkspaceId && (
          <>
            <Select
              value={scope}
              onChange={setScope}
              options={[
                { value: '', label: t.hardening.filterScope },
                { value: 'global', label: t.hardening.scopeGlobal },
                { value: 'workspace', label: t.hardening.scopeWorkspace },
                { value: 'path', label: t.hardening.scopePath },
              ]}
            />
            <Select
              value={workspaceId}
              onChange={setWorkspaceId}
              options={[
                { value: '', label: t.hardening.filterWorkspace },
                ...workspaces.map((w) => ({ value: w.id, label: w.name })),
              ]}
            />
          </>
        )}
        <input
          className={`${inputClass} !w-64`}
          placeholder={t.hardening.filterQuery}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
        <label className="flex items-center gap-1.5 text-[11px] font-mono text-fg-muted cursor-pointer">
          <input type="checkbox" checked={includeDisabled} onChange={(e) => setIncludeDisabled(e.target.checked)} />
          {t.hardening.filterDisabled}
        </label>
      </div>
      <InlineError message={error} />
      <div className="border border-border overflow-x-auto">
        <table className="w-full text-xs font-mono">
          <thead className="bg-bg text-[10px] text-fg-muted uppercase tracking-wider">
            <tr className="border-b border-border">
              <th className="text-left px-3 py-2">{t.hardening.colSeverity}</th>
              <th className="text-left px-3 py-2">{t.hardening.colTitle}</th>
              <th className="text-left px-3 py-2">{t.hardening.colScope}</th>
              <th className="text-left px-3 py-2">{t.hardening.colCategory}</th>
              <th className="text-left px-3 py-2">{t.hardening.colKey}</th>
              <th className="text-left px-3 py-2">{t.hardening.colPriority}</th>
              <th className="text-left px-3 py-2">{t.hardening.colEnabled}</th>
              <th className="px-3 py-2" />
            </tr>
          </thead>
          <tbody>
            {rules.map((r) => (
              <tr key={r.id} className={`border-b border-border-subtle hover:bg-surface-3 ${r.enabled ? '' : 'opacity-50'}`}>
                <td className="px-3 py-2 whitespace-nowrap"><SeverityBadge severity={r.severity} /></td>
                <td className="px-3 py-2 text-fg">
                  {r.title}
                  <span className="block text-[10px] text-fg-muted">{r.check ? t.hardening.ruleCheckEnforced : t.hardening.ruleCheckPromptOnly}</span>
                </td>
                <td className="px-3 py-2 text-fg-muted break-all">{source(r)}</td>
                <td className="px-3 py-2 text-fg-muted">{r.category || '—'}</td>
                <td className="px-3 py-2 text-fg-muted">{r.key || '—'}</td>
                <td className="px-3 py-2 text-fg-muted">{r.priority}</td>
                <td className="px-3 py-2">
                  <input type="checkbox" checked={r.enabled} onChange={() => toggle(r)} className="cursor-pointer" />
                </td>
                <td className="px-3 py-2 whitespace-nowrap text-right">
                  <button title={t.hardening.editBtn} onClick={() => setModal({ rule: r })} className="text-fg-muted hover:text-accent cursor-pointer mr-2">
                    <Pencil className="w-3.5 h-3.5" />
                  </button>
                  <button title={t.hardening.deleteBtn} onClick={() => remove(r)} className="text-fg-muted hover:text-danger-soft cursor-pointer">
                    <Trash2 className="w-3.5 h-3.5" />
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {rules.length === 0 && <p className="p-4 text-xs font-mono text-fg-muted">{t.hardening.noRules}</p>}
      </div>
      {modal && <RuleModal initial={modal.rule} workspaces={workspaces} defaultWorkspaceId={fixedWorkspaceId} onClose={() => setModal(null)} onSaved={load} />}
      {dialog}
    </section>
  );
};
