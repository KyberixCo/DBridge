import React, { useState, useEffect } from 'react';
import { models } from '../../wailsjs/go/models';
import { Environment } from '../../wailsjs/runtime/runtime';
import { WindowControls, PlatformType } from './atoms/WindowControls';
import { StatusPill } from './ui/StatusPill';
import { useI18n } from '../i18n/LanguageContext';

interface HeaderProps {
  /** Context shown in the pill: 'Global' or the project name. */
  contextName: string;
  /** Database an agent uses in the selected context. */
  agentConnection: models.ConnectionProfile | null;
  sshExposedCount: number;
  securityPolicy: models.SecurityPolicy | null;
  onOpenOverview: () => void;
}

const detectPlatform = (): PlatformType => {
  if (typeof navigator === 'undefined') return 'other';
  const nav = navigator as Navigator & { userAgentData?: { platform?: string } };
  const hint = `${nav.userAgentData?.platform ?? ''} ${nav.platform ?? ''} ${nav.userAgent ?? ''}`;
  if (/mac/i.test(hint)) return 'darwin';
  if (/win/i.test(hint)) return 'windows';
  return 'other';
};

export const Header: React.FC<HeaderProps> = ({ contextName, agentConnection, sshExposedCount, securityPolicy, onOpenOverview }) => {
  // Start with the platform detected from the webview so Windows renders its
  // controls on the right on the first paint instead of flashing macOS controls.
  const [platform, setPlatform] = useState<PlatformType>(detectPlatform);
  const { t } = useI18n();

  useEffect(() => {
    let cancelled = false;
    Environment()
      .then((env) => {
        if (cancelled) return;
        if (env.platform === 'darwin') setPlatform('darwin');
        else if (env.platform === 'windows') setPlatform('windows');
        else setPlatform('other');
      })
      .catch(() => {});
    return () => {
      cancelled = true;
    };
  }, []);

  const readOnly = securityPolicy?.mode === 'read_only';
  const summary = [
    contextName,
    `${t.shell.status.agent}: ${agentConnection ? agentConnection.name : t.shell.status.noDb}`,
    t.shell.status.sshCount(sshExposedCount),
    readOnly ? t.header.secReadOnly : t.header.secPermissive,
  ].join(' · ');

  return (
    <header
      style={{ '--wails-draggable': 'drag' } as React.CSSProperties}
      className="h-10 border-b border-border-subtle bg-surface-1 flex items-center justify-between shrink-0 select-none cursor-default"
    >
      <div className="flex items-center h-full min-w-0">
        {platform === 'darwin' && <WindowControls platform="darwin" />}
        <div className="flex items-center gap-2.5 min-w-0 pl-3">
          <div className="w-5 h-5 bg-accent text-fg-on-accent font-mono font-black text-xs grid place-items-center shrink-0">{__APP_LOGO_LETTER__}</div>
          <span className={`font-mono font-black text-xs text-fg tracking-tight ${__APP_BRAND_UPPERCASE__ ? 'uppercase' : ''}`}>{__APP_NAME__}</span>
        </div>
      </div>

      <div className="flex items-center h-full shrink-0">
        <div style={{ '--wails-draggable': 'no-drag' } as React.CSSProperties} className="pr-3">
          <StatusPill
            tone={!agentConnection ? 'warn' : readOnly ? 'ok' : 'danger'}
            onClick={onOpenOverview}
            title={t.shell.ctx.pill.tooltip}
          >
            {summary}
          </StatusPill>
        </div>
        {platform !== 'darwin' && <WindowControls platform="windows" />}
      </div>
    </header>
  );
};
