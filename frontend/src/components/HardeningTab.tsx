import React, { useCallback, useEffect, useState } from 'react';
import { Download, Upload } from 'lucide-react';
import { hardening } from '../../wailsjs/go/models';
import { HardeningListWorkspaces, HardeningExport, HardeningImport } from '../../wailsjs/go/main/App';
import { TacticalButton } from './atoms/TacticalButton';
import { useI18n } from '../i18n/LanguageContext';
import { PageHeader } from './ui/PageHeader';
import { InlineError, InlineNotice, Modal, errorMessage } from './memory/ui';
import { WorkspacesSection } from './hardening/WorkspacesSection';
import { RulesSection } from './hardening/RulesSection';
import { PreviewSection } from './hardening/PreviewSection';

export const HardeningTab: React.FC = () => {
  const { t } = useI18n();
  const [workspaces, setWorkspaces] = useState<hardening.Workspace[]>([]);
  const [reloadKey, setReloadKey] = useState(0);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [importOpen, setImportOpen] = useState(false);

  const loadWorkspaces = useCallback(async () => {
    try {
      setWorkspaces((await HardeningListWorkspaces()) || []);
    } catch (e) {
      setError(errorMessage(e));
    }
  }, []);

  useEffect(() => {
    loadWorkspaces();
  }, [loadWorkspaces]);

  const refreshAll = () => {
    loadWorkspaces();
    setReloadKey((k) => k + 1);
  };

  const doExport = async () => {
    setError('');
    setNotice('');
    try {
      const p = await HardeningExport();
      if (p) setNotice(`${t.hardening.exported}: ${p}`);
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  const doImport = async (replace: boolean) => {
    setImportOpen(false);
    setError('');
    setNotice('');
    try {
      const r = await HardeningImport(replace);
      if (r && r.path) {
        setNotice(
          `${t.hardening.imported}: ${r.workspaces} ${t.hardening.importedWorkspaces}, ${r.rules} ${t.hardening.importedRules}`
        );
        refreshAll();
      }
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  return (
    <div className="h-full flex flex-col overflow-y-auto">
      <PageHeader
        title={t.hardening.title}
        description={t.hardening.description}
        actions={
          <>
            <TacticalButton size="sm" variant="ghost" icon={<Upload className="w-3.5 h-3.5" />} onClick={() => setImportOpen(true)}>
              {t.hardening.importBtn}
            </TacticalButton>
            <TacticalButton size="sm" variant="ghost" icon={<Download className="w-3.5 h-3.5" />} onClick={doExport}>
              {t.hardening.exportBtn}
            </TacticalButton>
          </>
        }
      />

      <div className="px-8 space-y-2">
        <InlineNotice message={notice} />
        <InlineError message={error} />
      </div>

      <div className="px-8 pb-8 mt-4 space-y-8">
        <WorkspacesSection workspaces={workspaces} onChanged={refreshAll} onError={setError} />
        <RulesSection workspaces={workspaces} reloadKey={reloadKey} />
        <PreviewSection />
      </div>

      {importOpen && (
        <Modal title={t.hardening.importTitle} onClose={() => setImportOpen(false)}>
          <p className="text-[#a7a49c]">{t.hardening.importDesc}</p>
          <p className="text-[#fbbf24]">{t.hardening.importReplaceWarn}</p>
          <div className="flex justify-end gap-2">
            <TacticalButton size="sm" variant="ghost" onClick={() => setImportOpen(false)}>{t.hardening.cancelBtn}</TacticalButton>
            <TacticalButton size="sm" variant="crimson" onClick={() => doImport(true)}>{t.hardening.importReplace}</TacticalButton>
            <TacticalButton size="sm" onClick={() => doImport(false)}>{t.hardening.importMerge}</TacticalButton>
          </div>
        </Modal>
      )}
    </div>
  );
};
