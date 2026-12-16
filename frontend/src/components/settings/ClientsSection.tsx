import React, { useEffect, useState } from 'react';
import { RefreshCw, FolderOpen } from '../../icons';
import { models } from '../../../wailsjs/go/models';
import { DetectMCPClients, ConfigureMCPClient, SelectWorkspaceFolder } from '../../../wailsjs/go/main/App';
import { Button } from '../ui/Button';
import { StatusPill } from '../ui/StatusPill';
import { Segmented } from '../ui/Segmented';
import { Checkbox, InlineError, InlineNotice, inputClass } from '../ui/form';
import { Select } from '../ui/Select';
import { useI18n } from '../../i18n/LanguageContext';

interface Props {
  inspectionMode: boolean;
  noSsh: boolean;
  onInspectionChange: (v: boolean) => void;
  onNoSshChange: (v: boolean) => void;
  /** Project repositories: the first one is the workspace folder, no folder dialog. */
  roots?: string[];
  /** Hide the section heading (embedded in a project tab). */
  embedded?: boolean;
}

const HTTP_CLIENTS = ['vscode', 'vscode-insiders', 'vscode-workspace', 'cursor'];

export const ClientsSection: React.FC<Props> = ({ inspectionMode, noSsh, onInspectionChange, onNoSshChange, roots = [], embedded }) => {
  const { t } = useI18n();
  const [clients, setClients] = useState<models.MCPClientTarget[]>([]);
  const [transport, setTransport] = useState<'stdio' | 'http'>('stdio');
  const [busy, setBusy] = useState<string | null>(null);
  const [notice, setNotice] = useState('');
  const [error, setError] = useState('');
  const [rootChoice, setRootChoice] = useState('');
  const PICK = '__pick__';
  const chosenRoot = roots.includes(rootChoice) || rootChoice === PICK ? rootChoice : roots[0] || '';

  const [revision, setRevision] = useState(0);
  const refresh = () => setRevision((v) => v + 1);

  useEffect(() => {
    let current = true;
    setClients([]);
    DetectMCPClients(chosenRoot === PICK ? '' : chosenRoot)
      .then((result) => { if (current) setClients(result || []); })
      .catch((err) => { if (current) setError(String(err)); });
    return () => { current = false; };
  }, [chosenRoot, revision]);

  const configure = async (client: models.MCPClientTarget) => {
    setNotice('');
    setError('');
    let workspace = '';
    if (client.workspace && chosenRoot && chosenRoot !== PICK) {
      workspace = chosenRoot;
    } else if (client.workspace) {
      try {
        workspace = await SelectWorkspaceFolder();
      } catch (err: any) {
        setError(err?.message || String(err));
        return;
      }
      if (!workspace) return;
    }
    setBusy(client.id);
    try {
      const useHttp = transport === 'http' && HTTP_CLIENTS.includes(client.id);
      const res = await ConfigureMCPClient(client.id, workspace, useHttp ? 'http' : 'stdio', inspectionMode, noSsh);
      setNotice(`${res}. ${t.clients.restartClientHint}`);
      refresh();
    } catch (err: any) {
      setError(err?.message || String(err));
    } finally {
      setBusy(null);
    }
  };

  return (
    <section className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          {!embedded && <h3 className="text-sm font-mono font-black text-fg">{t.clients.title}</h3>}
          <p className="text-xs font-mono text-fg-muted mt-1 max-w-2xl leading-relaxed">{embedded ? t.shell.ctx.projects.agentDesc : t.clients.desc}</p>
        </div>
        <Button variant="ghost" size="sm" onClick={refresh} icon={<RefreshCw className="w-3.5 h-3.5" />}>
          {t.shell.common.refresh}
        </Button>
      </div>

      {roots.length > 0 && (
        <div className="flex items-center gap-2 text-[11px] font-mono text-fg-muted">
          {roots.length > 1 ? t.shell.ctx.projects.agentPickRoot : t.shell.ctx.projects.agentFolder('')}
          {roots.length > 1 ? (
            <Select
              value={chosenRoot}
              onChange={(v) => {
                if (v !== PICK) setRootChoice(v);
              }}
              placeholder={t.shell.ctx.projects.agentOtherFolder}
              className="max-w-md"
              menuClassName="max-w-md"
              options={roots.map((r) => ({ value: r, label: r }))}
              action={{ label: t.shell.ctx.projects.agentOtherFolder, onSelect: () => setRootChoice(PICK) }}
            />
          ) : (
            <span className="text-fg break-all">{roots[0]}</span>
          )}
        </div>
      )}

      <div className="flex flex-wrap items-center gap-x-6 gap-y-2">
        <div className="flex items-center gap-2 text-[11px] font-mono text-fg-muted">
          {t.clients.transport}
          <Segmented
            size="sm"
            value={transport}
            onChange={setTransport}
            items={[
              { id: 'stdio', label: t.clients.transportStdio },
              { id: 'http', label: t.clients.transportHttp },
            ]}
          />
        </div>
        <Checkbox checked={inspectionMode} onChange={onInspectionChange} label={t.shell.settings.inspection} hint={t.mcpModal.inspectionMode} />
        <Checkbox checked={noSsh || inspectionMode} disabled={inspectionMode} onChange={onNoSshChange} label={t.clients.noSsh} />
      </div>

      <div className="divide-y divide-border-subtle border border-border-subtle">
        {clients.map((c) => (
          <div key={c.id} className="flex items-center justify-between gap-3 px-3 py-2.5">
            <div className="min-w-0">
              <div className="flex items-center gap-2">
                <span className="text-xs font-mono font-bold text-fg truncate">{c.name}</span>
                <StatusPill tone={c.configured ? 'ok' : c.detected ? 'info' : 'neutral'}>
                  {c.configured ? t.clients.configured : c.detected ? t.clients.detected : t.clients.notDetected}
                </StatusPill>
              </div>
              <div className="text-[10px] font-mono text-fg-subtle truncate" title={c.configPath || c.description}>
                {c.configPath || c.description}
              </div>
            </div>
            <Button
              size="sm"
              variant={c.configured ? 'secondary' : 'primary'}
              disabled={busy === c.id}
              onClick={() => configure(c)}
              icon={c.workspace ? <FolderOpen className="w-3 h-3" /> : undefined}
              title={c.description}
            >
              {c.workspace || !c.configured ? t.clients.configureBtn : t.clients.reconfigureBtn}
            </Button>
          </div>
        ))}
      </div>
      <InlineNotice message={notice} />
      <InlineError message={error} />
    </section>
  );
};
