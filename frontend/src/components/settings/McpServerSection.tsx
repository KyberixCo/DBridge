import React, { useEffect, useState } from 'react';
import { RefreshCw, KeyRound, Eye, EyeOff } from 'lucide-react';
import { models } from '../../../wailsjs/go/models';
import { RestartMCPServer, GetMCPHTTPToken, RotateMCPHTTPToken } from '../../../wailsjs/go/main/App';
import { Button } from '../ui/Button';
import { StatusPill } from '../ui/StatusPill';
import { InfoRow, InlineError, InlineNotice, SectionLabel, inputClass } from '../ui/form';
import { useConfirm } from '../ui/ConfirmDialog';
import { useI18n } from '../../i18n/LanguageContext';
import { useCopy } from './CodeBlock';

interface Props {
  status: models.MCPServerStatus | null;
  onRefreshStatus: () => void;
}

export const McpServerSection: React.FC<Props> = ({ status, onRefreshStatus }) => {
  const { t } = useI18n();
  const { confirm, dialog } = useConfirm();
  const { copied, copy } = useCopy();
  const [port, setPort] = useState(status?.port || 8085);
  const [restarting, setRestarting] = useState(false);
  const [token, setToken] = useState('');
  const [showToken, setShowToken] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');

  useEffect(() => {
    if (status?.port) setPort(status.port);
  }, [status?.port]);

  useEffect(() => {
    GetMCPHTTPToken().then(setToken).catch(() => {});
  }, []);

  const currentPort = status?.port || 8085;
  const httpUrl = `http://127.0.0.1:${currentPort}/mcp`;
  const masked = showToken ? token : token ? `${token.slice(0, 4)}${'•'.repeat(24)}${token.slice(-4)}` : '';

  const restart = async () => {
    setRestarting(true);
    setError('');
    setNotice('');
    try {
      await RestartMCPServer(port);
      onRefreshStatus();
      setNotice(t.shell.settings.restarted(port));
    } catch (err: any) {
      setError(err?.message || String(err));
    } finally {
      setRestarting(false);
    }
  };

  const rotate = async () => {
    const ok = await confirm({
      title: t.clients.rotateToken,
      message: t.clients.confirmRotate,
      confirmLabel: t.clients.rotateToken,
      tone: 'danger',
    });
    if (!ok) return;
    try {
      setToken(await RotateMCPHTTPToken());
      setShowToken(true);
    } catch (err: any) {
      setError(err?.message || String(err));
    }
  };

  return (
    <section className="space-y-4">
      <div className="flex items-center gap-3">
        <h3 className="text-sm font-mono font-black text-fg">{t.shell.settings.mcpServer}</h3>
        <StatusPill tone={status?.running ? 'ok' : 'danger'}>{status?.running ? t.shell.settings.running : t.mcpModal.statusOffline}</StatusPill>
      </div>

      <div>
        <InfoRow label={t.shell.settings.transports}>STDIO · HTTP · SSE</InfoRow>
        <InfoRow label={t.shell.settings.listening}>{status?.bindAddress || '127.0.0.1'}:{currentPort}</InfoRow>
        <InfoRow label={t.shell.settings.sshExposed}>{status?.sshHostsEnabled ?? 0}</InfoRow>
        <InfoRow label={t.mcpModal.httpEndpointLabel}>
          <span className="inline-flex items-center gap-3">
            <code className="text-accent select-all">{httpUrl}</code>
            <button onClick={() => copy(httpUrl, 'url')} className="text-[10px] text-fg-muted hover:text-accent cursor-pointer">
              {copied === 'url' ? t.common.copied : t.common.copy}
            </button>
          </span>
        </InfoRow>
      </div>

      <div className="flex items-end gap-2">
        <label className="space-y-1">
          <SectionLabel>{t.mcpModal.httpSsePortLabel}</SectionLabel>
          <input type="number" className={`${inputClass} w-28`} value={port} onChange={(e) => setPort(parseInt(e.target.value) || 8085)} />
        </label>
        <Button disabled={restarting} onClick={restart} icon={<RefreshCw className={`w-3.5 h-3.5 ${restarting ? 'animate-spin' : ''}`} />}>
          {restarting ? t.mcpModal.restartingBtn : t.shell.settings.applyRestart}
        </Button>
      </div>

      <div className="space-y-1.5 p-3 border border-border-subtle">
        <div className="flex items-center justify-between gap-3">
          <span className="flex items-center gap-2 text-xs font-mono text-fg-muted shrink-0">
            <KeyRound className="w-3.5 h-3.5 text-accent" />
            {t.clients.tokenTitle}
          </span>
          <code className="text-xs text-fg truncate select-all">{masked}</code>
          <span className="flex items-center gap-3 shrink-0 text-[10px] font-mono">
            <button onClick={() => setShowToken(!showToken)} className="text-fg-muted hover:text-accent cursor-pointer flex items-center gap-1">
              {showToken ? <EyeOff className="w-3 h-3" /> : <Eye className="w-3 h-3" />}
              {showToken ? t.clients.hideToken : t.clients.showToken}
            </button>
            <button onClick={() => copy(token, 'token')} className="text-fg-muted hover:text-accent cursor-pointer">
              {copied === 'token' ? t.common.copied : t.common.copy}
            </button>
            <button onClick={rotate} className="text-danger-soft hover:text-danger cursor-pointer">
              {t.clients.rotateToken}
            </button>
          </span>
        </div>
        <p className="text-[10px] font-mono text-fg-subtle">{t.clients.tokenDesc}</p>
      </div>

      <InlineNotice message={notice} />
      <InlineError message={error} />
      {dialog}
    </section>
  );
};
