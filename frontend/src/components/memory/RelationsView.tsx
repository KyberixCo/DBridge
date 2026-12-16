import React, { useCallback, useEffect, useState } from 'react';
import { memory } from '../../../wailsjs/go/models';
import { MemoryRelations, MemoryJudge } from '../../../wailsjs/go/main/App';
import { BracketBadge } from '../atoms/BracketBadge';
import { TacticalButton } from '../atoms/TacticalButton';
import { useI18n } from '../../i18n/LanguageContext';
import { Field, InlineError, Modal, SubTab, errorMessage, inputClass } from './ui';
import { Select } from '../ui/Select';

const RELATIONS = ['related', 'compatible', 'scoped', 'conflicts_with', 'supersedes', 'not_conflict'];

interface Props {
  projectRoot: string;
  onChanged: () => void;
}

export const RelationsView: React.FC<Props> = ({ projectRoot, onChanged }) => {
  const { t } = useI18n();
  const [status, setStatus] = useState<'pending' | ''>('pending');
  const [items, setItems] = useState<memory.Relation[]>([]);
  const [error, setError] = useState('');
  const [judging, setJudging] = useState<memory.Relation | null>(null);
  const [relation, setRelation] = useState(RELATIONS[0]);
  const [reasoning, setReasoning] = useState('');
  const [modalError, setModalError] = useState('');
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    try {
      setItems((await MemoryRelations(projectRoot, status, 200)) || []);
      setError('');
    } catch (e) {
      setError(errorMessage(e));
    }
  }, [projectRoot, status]);

  useEffect(() => {
    load();
  }, [load]);

  const openJudge = (r: memory.Relation) => {
    setJudging(r);
    setRelation(r.relation && RELATIONS.includes(r.relation) ? r.relation : RELATIONS[0]);
    setReasoning(r.reasoning || '');
    setModalError('');
  };

  const apply = async () => {
    if (!judging) return;
    setBusy(true);
    try {
      await MemoryJudge(projectRoot, judging.id, relation, reasoning);
      setJudging(null);
      await load();
      onChanged();
    } catch (e) {
      setModalError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="flex-1 flex flex-col min-h-0">
      <div className="p-3 border-b border-border flex gap-2">
        <SubTab active={status === 'pending'} onClick={() => setStatus('pending')}>{t.memory.relationsPending}</SubTab>
        <SubTab active={status === ''} onClick={() => setStatus('')}>{t.memory.relationsAll}</SubTab>
      </div>
      <div className="flex-1 overflow-y-auto">
        {error && <div className="p-3"><InlineError message={error} /></div>}
        <table className="w-full text-xs font-mono">
          <thead className="sticky top-0 bg-bg text-[10px] text-fg-muted uppercase tracking-wider">
            <tr className="border-b border-border">
              <th className="text-left px-3 py-2">{t.memory.colSource}</th>
              <th className="text-left px-3 py-2">{t.memory.colTarget}</th>
              <th className="text-left px-3 py-2">{t.memory.colRelation}</th>
              <th className="text-left px-3 py-2">{t.memory.colStatus}</th>
              <th className="px-3 py-2" />
            </tr>
          </thead>
          <tbody>
            {items.map((r) => (
              <tr key={r.id} className="border-b border-border-subtle align-top">
                <td className="px-3 py-2 text-fg">#{r.sourceId} {r.sourceTitle}</td>
                <td className="px-3 py-2 text-fg">#{r.targetId} {r.targetTitle}</td>
                <td className="px-3 py-2">
                  {r.relation ? <BracketBadge label={r.relation} variant="purple" /> : '—'}
                  {r.reasoning && <div className="text-fg-muted mt-1">{r.reasoning}</div>}
                </td>
                <td className="px-3 py-2">
                  <BracketBadge label={r.status} variant={r.status === 'pending' ? 'amber' : 'mint'} />
                </td>
                <td className="px-3 py-2 text-right">
                  <TacticalButton size="sm" variant="ghost" onClick={() => openJudge(r)}>{t.memory.judge}</TacticalButton>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {items.length === 0 && !error && <p className="p-4 text-xs font-mono text-fg-muted">{t.memory.relationsEmpty}</p>}
      </div>

      {judging && (
        <Modal title={t.memory.judge} onClose={() => setJudging(null)}>
          <div className="text-fg">
            #{judging.sourceId} {judging.sourceTitle} → #{judging.targetId} {judging.targetTitle}
          </div>
          <Field label={t.memory.judgeRelation}>
            <Select
              value={relation}
              onChange={setRelation}
              className="w-full"
              options={RELATIONS.map((x) => ({ value: x, label: x }))}
            />
          </Field>
          <Field label={t.memory.judgeReasoning}>
            <textarea className={`${inputClass} h-24 resize-y`} value={reasoning} onChange={(e) => setReasoning(e.target.value)} />
          </Field>
          <InlineError message={modalError} />
          <div className="flex justify-end gap-2">
            <TacticalButton size="sm" variant="ghost" onClick={() => setJudging(null)}>{t.memory.cancelBtn}</TacticalButton>
            <TacticalButton size="sm" disabled={busy} onClick={apply}>{t.memory.judgeApply}</TacticalButton>
          </div>
        </Modal>
      )}
    </div>
  );
};
