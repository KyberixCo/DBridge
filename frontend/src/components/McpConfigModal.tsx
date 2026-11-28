import React, { useEffect, useState } from 'react';
import {
  X,
  Radio,
  RefreshCw,
  Sparkles,
  CheckCircle2,
  AlertCircle,
  Settings2,
  FolderOpen,
  KeyRound,
  Eye,
  EyeOff,
} from 'lucide-react';
import { models } from '../../wailsjs/go/models';
import {
  RestartMCPServer,
  DetectMCPClients,
  ConfigureMCPClient,
  SelectWorkspaceFolder,
  GetMCPHTTPToken,
  RotateMCPHTTPToken,
  GetMCPLaunchCommand,
} from '../../wailsjs/go/main/App';
import { TacticalButton } from './atoms/TacticalButton';
import { useI18n } from '../i18n/LanguageContext';

interface McpConfigModalProps {
  isOpen: boolean;
  onClose: () => void;
  status: models.MCPServerStatus | null;
  onRefreshStatus: () => void;
}

export const McpConfigModal: React.FC<McpConfigModalProps> = ({
  isOpen,
  onClose,
  status,
  onRefreshStatus,
}) => {
  const { t } = useI18n();
  const [activeSubTab, setActiveSubTab] = useState<'vscode' | 'intellij' | 'claude'>('vscode');
  const [copiedSection, setCopiedSection] = useState<string | null>(null);
  const [port, setPort] = useState<number>(status?.port || 8085);
  const [isRestarting, setIsRestarting] = useState(false);
  const [autoMessage, setAutoMessage] = useState<{ text: string; isError: boolean } | null>(null);
  const [inspectionMode, setInspectionMode] = useState(false);
  const [noSsh, setNoSsh] = useState(false);
  const [transport, setTransport] = useState<'stdio' | 'http'>('stdio');
  const [clients, setClients] = useState<models.MCPClientTarget[]>([]);
  const [busyClient, setBusyClient] = useState<string | null>(null);
  const [token, setToken] = useState('');
  const [showToken, setShowToken] = useState(false);
  const [launch, setLaunch] = useState<{ command: string; args: string[] }>({ command: 'dbridge', args: ['--mcp'] });

  const refreshClients = async () => {
    try {
      setClients((await DetectMCPClients('')) || []);
    } catch (err) {
      console.error(err);
    }
  };

  useEffect(() => {
    if (!isOpen) return;
    refreshClients();
    GetMCPHTTPToken().then(setToken).catch(() => {});
    GetMCPLaunchCommand()
      .then((res: any) => res && setLaunch({ command: res.command, args: res.args }))
      .catch(() => {});
  }, [isOpen]);

  if (!isOpen) return null;

  const currentPort = status?.port || 8085;
  const sseUrl = `http://127.0.0.1:${currentPort}/sse`;
  const httpUrl = `http://127.0.0.1:${currentPort}/mcp`;
  const args = [...launch.args, ...(inspectionMode ? ['--inspect'] : []), ...(noSsh && !inspectionMode ? ['--no-ssh'] : [])];
  const maskedToken = showToken ? token : token ? `${token.slice(0, 4)}${'•'.repeat(24)}${token.slice(-4)}` : '';

  const copyToClipboard = (text: string, section: string) => {
    navigator.clipboard.writeText(text);
    setCopiedSection(section);
    setTimeout(() => setCopiedSection(null), 2000);
  };

  const handleRestart = async () => {
    setIsRestarting(true);
    setAutoMessage(null);
    try {
      await RestartMCPServer(port);
      onRefreshStatus();
      setAutoMessage({ text: `HTTP :${port} OK`, isError: false });
    } catch (err: any) {
      setAutoMessage({ text: `${err?.message || err}`, isError: true });
    } finally {
      setIsRestarting(false);
    }
  };

  const handleConfigure = async (client: models.MCPClientTarget) => {
    setAutoMessage(null);
    let workspace = '';
    if (client.workspace) {
      try {
        workspace = await SelectWorkspaceFolder();
      } catch (err: any) {
        setAutoMessage({ text: err?.message || String(err), isError: true });
        return;
      }
      if (!workspace) return;
    }
    setBusyClient(client.id);
    try {
      const useHttp = transport === 'http' && ['vscode', 'vscode-insiders', 'vscode-workspace', 'cursor'].includes(client.id);
      const res = await ConfigureMCPClient(client.id, workspace, useHttp ? 'http' : 'stdio', inspectionMode, noSsh);
      setAutoMessage({ text: `${res}. ${t.clients.restartClientHint}`, isError: false });
      await refreshClients();
    } catch (err: any) {
      setAutoMessage({ text: err?.message || String(err), isError: true });
    } finally {
      setBusyClient(null);
    }
  };

  const handleRotate = async () => {
    if (!confirm(t.clients.confirmRotate)) return;
    try {
      setToken(await RotateMCPHTTPToken());
      setShowToken(true);
    } catch (err: any) {
      setAutoMessage({ text: err?.message || String(err), isError: true });
    }
  };

  const vsCodeCommandConfig = {
    servers: {
      dbridge: {
        type: 'stdio',
        command: launch.command,
        args,
      },
    },
  };

  const vsCodeHttpConfig = {
    inputs: [{ type: 'promptString', id: 'dbridge-token', description: 'DBridge MCP bearer token', password: true }],
    servers: {
      dbridge: {
        type: 'http',
        url: httpUrl,
        headers: { Authorization: 'Bearer ${input:dbridge-token}' },
      },
    },
  };

  const stdioMcpServers = {
    mcpServers: {
      dbridge: {
        command: launch.command,
        args,
      },
    },
  };

  const codexToml = `[mcp_servers.dbridge]\ncommand = ${JSON.stringify(launch.command)}\nargs = ${JSON.stringify(args)}\nstartup_timeout_sec = 20\ntool_timeout_sec = 120`;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/85 backdrop-blur-xs p-4">
      <div className="brutal-card w-full max-w-3xl bg-[#0c0c0c] border-2 border-[#2e2e2e] text-[#f2efe6] shadow-[10px_10px_0_#050505] flex flex-col max-h-[92vh]">
        {/* Modal Header */}
        <div className="flex items-center justify-between px-5 py-3 border-b border-[#2e2e2e] bg-[#050505] shrink-0">
          <div className="flex items-center gap-2">
            <Radio className="w-4 h-4 text-[#d9ff3f]" />
            <span className="eyebrow text-xs font-black">
              {t.mcpModal.title}
            </span>
          </div>
          <button
            onClick={onClose}
            className="text-[#a7a49c] hover:text-white transition-colors cursor-pointer"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Modal Body */}
        <div className="p-6 space-y-5 overflow-y-auto font-mono text-xs flex-1">
          {/* 1. PORT CONFIGURATION & SERVER TELEMETRY */}
          <div className="p-4 bg-[#050505] border border-[#2e2e2e] space-y-3">
            <div className="flex items-center justify-between flex-wrap gap-2">
              <div className="flex items-center gap-3">
                <span className="w-2.5 h-2.5 bg-[#d9ff3f] animate-ping" />
                <div>
                  <div className="text-[#f2efe6] font-bold text-sm">
                    {t.mcpModal.telemetryTitle}: <span className="text-[#d9ff3f]">{t.mcpModal.statusActive}</span>
                  </div>
                  <div className="text-[11px] text-[#a7a49c] mt-0.5">
                    Transport: <span className="text-white">STDIO</span> · <span className="text-white">HTTP</span> /{' '}
                    <span className="text-white">SSE</span> @ <span className="text-[#d9ff3f]">127.0.0.1</span> · Bearer auth ·{' '}
                    SSH: <span className="text-[#d9ff3f]">{status?.sshHostsEnabled ?? 0}</span>
                  </div>
                </div>
              </div>

              {/* Port Editor */}
              <div className="flex items-center gap-2 bg-[#121212] p-1.5 border border-[#2e2e2e]">
                <Settings2 className="w-3.5 h-3.5 text-[#a7a49c]" />
                <span className="text-[11px] text-[#a7a49c] uppercase font-bold">{t.mcpModal.httpSsePortLabel}:</span>
                <input
                  type="number"
                  value={port}
                  onChange={(e) => setPort(parseInt(e.target.value) || 8085)}
                  className="w-16 bg-[#050505] border border-[#2e2e2e] px-1.5 py-0.5 text-center text-xs text-[#f2efe6] focus:border-[#d9ff3f] focus:outline-none"
                />
                <TacticalButton
                  size="sm"
                  variant="acid"
                  onClick={handleRestart}
                  disabled={isRestarting}
                  icon={<RefreshCw className={`w-3 h-3 ${isRestarting ? 'animate-spin' : ''}`} />}
                >
                  {isRestarting ? t.mcpModal.restartingBtn : t.mcpModal.restartBtn}
                </TacticalButton>
              </div>
            </div>

            {/* Quick URL Strip */}
            <div className="flex items-center justify-between bg-[#121212] p-2 border border-[#2e2e2e] text-[11px]">
              <div className="flex items-center gap-2 truncate">
                <span className="text-[#a7a49c]">{t.mcpModal.httpEndpointLabel}</span>
                <code className="text-[#d9ff3f] font-bold select-all">{httpUrl}</code>
                <span className="text-[#5a5a5a]">· SSE {sseUrl}</span>
              </div>
              <button
                onClick={() => copyToClipboard(httpUrl, 'sse-url')}
                className="text-[10px] text-[#a7a49c] hover:text-[#d9ff3f] cursor-pointer"
              >
                {copiedSection === 'sse-url' ? `[ ${t.common.copied} ]` : `[ ${t.common.copy} ]`}
              </button>
            </div>

            {/* HTTP token */}
            <div className="bg-[#121212] p-2 border border-[#2e2e2e] text-[11px] space-y-1">
              <div className="flex items-center justify-between gap-2">
                <div className="flex items-center gap-2 truncate">
                  <KeyRound className="w-3.5 h-3.5 text-[#d9ff3f] shrink-0" />
                  <span className="text-[#a7a49c] shrink-0">{t.clients.tokenTitle}</span>
                  <code className="text-[#f2efe6] truncate select-all">{maskedToken}</code>
                </div>
                <div className="flex items-center gap-2 shrink-0 text-[10px]">
                  <button onClick={() => setShowToken(!showToken)} className="text-[#a7a49c] hover:text-[#d9ff3f] cursor-pointer flex items-center gap-1">
                    {showToken ? <EyeOff className="w-3 h-3" /> : <Eye className="w-3 h-3" />}
                    {showToken ? t.clients.hideToken : t.clients.showToken}
                  </button>
                  <button onClick={() => copyToClipboard(token, 'token')} className="text-[#a7a49c] hover:text-[#d9ff3f] cursor-pointer">
                    {copiedSection === 'token' ? `[ ${t.common.copied} ]` : `[ ${t.common.copy} ]`}
                  </button>
                  <button onClick={handleRotate} className="text-[#fb7185] hover:text-[#e11d48] cursor-pointer">
                    [ {t.clients.rotateToken} ]
                  </button>
                </div>
              </div>
              <div className="text-[10px] text-[#a7a49c]">{t.clients.tokenDesc}</div>
            </div>

            {/* Feedback Message */}
            {autoMessage && (
              <div
                className={`p-2 border text-xs flex items-center gap-2 ${
                  autoMessage.isError
                    ? 'border-[#e11d48] bg-[#e11d48]/10 text-[#fb7185]'
                    : 'border-[#d9ff3f] bg-[#d9ff3f]/10 text-[#d9ff3f]'
                }`}
              >
                {autoMessage.isError ? <AlertCircle className="w-3.5 h-3.5" /> : <CheckCircle2 className="w-3.5 h-3.5" />}
                <span className="font-bold">{autoMessage.text}</span>
              </div>
            )}
          </div>

          {/* 2. CLIENT DISCOVERY & 1-CLICK CONFIGURATION */}
          <div className="p-4 bg-[#050505] border border-[#2e2e2e]">
            <div className="flex items-center justify-between mb-2">
              <div className="flex items-center gap-2">
                <Sparkles className="w-4 h-4 text-[#d9ff3f]" />
                <span className="eyebrow text-xs">// {t.clients.title}</span>
              </div>
              <button onClick={refreshClients} className="text-[#a7a49c] hover:text-[#d9ff3f] cursor-pointer" title="Refresh">
                <RefreshCw className="w-3.5 h-3.5" />
              </button>
            </div>
            <p className="text-[11px] text-[#a7a49c] mb-3 leading-relaxed">{t.clients.desc}</p>

            <div className="flex flex-wrap items-center gap-4 mb-3 text-[10px] text-[#a7a49c]">
              <div className="flex items-center gap-2">
                <span className="font-black uppercase">{t.clients.transport}:</span>
                {(['stdio', 'http'] as const).map((m) => (
                  <button
                    key={m}
                    onClick={() => setTransport(m)}
                    className={`px-2 py-0.5 border font-bold cursor-pointer ${
                      transport === m ? 'border-[#d9ff3f] bg-[#d9ff3f] text-[#050505]' : 'border-[#2e2e2e] hover:text-[#f2efe6]'
                    }`}
                  >
                    {m === 'stdio' ? t.clients.transportStdio : t.clients.transportHttp}
                  </button>
                ))}
              </div>
              <label className="flex items-center gap-1.5 cursor-pointer">
                <input type="checkbox" checked={inspectionMode} onChange={(e) => setInspectionMode(e.target.checked)} />
                <span>{t.mcpModal.inspectionMode}</span>
              </label>
              <label className="flex items-center gap-1.5 cursor-pointer">
                <input type="checkbox" checked={noSsh || inspectionMode} disabled={inspectionMode} onChange={(e) => setNoSsh(e.target.checked)} />
                <span>{t.clients.noSsh}</span>
              </label>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-2">
              {clients.map((c) => (
                <div key={c.id} className={`p-2.5 bg-[#101010] border flex items-center justify-between gap-2 ${c.configured ? 'border-[#d9ff3f]/60' : 'border-[#2e2e2e]'}`}>
                  <div className="min-w-0">
                    <div className="flex items-center gap-1.5">
                      <span className="font-bold text-[#f2efe6] text-[11px] truncate">{c.name}</span>
                      {c.configured ? (
                        <span className="px-1 text-[9px] font-black bg-[#d9ff3f] text-[#050505]">{t.clients.configured}</span>
                      ) : c.detected ? (
                        <span className="px-1 text-[9px] font-black border border-[#38bdf8] text-[#38bdf8]">{t.clients.detected}</span>
                      ) : (
                        <span className="px-1 text-[9px] font-black border border-[#2e2e2e] text-[#5a5a5a]">{t.clients.notDetected}</span>
                      )}
                    </div>
                    <div className="text-[9px] text-[#a7a49c] truncate" title={c.configPath || c.description}>
                      {c.configPath || c.description}
                    </div>
                  </div>
                  <TacticalButton
                    size="sm"
                    variant={c.configured ? 'ghost' : 'acid'}
                    disabled={busyClient === c.id}
                    onClick={() => handleConfigure(c)}
                    icon={c.workspace ? <FolderOpen className="w-3 h-3" /> : undefined}
                    className="shrink-0 text-[10px]"
                    title={c.description}
                  >
                    {c.workspace ? t.clients.configureBtn : c.configured ? t.clients.reconfigureBtn : t.clients.configureBtn}
                  </TacticalButton>
                </div>
              ))}
            </div>

            <div className="mt-3 flex items-center justify-between bg-[#121212] p-2 border border-[#2e2e2e] text-[10px] gap-2">
              <span className="text-[#a7a49c] shrink-0">{t.clients.launchCommand}</span>
              <code className="text-[#d9ff3f] truncate select-all">
                {launch.command} {args.join(' ')}
              </code>
              <button onClick={() => copyToClipboard(`${launch.command} ${args.join(' ')}`, 'launch')} className="text-[#a7a49c] hover:text-[#d9ff3f] cursor-pointer shrink-0">
                {copiedSection === 'launch' ? `[ ${t.common.copied} ]` : `[ ${t.common.copy} ]`}
              </button>
            </div>
          </div>

          {/* 3. STEP-BY-STEP GUIDES TABS */}
          <div className="border border-[#2e2e2e] bg-[#050505]">
            <div className="flex border-b border-[#2e2e2e] bg-[#0c0c0c] text-xs font-bold">
              <button
                onClick={() => setActiveSubTab('vscode')}
                className={`py-2 px-4 border-r border-[#2e2e2e] transition-colors ${
                  activeSubTab === 'vscode'
                    ? 'bg-[#141414] text-[#d9ff3f] border-b-2 border-b-[#d9ff3f]'
                    : 'text-[#a7a49c] hover:text-[#f2efe6]'
                }`}
              >
                {t.mcpModal.vscodeTab}
              </button>
              <button
                onClick={() => setActiveSubTab('intellij')}
                className={`py-2 px-4 border-r border-[#2e2e2e] transition-colors ${
                  activeSubTab === 'intellij'
                    ? 'bg-[#141414] text-[#d9ff3f] border-b-2 border-b-[#d9ff3f]'
                    : 'text-[#a7a49c] hover:text-[#f2efe6]'
                }`}
              >
                {t.mcpModal.intellijTab}
              </button>
              <button
                onClick={() => setActiveSubTab('claude')}
                className={`py-2 px-4 transition-colors ${
                  activeSubTab === 'claude'
                    ? 'bg-[#141414] text-[#d9ff3f] border-b-2 border-b-[#d9ff3f]'
                    : 'text-[#a7a49c] hover:text-[#f2efe6]'
                }`}
              >
                {t.mcpModal.claudeTab}
              </button>
            </div>

            <div className="p-4 space-y-3">
              {activeSubTab === 'vscode' && (
                <div className="space-y-4">
                  <div className="text-xs text-[#f2efe6] leading-relaxed">
                    <strong>{t.mcpModal.vscodeGuideTitle}</strong>
                    <ol className="list-decimal pl-4 mt-2 space-y-1.5 text-[#a7a49c]">
                      <li>
                        {t.mcpModal.vscodeGuideStep1}
                      </li>
                      <li>
                        {t.mcpModal.vscodeGuideStep2}
                      </li>
                    </ol>
                  </div>

                  {/* 1. Command Mode (Recommended) */}
                  <div className="space-y-1.5">
                    <div className="flex items-center justify-between">
                      <span className="text-[10px] text-[#d9ff3f] font-bold uppercase tracking-wider">
                        {t.mcpModal.vscodeModeCommand}
                      </span>
                    </div>
                    <div className="relative">
                      <pre className="p-3 bg-[#000000] border border-[#2e2e2e] text-[11px] text-[#d9ff3f] overflow-x-auto leading-relaxed">
                        {JSON.stringify(vsCodeCommandConfig, null, 2)}
                      </pre>
                      <button
                        onClick={() => copyToClipboard(JSON.stringify(vsCodeCommandConfig, null, 2), 'vscode-cmd-json')}
                        className="absolute top-2 right-2 brutal-button brutal-button--ghost py-0.5 px-2 min-h-[26px] text-[10px]"
                      >
                        {copiedSection === 'vscode-cmd-json' ? `[ ${t.common.copied} ]` : `[ ${t.common.copy} JSON ]`}
                      </button>
                    </div>
                  </div>

                  {/* 2. SSE Mode */}
                  <div className="space-y-1.5">
                    <div className="flex items-center justify-between">
                      <span className="text-[10px] text-[#a7a49c] font-bold uppercase tracking-wider">
                        {t.mcpModal.vscodeModeSse}
                      </span>
                    </div>
                    <div className="relative">
                      <pre className="p-3 bg-[#000000] border border-[#2e2e2e] text-[11px] text-[#a7a49c] overflow-x-auto leading-relaxed">
                        {JSON.stringify(vsCodeHttpConfig, null, 2)}
                      </pre>
                      <button
                        onClick={() => copyToClipboard(JSON.stringify(vsCodeHttpConfig, null, 2), 'vscode-sse-json')}
                        className="absolute top-2 right-2 brutal-button brutal-button--ghost py-0.5 px-2 min-h-[26px] text-[10px]"
                      >
                        {copiedSection === 'vscode-sse-json' ? `[ ${t.common.copied} ]` : `[ ${t.common.copy} JSON ]`}
                      </button>
                    </div>
                  </div>
                </div>
              )}

              {activeSubTab === 'intellij' && (
                <div className="space-y-3">
                  <div className="text-xs text-[#f2efe6] leading-relaxed">
                    <strong>{t.mcpModal.intellijGuideTitle}</strong>
                    <ol className="list-decimal pl-4 mt-2 space-y-1.5 text-[#a7a49c]">
                      <li>
                        {t.mcpModal.intellijStep1}
                      </li>
                      <li>
                        {t.mcpModal.intellijStep2}
                      </li>
                      <li>
                        {t.mcpModal.intellijStep3}
                      </li>
                    </ol>
                  </div>

                  <div className="relative">
                    <pre className="p-3 bg-[#000000] border border-[#2e2e2e] text-[11px] text-[#d9ff3f] overflow-x-auto leading-relaxed">
                      {JSON.stringify(stdioMcpServers, null, 2)}
                    </pre>
                    <button
                      onClick={() => copyToClipboard(JSON.stringify(stdioMcpServers, null, 2), 'intellij-url')}
                      className="absolute top-2 right-2 brutal-button brutal-button--ghost py-0.5 px-2 min-h-[26px] text-[10px]"
                    >
                      {copiedSection === 'intellij-url' ? `[ ${t.common.copied} ]` : `[ ${t.common.copy} JSON ]`}
                    </button>
                  </div>
                </div>
              )}

              {activeSubTab === 'claude' && (
                <div className="space-y-3">
                  <div className="text-xs text-[#f2efe6] leading-relaxed">
                    <strong>{t.mcpModal.claudeGuideTitle}</strong>
                    <p className="mt-1 text-[#a7a49c]">
                      {t.mcpModal.claudeGuideDesc}
                    </p>
                  </div>

                  <div className="relative">
                    <pre className="p-3 bg-[#000000] border border-[#2e2e2e] text-[11px] text-[#a855f7] overflow-x-auto leading-relaxed">
                      {JSON.stringify(stdioMcpServers, null, 2)}
                    </pre>
                    <button
                      onClick={() => copyToClipboard(JSON.stringify(stdioMcpServers, null, 2), 'claude-json')}
                      className="absolute top-2 right-2 brutal-button brutal-button--ghost py-0.5 px-2 min-h-[26px] text-[10px]"
                    >
                      {copiedSection === 'claude-json' ? `[ ${t.common.copied} ]` : `[ ${t.common.copy} JSON ]`}
                    </button>
                  </div>
                  <div className="text-xs text-[#f2efe6] font-bold pt-2">OPENAI CODEX · ~/.codex/config.toml</div>
                  <div className="relative">
                    <pre className="p-3 bg-[#000000] border border-[#2e2e2e] text-[11px] text-[#38bdf8] overflow-x-auto leading-relaxed">{codexToml}</pre>
                    <button
                      onClick={() => copyToClipboard(codexToml, 'codex-toml')}
                      className="absolute top-2 right-2 brutal-button brutal-button--ghost py-0.5 px-2 min-h-[26px] text-[10px]"
                    >
                      {copiedSection === 'codex-toml' ? `[ ${t.common.copied} ]` : `[ ${t.common.copy} TOML ]`}
                    </button>
                  </div>
                </div>
              )}
            </div>
          </div>
        </div>

        {/* Modal Footer */}
        <div className="flex items-center justify-end px-5 py-3 border-t border-[#2e2e2e] bg-[#050505] shrink-0">
          <TacticalButton variant="ghost" onClick={onClose}>
            {t.common.close}
          </TacticalButton>
        </div>
      </div>
    </div>
  );
};
