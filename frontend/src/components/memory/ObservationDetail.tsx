import React, { useCallback, useEffect, useState } from 'react';
import { X, ArrowUpFromLine, Pin, PinOff, Pencil, Trash2, RotateCcw, Flame } from 'lucide-react';
import { memory } from '../../../wailsjs/go/models';
import { MemoryPromote } from '../../../wailsjs/go/main/App';
import { MemoryApi } from './api';
import { BracketBadge } from '../atoms/BracketBadge';
import { TacticalButton } from '../atoms/TacticalButton';
import { useI18n } from '../../i18n/LanguageContext';
import { InlineError, errorMessage, formatDate } from './ui';
import { useConfirm } from '../ui/ConfirmDialog';

interface Props {
  api: MemoryApi;
  id: number;
  onClose: () => void;
  onEdit: (obs: memory.Observation) => void;
  onChanged: () => void;
  refreshKey: number;
}

export const ObservationDetail: React.FC<Props> = ({ api, id, onClose, onEdit, onChanged, refreshKey }) => {
  const { t } = useI18n();
  const [detail, setDetail] = useState<memory.ObservationDetail | null>(null);
  const [error, setError] = useState('');
  const { confirm, dialog } = useConfirm();

  const load = useCallback(async () => {
    try {
      setDetail(await api.get(id));
      setError('');
    } catch (err) {
      setError(errorMessage(err));
    }
  }, [api.key, id]);

  useEffect(() => {
    load();
  }, [load, refreshKey]);

  const run = async (fn: () => Promise<void>, closeAfter = false) => {
    try {
      await fn();
      onChanged();
      if (closeAfter) onClose();
      else await load();
    } catch (err) {
      setError(errorMessage(err));
    }
  };

  const obs = detail?.observation;
  const isDeleted = !!obs?.deletedAt;

  return (
    <div className="w-[28rem] shrink-0 border-l border-[#2e2e2e] bg-[#0c0c0c] flex flex-col min-h-0">
      <div className="flex items-center justify-between px-4 py-2.5 border-b border-[#2e2e2e] bg-[#050505]">
        <span className="eyebrow text-xs font-black">{t.memory.detailTitle} #{id}</span>
        <button onClick={onClose} className="text-[#a7a49c] hover:text-white cursor-pointer">
          <X className="w-4 h-4" />
        </button>
      </div>
      <div className="flex-1 overflow-y-auto p-4 space-y-4 font-mono text-xs">
        <InlineError message={error} />
        {obs && (
          <>
            <div className="space-y-2">
              <div className="flex flex-wrap gap-1.5">
                <BracketBadge label={obs.type} variant="cyan" />
                <BracketBadge label={obs.scope} variant="dim" />
                {obs.pinned && <BracketBadge label={t.memory.pinned} variant="acid" />}
                {isDeleted && <BracketBadge label={t.memory.deleted} variant="danger" />}
              </div>
              <h3 className="text-sm font-black text-[#f2efe6] break-words">{obs.title}</h3>
              {obs.topicKey && <div className="text-[#a7a49c]">{obs.topicKey}</div>}
              <div className="grid grid-cols-2 gap-1 text-[10px] text-[#a7a49c]">
                <span>{t.memory.version}: {obs.revisionCount}</span>
                <span>{t.memory.duplicates}: {obs.duplicateCount}</span>
                <span>{t.memory.created}: {formatDate(obs.createdAt)}</span>
                <span>{t.memory.colUpdated}: {formatDate(obs.updatedAt)}</span>
                <span>{t.memory.lastSeen}: {formatDate(obs.lastSeenAt)}</span>
                {obs.sessionId && <span className="truncate">{t.memory.session}: {obs.sessionId}</span>}
              </div>
            </div>

            <div className="flex flex-wrap gap-2">
              {!isDeleted && (
                <TacticalButton size="sm" variant="ghost" icon={<Pencil className="w-3 h-3" />} onClick={() => onEdit(obs)}>
                  {t.memory.edit}
                </TacticalButton>
              )}
              {!isDeleted && (
                <TacticalButton
                  size="sm"
                  variant="ghost"
                  icon={obs.pinned ? <PinOff className="w-3 h-3" /> : <Pin className="w-3 h-3" />}
                  onClick={() => run(() => api.setPinned(obs.id, !obs.pinned))}
                >
                  {obs.pinned ? t.memory.unpin : t.memory.pin}
                </TacticalButton>
              )}
              {!isDeleted && api.promote && (
                <TacticalButton
                  size="sm"
                  variant="ghost"
                  icon={<ArrowUpFromLine className="w-3 h-3" />}
                  onClick={async () => {
                    const toProject = api.promote!.target === 'project';
                    if (
                      await confirm({
                        title: toProject ? t.shell.ctx.memory.promoteProject : t.shell.ctx.memory.promoteGlobal,
                        message: toProject ? t.shell.ctx.memory.promoteConfirmProject : t.shell.ctx.memory.promoteConfirmGlobal,
                        confirmLabel: toProject ? t.shell.ctx.memory.promoteProject : t.shell.ctx.memory.promoteGlobal,
                      })
                    ) {
                      run(() => MemoryPromote(api.promote!.ref, obs.id).then(() => undefined), true);
                    }
                  }}
                >
                  {api.promote.target === 'project' ? t.shell.ctx.memory.promoteProject : t.shell.ctx.memory.promoteGlobal}
                </TacticalButton>
              )}
              {isDeleted ? (
                <TacticalButton size="sm" variant="ghost" icon={<RotateCcw className="w-3 h-3" />} onClick={() => run(() => api.restore(obs.id))}>
                  {t.memory.restore}
                </TacticalButton>
              ) : (
                <TacticalButton
                  size="sm"
                  variant="ghost"
                  icon={<Trash2 className="w-3 h-3" />}
                  onClick={async () => {
                    if (await confirm({ title: t.memory.softDelete, message: t.memory.softDeleteConfirm, confirmLabel: t.memory.softDelete })) {
                      run(() => api.remove(obs.id, false));
                    }
                  }}
                >
                  {t.memory.softDelete}
                </TacticalButton>
              )}
              <TacticalButton
                size="sm"
                variant="crimson"
                icon={<Flame className="w-3 h-3" />}
                onClick={async () => {
                  if (await confirm({ title: t.memory.hardDelete, message: t.memory.hardDeleteConfirm, confirmLabel: t.memory.hardDelete, tone: 'danger' })) {
                    run(() => api.remove(obs.id, true), true);
                  }
                }}
              >
                {t.memory.hardDelete}
              </TacticalButton>
            </div>

            <div className="space-y-1">
              <span className="eyebrow text-[10px]">{t.memory.detailContent}</span>
              <pre className="whitespace-pre-wrap break-words bg-[#050505] border border-[#2e2e2e] p-3 text-[#f2efe6] select-text">
                {obs.content}
              </pre>
            </div>

            <div className="space-y-1.5">
              <span className="eyebrow text-[10px]">{t.memory.detailVersions}</span>
              {(detail?.versions || []).length === 0 && <p className="text-[#a7a49c]">{t.memory.noVersions}</p>}
              {(detail?.versions || []).map((v) => (
                <details key={v.version} className="border border-[#2e2e2e] bg-[#080808]">
                  <summary className="px-2 py-1.5 cursor-pointer text-[#f2efe6]">
                    <span className="number-tag mr-2">v{v.version}</span>
                    {v.title}
                    <span className="text-[#a7a49c]"> · {formatDate(v.createdAt)}</span>
                  </summary>
                  <pre className="whitespace-pre-wrap break-words p-2 text-[#a7a49c] select-text">{v.content}</pre>
                </details>
              ))}
            </div>

            <div className="space-y-1.5">
              <span className="eyebrow text-[10px]">{t.memory.detailRelations}</span>
              {(detail?.relations || []).length === 0 && <p className="text-[#a7a49c]">{t.memory.noRelations}</p>}
              {(detail?.relations || []).map((r) => (
                <div key={r.id} className="p-2 border border-[#2e2e2e] bg-[#080808] space-y-1">
                  <div className="flex items-center gap-1.5 flex-wrap">
                    <BracketBadge label={r.relation || '—'} variant="purple" />
                    <BracketBadge label={r.status} variant={r.status === 'pending' ? 'amber' : 'mint'} />
                  </div>
                  <div className="text-[#f2efe6]">
                    #{r.sourceId} {r.sourceTitle} → #{r.targetId} {r.targetTitle}
                  </div>
                  {r.reasoning && <div className="text-[#a7a49c]">{r.reasoning}</div>}
                </div>
              ))}
            </div>
          </>
        )}
      </div>
      {dialog}
    </div>
  );
};
