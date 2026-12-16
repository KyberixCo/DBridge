import React, { useState } from 'react';
import { Plus, Pencil, Trash2, X, FolderOpen } from 'lucide-react';
import { hardening } from '../../../wailsjs/go/models';
import { HardeningSaveWorkspace, HardeningDeleteWorkspace, HardeningSelectFolder } from '../../../wailsjs/go/main/App';
import { TacticalButton } from '../atoms/TacticalButton';
import { useI18n } from '../../i18n/LanguageContext';
import { Field, InlineError, Modal, errorMessage, inputClass } from '../memory/ui';
import { useConfirm } from '../ui/ConfirmDialog';

interface Props {
  workspaces: hardening.Workspace[];
  onChanged: () => void;
  onError: (msg: string) => void;
}

const WorkspaceModal: React.FC<{
  initial: hardening.Workspace | null;
  onClose: () => void;
  onSaved: () => void;
}> = ({ initial, onClose, onSaved }) => {
  const { t } = useI18n();
  const [name, setName] = useState(initial?.name || '');
  const [description, setDescription] = useState(initial?.description || '');
  const [roots, setRoots] = useState<string[]>(initial?.roots || []);
  const [newRoot, setNewRoot] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const addRoot = (r: string) => {
    const v = r.trim();
    if (v && !roots.includes(v)) setRoots([...roots, v]);
    setNewRoot('');
  };

  const browse = async () => {
    try {
      const f = await HardeningSelectFolder();
      if (f) addRoot(f);
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    try {
      const pending = newRoot.trim();
      const finalRoots = pending && !roots.includes(pending) ? [...roots, pending] : roots;
      await HardeningSaveWorkspace(
        hardening.Workspace.createFrom({
          id: initial?.id || '',
          name,
          description,
          roots: finalRoots,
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
    <Modal title={initial ? t.hardening.editWorkspace : t.hardening.newWorkspace} onClose={onClose}>
      <form onSubmit={submit} className="space-y-3">
        <Field label={t.hardening.wsName}>
          <input className={inputClass} value={name} onChange={(e) => setName(e.target.value)} required />
        </Field>
        <Field label={t.hardening.wsDescription}>
          <input className={inputClass} value={description} onChange={(e) => setDescription(e.target.value)} />
        </Field>
        <div className="space-y-1.5">
          <span className="text-[10px] text-[#a7a49c] font-black uppercase tracking-wider">{t.hardening.wsRoots}</span>
          {roots.map((r) => (
            <div key={r} className="flex items-center justify-between gap-2 px-2 py-1.5 bg-[#080808] border border-[#2e2e2e]">
              <span className="break-all text-[#f2efe6]">{r}</span>
              <button
                type="button"
                title={t.hardening.wsRemoveRoot}
                onClick={() => setRoots(roots.filter((x) => x !== r))}
                className="text-[#a7a49c] hover:text-[#f87171] cursor-pointer shrink-0"
              >
                <X className="w-3.5 h-3.5" />
              </button>
            </div>
          ))}
          <div className="flex gap-2">
            <input
              className={inputClass}
              value={newRoot}
              placeholder={t.hardening.wsRootPlaceholder}
              onChange={(e) => setNewRoot(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') {
                  e.preventDefault();
                  addRoot(newRoot);
                }
              }}
            />
            <TacticalButton type="button" size="sm" variant="ghost" onClick={() => addRoot(newRoot)}>
              {t.hardening.wsAddRoot}
            </TacticalButton>
            <TacticalButton type="button" size="sm" variant="ghost" icon={<FolderOpen className="w-3.5 h-3.5" />} onClick={browse}>
              {t.hardening.wsBrowse}
            </TacticalButton>
          </div>
        </div>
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

export const WorkspacesSection: React.FC<Props> = ({ workspaces, onChanged, onError }) => {
  const { t } = useI18n();
  const [modal, setModal] = useState<{ ws: hardening.Workspace | null } | null>(null);
  const { confirm, dialog } = useConfirm();

  const remove = async (ws: hardening.Workspace) => {
    const ok = await confirm({ title: t.hardening.deleteBtn, message: `${t.hardening.wsDeleteConfirm}\n\n${ws.name}`, confirmLabel: t.hardening.deleteBtn, tone: 'danger' });
    if (!ok) return;
    try {
      await HardeningDeleteWorkspace(ws.id);
      onChanged();
    } catch (e) {
      onError(errorMessage(e));
    }
  };

  return (
    <section className="space-y-3">
      <div className="flex items-center justify-between">
        <span className="eyebrow text-xs">{t.hardening.workspaces}</span>
        <TacticalButton size="sm" icon={<Plus className="w-3.5 h-3.5" />} onClick={() => setModal({ ws: null })}>
          {t.hardening.newWorkspace}
        </TacticalButton>
      </div>
      {workspaces.length === 0 && <p className="text-xs font-mono text-[#a7a49c]">{t.hardening.noWorkspaces}</p>}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-3">
        {workspaces.map((ws) => (
          <div key={ws.id} className="brutal-card p-3 bg-[#0c0c0c] border border-[#2e2e2e] font-mono text-xs space-y-1.5">
            <div className="flex items-center justify-between gap-2">
              <span className="font-black text-sm text-[#f2efe6] truncate">{ws.name}</span>
              <div className="flex gap-2 shrink-0">
                <button title={t.hardening.editBtn} onClick={() => setModal({ ws })} className="text-[#a7a49c] hover:text-[#d9ff3f] cursor-pointer">
                  <Pencil className="w-3.5 h-3.5" />
                </button>
                <button title={t.hardening.deleteBtn} onClick={() => remove(ws)} className="text-[#a7a49c] hover:text-[#f87171] cursor-pointer">
                  <Trash2 className="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
            {ws.description && <div className="text-[#a7a49c]">{ws.description}</div>}
            <div className="space-y-0.5">
              {(ws.roots || []).map((r) => (
                <div key={r} className="text-[10px] text-[#a7a49c] break-all">▸ {r}</div>
              ))}
            </div>
          </div>
        ))}
      </div>
      {modal && <WorkspaceModal initial={modal.ws} onClose={() => setModal(null)} onSaved={onChanged} />}
      {dialog}
    </section>
  );
};
