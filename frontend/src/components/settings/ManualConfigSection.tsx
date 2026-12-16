import React, { useEffect, useState } from 'react';
import { models } from '../../../wailsjs/go/models';
import { GetMCPLaunchCommand } from '../../../wailsjs/go/main/App';
import { Collapsible } from '../ui/Collapsible';
import { Tabs } from '../ui/Tabs';
import { useI18n } from '../../i18n/LanguageContext';
import { CodeBlock } from './CodeBlock';

interface Props {
  status: models.MCPServerStatus | null;
  inspectionMode: boolean;
  noSsh: boolean;
}

type Snippet = 'vscode' | 'intellij' | 'claude';

export const ManualConfigSection: React.FC<Props> = ({ status, inspectionMode, noSsh }) => {
  const { t } = useI18n();
  const [tab, setTab] = useState<Snippet>('vscode');
  const [launch, setLaunch] = useState<{ command: string; args: string[] }>({ command: __APP_BINARY__, args: ['--mcp'] });

  useEffect(() => {
    GetMCPLaunchCommand()
      .then((res: any) => res && setLaunch({ command: res.command, args: res.args }))
      .catch(() => {});
  }, []);

  const httpUrl = `http://127.0.0.1:${status?.port || 8085}/mcp`;
  const args = [...launch.args, ...(inspectionMode ? ['--inspect'] : []), ...(noSsh && !inspectionMode ? ['--no-ssh'] : [])];
  const json = (v: unknown) => JSON.stringify(v, null, 2);

  const vsCodeCommand = { servers: { [__APP_MCP__]: { type: 'stdio', command: launch.command, args } } };
  const vsCodeHttp = {
    inputs: [{ type: 'promptString', id: `${__APP_MCP__}-token`, description: `${__APP_NAME__} MCP bearer token`, password: true }],
    servers: { [__APP_MCP__]: { type: 'http', url: httpUrl, headers: { Authorization: `Bearer \${input:${__APP_MCP__}-token}` } } },
  };
  const stdioServers = { mcpServers: { [__APP_MCP__]: { command: launch.command, args } } };
  const codexToml = `[mcp_servers.${__APP_MCP__}]\ncommand = ${JSON.stringify(launch.command)}\nargs = ${JSON.stringify(args)}\nstartup_timeout_sec = 20\ntool_timeout_sec = 120`;

  return (
    <Collapsible title={t.shell.settings.manualConfig} description={t.shell.settings.manualConfigHint}>
      <CodeBlock label={t.clients.launchCommand} code={`${launch.command} ${args.join(' ')}`} />
      <Tabs
        value={tab}
        onChange={setTab}
        items={[
          { id: 'vscode', label: 'VS Code / Copilot' },
          { id: 'intellij', label: 'IntelliJ IDEA' },
          { id: 'claude', label: 'Claude Desktop / Codex' },
        ]}
      />
      {tab === 'vscode' && (
        <div className="space-y-3 pt-2">
          <p className="text-xs font-mono text-fg-muted">{t.mcpModal.vscodeGuideStep1}</p>
          <CodeBlock label={t.mcpModal.vscodeModeCommand} code={json(vsCodeCommand)} />
          <CodeBlock label={t.mcpModal.vscodeModeSse} code={json(vsCodeHttp)} />
        </div>
      )}
      {tab === 'intellij' && (
        <div className="space-y-3 pt-2">
          <ol className="list-decimal pl-4 space-y-1 text-xs font-mono text-fg-muted">
            <li>{t.mcpModal.intellijStep1}</li>
            <li>{t.mcpModal.intellijStep2}</li>
            <li>{t.mcpModal.intellijStep3}</li>
          </ol>
          <CodeBlock code={json(stdioServers)} />
        </div>
      )}
      {tab === 'claude' && (
        <div className="space-y-3 pt-2">
          <p className="text-xs font-mono text-fg-muted">{t.mcpModal.claudeGuideDesc}</p>
          <CodeBlock code={json(stdioServers)} />
          <CodeBlock label="OpenAI Codex · ~/.codex/config.toml" code={codexToml} />
        </div>
      )}
    </Collapsible>
  );
};
