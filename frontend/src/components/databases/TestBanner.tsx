import React from 'react';
import { CheckCircle2, AlertTriangle } from 'lucide-react';
import { models } from '../../../wailsjs/go/models';
import { useI18n } from '../../i18n/LanguageContext';

export const TestBanner: React.FC<{ result: models.ConnectionTestResult }> = ({ result }) => {
  const { t } = useI18n();
  return (
    <div
      className={`p-3 border text-xs font-mono ${
        result.success ? 'border-[#d9ff3f]/50 bg-[#d9ff3f]/5 text-[#d9ff3f]' : 'border-[#e11d48]/60 bg-[#e11d48]/10 text-[#fb7185]'
      }`}
    >
      <div className="flex items-center gap-2 font-bold">
        {result.success ? <CheckCircle2 className="w-4 h-4" /> : <AlertTriangle className="w-4 h-4" />}
        <span>{result.success ? t.connections.testOk : t.connections.testError}</span>
        <span className="ml-auto text-[10px] opacity-70">{result.latencyMs}ms</span>
      </div>
      {result.message && <div className="mt-1 text-[11px] whitespace-pre-wrap text-[#f2efe6]/80">{result.message}</div>}
      {result.serverVersion && <div className="mt-1 text-[10px] text-[#a7a49c] truncate">{result.serverVersion}</div>}
    </div>
  );
};

export const failedTest = (message: string) =>
  models.ConnectionTestResult.createFrom({ success: false, message, serverVersion: '', latencyMs: 0 });
