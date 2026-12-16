import React, { useState } from 'react';
import { models } from '../../../wailsjs/go/models';
import { PageHeader } from '../ui/PageHeader';
import { useI18n } from '../../i18n/LanguageContext';
import { McpServerSection } from './McpServerSection';
import { ClientsSection } from './ClientsSection';
import { ManualConfigSection } from './ManualConfigSection';
import { LanguageSection } from './LanguageSection';
import { TraceRetentionSection } from './TraceRetentionSection';

interface Props {
  status: models.MCPServerStatus | null;
  onRefreshStatus: () => void;
}

export const SettingsPage: React.FC<Props> = ({ status, onRefreshStatus }) => {
  const { t } = useI18n();
  const [inspectionMode, setInspectionMode] = useState(false);
  const [noSsh, setNoSsh] = useState(false);

  return (
    <div className="h-full flex flex-col overflow-hidden">
      <PageHeader title={t.shell.nav.settings} description={t.shell.settings.description} />
      <div className="flex-1 overflow-y-auto border-t border-border-subtle">
        <div className="max-w-3xl px-8 py-6 space-y-8">
          <McpServerSection status={status} onRefreshStatus={onRefreshStatus} />
          <ClientsSection
            inspectionMode={inspectionMode}
            noSsh={noSsh}
            onInspectionChange={setInspectionMode}
            onNoSshChange={setNoSsh}
          />
          <ManualConfigSection status={status} inspectionMode={inspectionMode} noSsh={noSsh} />
          <TraceRetentionSection />
          <LanguageSection />
        </div>
      </div>
    </div>
  );
};
