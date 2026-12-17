import React, { useState } from 'react';
import { FolderOpen } from '../../icons';
import { hardening } from '../../../wailsjs/go/models';
import { HardeningSaveRule, HardeningSelectFolder } from '../../../wailsjs/go/main/App';
import { TacticalButton } from '../atoms/TacticalButton';
import { useI18n } from '../../i18n/LanguageContext';
import { Field, InlineError, Modal, errorMessage, inputClass } from '../memory/ui';
import { Select } from '../ui/Select';
import { checkDraft, parseCheckDraft } from './ruleCheckDraft';

interface Props {
  initial: hardening.Rule | null;
  workspaces: hardening.Workspace[];
  /** Prefill a new rule as scoped to this project. */
  defaultWorkspaceId?: string;
  onClose: () => void;
  onSaved: () => void;
}

export const RuleModal: React.FC<Props> = ({ initial, workspaces, defaultWorkspaceId, onClose, onSaved }) => {
  const { t } = useI18n();
  const [scope, setScope] = useState(initial?.scope || (defaultWorkspaceId ? 'workspace' : 'global'));
  const [workspaceId, setWorkspaceId] = useState(initial?.workspaceId || defaultWorkspaceId || '');
  const [path, setPath] = useState(initial?.path || '');
  const [title, setTitle] = useState(initial?.title || '');
  const [key, setKey] = useState(initial?.key || '');
  const [category, setCategory] = useState(initial?.category || '');
  const [severity, setSeverity] = useState(initial?.severity || 'should');
  const [priority, setPriority] = useState(initial?.priority ?? 0);
  const [tags, setTags] = useState((initial?.tags || []).join(', '));
  const [enabled, setEnabled] = useState(initial ? initial.enabled : true);
  const [content, setContent] = useState(initial?.content || '');
  const [check, setCheck] = useState(() => checkDraft(initial?.check));
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const browse = async () => {
    try {
      const f = await HardeningSelectFolder();
      if (f) setPath(f);
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (scope === 'workspace' && !workspaceId) {
      setError(t.hardening.ruleSelectWorkspace);
      return;
    }
    const parsed = parseCheckDraft(check);
    if (parsed.invalidArgv) {
      setError(t.hardening.ruleCheckInvalidArgv);
      return;
    }
    setBusy(true);
    try {
      await HardeningSaveRule(
        hardening.Rule.createFrom({
          id: initial?.id || '',
          key: key.trim(),
          scope,
          workspaceId: scope === 'workspace' ? workspaceId : '',
          path: scope === 'path' ? path.trim() : '',
          title,
          content,
          category: category.trim(),
          severity,
          priority: Number(priority) || 0,
          enabled,
          tags: tags.split(',').map((x) => x.trim()).filter(Boolean),
          check: parsed.check,
        })
      );
      onSaved();
      onClose();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal title={initial ? t.hardening.editRule : t.hardening.newRule} onClose={onClose} wide>
      <form onSubmit={submit} className="space-y-3">
        <div className="grid grid-cols-2 gap-3">
          <Field label={t.hardening.ruleScope}>
            <Select
              value={scope}
              onChange={setScope}
              className="w-full"
              options={[
                { value: 'global', label: t.hardening.scopeGlobal },
                { value: 'workspace', label: t.hardening.scopeWorkspace },
                { value: 'path', label: t.hardening.scopePath },
              ]}
            />
          </Field>
          <Field label={t.hardening.ruleSeverity}>
            <Select
              value={severity}
              onChange={setSeverity}
              className="w-full"
              options={[
                { value: 'must', label: 'must' },
                { value: 'should', label: 'should' },
                { value: 'info', label: 'info' },
              ]}
            />
          </Field>
        </div>
        {scope === 'workspace' && (
          <Field label={t.hardening.ruleWorkspace}>
            <Select
              value={workspaceId}
              onChange={setWorkspaceId}
              className="w-full"
              placeholder={t.hardening.ruleSelectWorkspace}
              options={[
                { value: '', label: t.hardening.ruleSelectWorkspace },
                ...workspaces.map((w) => ({ value: w.id, label: w.name })),
              ]}
            />
          </Field>
        )}
        {scope === 'path' && (
          <Field label={t.hardening.rulePath}>
            <div className="flex gap-2">
              <input className={inputClass} value={path} onChange={(e) => setPath(e.target.value)} placeholder={t.hardening.previewPathPlaceholder} required />
              <TacticalButton type="button" size="sm" variant="ghost" icon={<FolderOpen className="w-3.5 h-3.5" />} onClick={browse}>
                {t.hardening.wsBrowse}
              </TacticalButton>
            </div>
          </Field>
        )}
        <Field label={t.hardening.ruleTitle}>
          <input className={inputClass} value={title} onChange={(e) => setTitle(e.target.value)} required />
        </Field>
        <div className="grid grid-cols-2 gap-3">
          <Field label={t.hardening.ruleKey}>
            <input className={inputClass} value={key} onChange={(e) => setKey(e.target.value)} />
          </Field>
          <Field label={t.hardening.ruleCategory}>
            <input className={inputClass} value={category} onChange={(e) => setCategory(e.target.value)} />
          </Field>
          <Field label={t.hardening.rulePriority}>
            <input type="number" className={inputClass} value={priority} onChange={(e) => setPriority(Number(e.target.value))} />
          </Field>
          <Field label={t.hardening.ruleTags}>
            <input className={inputClass} value={tags} onChange={(e) => setTags(e.target.value)} />
          </Field>
        </div>
        <label className="flex items-center gap-2 text-fg cursor-pointer">
          <input type="checkbox" checked={enabled} onChange={(e) => setEnabled(e.target.checked)} />
          {t.hardening.ruleEnabled}
        </label>
        <Field label={t.hardening.ruleContent}>
          <textarea className={`${inputClass} h-40 resize-y`} value={content} onChange={(e) => setContent(e.target.value)} required />
        </Field>
        <Field label={t.hardening.ruleCheckMode}>
          <Select
            value={check.kind}
            onChange={(kind) => setCheck({ kind, text: '' })}
            className="w-full"
            options={[
              { value: '', label: t.hardening.ruleCheckPromptOnly },
              { value: 'forbidden_path', label: t.hardening.ruleCheckPath },
              { value: 'forbidden_diff', label: t.hardening.ruleCheckDiff },
              { value: 'command', label: t.hardening.ruleCheckCommand },
            ]}
          />
        </Field>
        {check.kind !== '' && (
          <Field label={check.kind === 'command' ? t.hardening.ruleCheckArgv : check.kind === 'forbidden_diff' ? 'RE2' : t.hardening.ruleCheckGlob}>
            <input
              className={inputClass}
              value={check.text}
              onChange={(e) => setCheck({ ...check, text: e.target.value })}
              placeholder={check.kind === 'command' ? '["formatter","--check"]' : check.kind === 'forbidden_diff' ? 'DEBUG' : '**/generated/*.go'}
              required
            />
          </Field>
        )}
        {check.kind === 'command' && <p className="text-xs text-fg-muted">{t.hardening.ruleCheckApproval}</p>}
        <InlineError message={error} />
        <div className="flex justify-end gap-2">
          <TacticalButton type="button" size="sm" variant="ghost" onClick={onClose}>{t.hardening.cancelBtn}</TacticalButton>
          <TacticalButton type="submit" size="sm" disabled={busy}>
            {busy ? t.hardening.savingBtn : t.hardening.saveBtn}
          </TacticalButton>
        </div>
      </form>
    </Modal>
  );
};
