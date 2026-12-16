import React from 'react';
import { ShieldCheck, ShieldAlert } from 'lucide-react';
import { models } from '../../../wailsjs/go/models';
import { Button } from '../ui/Button';
import { useI18n } from '../../i18n/LanguageContext';

interface Props {
  result: models.SSHTestResult;
  /** Offered when the presented host key is not yet pinned. */
  onTrust?: () => void;
}

export const SshTestBanner: React.FC<Props> = ({ result, onTrust }) => {
  const { t } = useI18n();
  const mismatch = result.hostKeyStatus === 'mismatch';
  const unknown = result.hostKeyStatus === 'unknown';
  const tone = mismatch
    ? 'border-[#e11d48]/70 bg-[#e11d48]/10 text-[#fb7185]'
    : result.success
    ? 'border-[#d9ff3f]/50 bg-[#d9ff3f]/5 text-[#d9ff3f]'
    : unknown
    ? 'border-[#fbbf24]/60 bg-[#fbbf24]/10 text-[#fbbf24]'
    : 'border-[#e11d48]/60 bg-[#e11d48]/10 text-[#fb7185]';
  const label = mismatch ? t.shell.ssh.statusMismatch : result.success ? t.shell.ssh.statusOk : unknown ? t.shell.ssh.statusVerify : t.shell.ssh.statusError;

  return (
    <div className={`p-3 border text-xs font-mono space-y-1.5 ${tone}`}>
      <div className="flex items-center justify-between font-bold">
        <span className="flex items-center gap-1.5">
          {result.success ? <ShieldCheck className="w-4 h-4" /> : <ShieldAlert className="w-4 h-4" />}
          {label}
        </span>
        <span className="text-[10px] opacity-70">{result.latencyMs}ms</span>
      </div>
      <div className="text-[11px] text-[#f2efe6]/80 break-words">{mismatch ? t.ssh.mismatchWarning : result.message}</div>
      {result.hostKeyFingerprint && result.hostKeyStatus !== 'trusted' && (
        <div className="space-y-1.5 pt-1">
          <div className="text-[10px] text-[#f2efe6] break-all select-all">
            {result.hostKeyAlgorithm} {result.hostKeyFingerprint}
          </div>
          <div className="text-[10px] opacity-80">{result.knownHostsMatch ? t.ssh.knownHostsMatch : t.ssh.knownHostsNoMatch}</div>
          {onTrust && (
            <Button size="sm" variant={mismatch ? 'danger' : 'secondary'} onClick={onTrust}>
              {t.ssh.trustBtn}
            </Button>
          )}
        </div>
      )}
      {result.serverVersion && <div className="text-[10px] opacity-70 truncate">{result.serverVersion}</div>}
    </div>
  );
};
