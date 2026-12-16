import React, { useState } from 'react';
import { Check, X } from 'lucide-react';
import { memory } from '../../../wailsjs/go/models';
import { MemoryApproveProposal, MemoryRejectProposal } from '../../../wailsjs/go/main/App';
import { useI18n } from '../../i18n/LanguageContext';
import { Button } from '../ui/Button';
import { useConfirm } from '../ui/ConfirmDialog';
import { BracketBadge } from '../atoms/BracketBadge';
import { InlineError, errorMessage, formatDate } from './ui';

/** Operator inbox for observations agents proposed to the global layer. */
export const ProposalsView: React.FC<{ items: memory.Observation[]; loadError: string; onChanged: () => void }> = ({ items, loadError, onChanged }) => {
  const { t } = useI18n();
  const [error, setError] = useState('');
  const { confirm, dialog } = useConfirm();

  const act = async (fn: () => Promise<unknown>) => {
    try {
      await fn();
      setError('');
      onChanged();
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  const reject = async (o: memory.Observation) => {
    const ok = await confirm({
      title: t.shell.ctx.memory.rejectTitle,
      message: `${t.shell.ctx.memory.rejectConfirm}\n\n${o.title}`,
      confirmLabel: t.shell.ctx.memory.reject,
      tone: 'danger',
    });
    if (ok) act(() => MemoryRejectProposal(o.id));
  };

  return (
    <div className="flex-1 overflow-y-auto p-5 space-y-3">
      <p className="text-xs font-mono text-[#a7a49c] max-w-2xl leading-relaxed">{t.shell.ctx.memory.proposalsDesc}</p>
      <InlineError message={error || loadError} />
      {items.length === 0 && !error && !loadError && <p className="text-xs font-mono text-[#706e68]">{t.shell.ctx.memory.noProposals}</p>}
      {items.map((o) => (
        <div key={o.id} className="border border-[#1f1f1f] p-3 space-y-2">
          <div className="flex items-start justify-between gap-3">
            <div className="min-w-0 space-y-1">
              <div className="flex items-center gap-2 flex-wrap">
                <BracketBadge label={o.type} variant="cyan" />
                <span className="text-xs font-mono font-bold text-[#f2efe6] break-words">{o.title}</span>
              </div>
              {o.topicKey && <div className="text-[10px] font-mono text-[#706e68]">{o.topicKey}</div>}
              <div className="text-[10px] font-mono text-[#5a5a5a]">{formatDate(o.createdAt)}</div>
            </div>
            <div className="flex gap-2 shrink-0">
              <Button size="sm" variant="primary" icon={<Check className="w-3 h-3" />} onClick={() => act(() => MemoryApproveProposal(o.id))}>
                {t.shell.ctx.memory.approve}
              </Button>
              <Button size="sm" variant="danger" icon={<X className="w-3 h-3" />} onClick={() => reject(o)}>
                {t.shell.ctx.memory.reject}
              </Button>
            </div>
          </div>
          <pre className="whitespace-pre-wrap break-words bg-[#050505] border border-[#1f1f1f] p-2 text-[11px] text-[#d6d3ca] font-mono select-text max-h-48 overflow-y-auto">
            {o.content}
          </pre>
        </div>
      ))}
      {dialog}
    </div>
  );
};
