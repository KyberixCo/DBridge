import React, { useState } from 'react';
import { memory } from '../../../wailsjs/go/models';
import { MemoryApi } from './api';
import { TacticalButton } from '../atoms/TacticalButton';
import { useI18n } from '../../i18n/LanguageContext';
import { Field, InlineError, InlineNotice, Modal, errorMessage, inputClass } from './ui';
import { Select } from '../ui/Select';

export const MEMORY_TYPES = ['decision', 'architecture', 'bugfix', 'pattern', 'config', 'discovery', 'learning'];

interface Props {
  api: MemoryApi;
  editing: memory.Observation | null;
  onClose: () => void;
  onSaved: (obs: memory.Observation) => void;
}

export const ObservationForm: React.FC<Props> = ({ api, editing, onClose, onSaved }) => {
  const { t } = useI18n();
  const [type, setType] = useState(editing?.type || 'decision');
  const [title, setTitle] = useState(editing?.title || '');
  const [topicKey, setTopicKey] = useState(editing?.topicKey || '');
  const [scope, setScope] = useState(editing?.scope || 'project');
  const [content, setContent] = useState(editing?.content || '');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [result, setResult] = useState<memory.SaveResult | null>(null);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError('');
    try {
      if (editing) {
        const obs = await api.update(
          editing.id,
          memory.UpdateInput.createFrom({ title, content, type, topicKey })
        );
        onSaved(obs);
        onClose();
      } else {
        const res = await api.save(
          memory.SaveInput.createFrom({ sessionId: '', type, title, content, scope, topicKey })
        );
        setResult(res);
        onSaved(res.observation);
      }
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  const actionLabel = (a: string) =>
    a === 'updated'
      ? t.memory.saveResultUpdated
      : a === 'deduplicated'
        ? t.memory.saveResultDeduplicated
        : t.memory.saveResultCreated;

  return (
    <Modal title={editing ? t.memory.formEditTitle : t.memory.formNewTitle} onClose={onClose} wide>
      {result ? (
        <div className="space-y-3">
          <InlineNotice message={actionLabel(result.action)} />
          {result.candidateStatus === 'incomplete' && (
            <div className="text-warn">{t.memory.candidatesIncomplete}</div>
          )}
          {(result.candidates || []).length > 0 && (
            <div className="space-y-1.5">
              <span className="eyebrow text-[10px]">{t.memory.candidatesTitle}</span>
              {result.candidates.map((c) => (
                <div key={c.relationId} className="p-2 border border-border bg-surface-1">
                  <span className="number-tag mr-2">#{c.observationId}</span>
                  <span className="text-fg">{c.title}</span>
                  <span className="text-fg-muted"> · {c.type}{c.topicKey ? ` · ${c.topicKey}` : ''}</span>
                </div>
              ))}
            </div>
          )}
          <div className="flex justify-end">
            <TacticalButton size="sm" variant="ghost" onClick={onClose}>
              {t.memory.closeBtn}
            </TacticalButton>
          </div>
        </div>
      ) : (
        <form onSubmit={submit} className="space-y-3">
          <div className="grid grid-cols-2 gap-3">
            <Field label={t.memory.fieldType}>
              <Select
                value={type}
                onChange={setType}
                className="w-full"
                options={MEMORY_TYPES.map((x) => ({ value: x, label: x }))}
              />
            </Field>
            {!editing && api.showScope && (
              <Field label={t.memory.fieldScope}>
                <Select
                  value={scope}
                  onChange={setScope}
                  className="w-full"
                  options={[
                    { value: 'project', label: t.memory.scopeProject },
                    { value: 'personal', label: t.memory.scopePersonal },
                  ]}
                />
              </Field>
            )}
          </div>
          <Field label={t.memory.fieldTitle}>
            <input className={inputClass} value={title} onChange={(e) => setTitle(e.target.value)} required />
          </Field>
          <Field label={t.memory.fieldTopicKey}>
            <input className={inputClass} value={topicKey} onChange={(e) => setTopicKey(e.target.value)} />
          </Field>
          <Field label={t.memory.fieldContent}>
            <textarea
              className={`${inputClass} h-48 resize-y`}
              value={content}
              onChange={(e) => setContent(e.target.value)}
              required
            />
          </Field>
          <InlineError message={error} />
          <div className="flex justify-end gap-2">
            <TacticalButton type="button" size="sm" variant="ghost" onClick={onClose}>
              {t.memory.cancelBtn}
            </TacticalButton>
            <TacticalButton type="submit" size="sm" disabled={busy}>
              {busy ? t.memory.savingBtn : t.memory.saveBtn}
            </TacticalButton>
          </div>
        </form>
      )}
    </Modal>
  );
};
