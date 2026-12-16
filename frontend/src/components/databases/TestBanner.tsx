import React from 'react';
import { CheckCircle2, AlertTriangle } from 'lucide-react';
import { models } from '../../../wailsjs/go/models';
import { useI18n } from '../../i18n/LanguageContext';

export const TestBanner: React.FC<{ result: models.ConnectionTestResult }> = ({ result }) => {
  const { t } = useI18n();
  return (
    <div
      className={`p-3 border text-xs font-mono ${
        result.success ? 'border-accent/50 bg-accent/5 text-accent' : 'border-danger/60 bg-danger/10 text-danger-soft'
      }`}
    >
      <div className="flex items-center gap-2 font-bold">
        {result.success ? <CheckCircle2 className="w-4 h-4" /> : <AlertTriangle className="w-4 h-4" />}
        <span>{result.success ? t.connections.testOk : t.connections.testError}</span>
        <span className="ml-auto text-[10px] opacity-70">{result.latencyMs}ms</span>
      </div>
      {result.message && <div className="mt-1 text-[11px] whitespace-pre-wrap text-fg/80">{result.message}</div>}
      {result.serverVersion && <div className="mt-1 text-[10px] text-fg-muted truncate">{result.serverVersion}</div>}
    </div>
  );
};

export const failedTest = (message: string) =>
  models.ConnectionTestResult.createFrom({ success: false, message, serverVersion: '', latencyMs: 0 });
