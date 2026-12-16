import React, { useState } from 'react';
import { Activity, Trash2, X, ShieldCheck } from 'lucide-react';
import { PageHeader } from './ui/PageHeader';
import { Button } from './ui/Button';
import { Segmented } from './ui/Segmented';
import { EmptyState } from './ui/EmptyState';
import { StatusPill } from './ui/StatusPill';
import { Tabs } from './ui/Tabs';
import { inputClass } from './ui/form';
import { useConfirm } from './ui/ConfirmDialog';
import { models } from '../../wailsjs/go/models';
import { VerifyAuditLog, GetAuditLogDir } from '../../wailsjs/go/main/App';
import { useI18n } from '../i18n/LanguageContext';
import { TraceActivity } from './TraceActivity';

interface AuditTabProps {
  active: boolean;
  logs: models.AuditLogEntry[];
  onClearLogs: () => Promise<void>;
}

type TypeFilter = 'all' | 'database' | 'ssh' | 'memory' | 'app';

/** Which feature produced an audit entry. */
export const auditCategory = (entry: models.AuditLogEntry): TypeFilter | 'other' => {
  const tool = entry.toolName || '';
  if (tool.startsWith('mem_') || tool.startsWith('hardening_')) return 'memory';
  if (entry.kind === 'ssh') return 'ssh';
  if (entry.kind === 'mcp') return 'app';
  if (!entry.kind || entry.kind === 'oracle') return 'database';
  return 'other';
};

export const AuditTab: React.FC<AuditTabProps> = ({ active, logs, onClearLogs }) => {
  const { t } = useI18n();
  const labels = t.shell.trace;
  const [tab, setTab] = useState<'traces' | 'legacy'>('traces');
  return (
    <div className="h-full flex flex-col overflow-hidden">
      <PageHeader title={t.shell.nav.activity} />
      <div className="px-8 shrink-0">
        <Tabs value={tab} onChange={setTab} items={[
          { id: 'traces', label: labels.timeline },
          { id: 'legacy', label: labels.legacy },
        ]} />
      </div>
      <div className={`flex-1 min-h-0 ${tab === 'traces' ? 'flex flex-col' : 'hidden'}`}>
        <TraceActivity active={active && tab === 'traces'} />
      </div>
      <div className={`flex-1 min-h-0 ${tab !== 'legacy' ? 'hidden' : ''}`}>
        <LegacyAudit logs={logs} onClearLogs={onClearLogs} />
      </div>
    </div>
  );
};

const LegacyAudit: React.FC<Omit<AuditTabProps, 'active'>> = ({ logs, onClearLogs }) => {
  const { t } = useI18n();
  const { confirm, dialog } = useConfirm();
  const [typeFilter, setTypeFilter] = useState<TypeFilter>('all');
  const [filterStatus, setFilterStatus] = useState<'all' | 'allowed' | 'blocked'>('all');
  const [search, setSearch] = useState('');
  const [selectedEntry, setSelectedEntry] = useState<models.AuditLogEntry | null>(null);
  const [verification, setVerification] = useState<models.AuditVerification | null>(null);
  const [logDir, setLogDir] = useState('');

  React.useEffect(() => {
    GetAuditLogDir().then(setLogDir).catch(() => {});
  }, []);

  const handleVerify = async () => {
    try {
      setVerification(await VerifyAuditLog());
    } catch (err: any) {
      setVerification(models.AuditVerification.createFrom({ ok: false, problems: [err?.message || String(err)], files: [] }));
    }
  };

  const handleClear = async () => {
    const ok = await confirm({
      title: t.audit.clearLogsBtn,
      message: t.audit.confirmClear,
      confirmLabel: t.audit.clearLogsBtn,
      tone: 'danger',
    });
    if (ok) await onClearLogs();
  };

  const filteredLogs = logs.filter((log) => {
    if (typeFilter !== 'all' && auditCategory(log) !== typeFilter) return false;
    if (filterStatus === 'allowed' && !log.allowed) return false;
    if (filterStatus === 'blocked' && log.allowed) return false;
    if (search) {
      const q = search.toLowerCase();
      return (
        log.query?.toLowerCase().includes(q) ||
        log.toolName?.toLowerCase().includes(q) ||
        log.target?.toLowerCase().includes(q) ||
        log.clientInfo?.toLowerCase().includes(q)
      );
    }
    return true;
  });

  const totalBlocked = logs.filter((l) => !l.allowed).length;
  const totalAllowed = logs.filter((l) => l.allowed).length;

  const typeItems: { id: TypeFilter; label: string }[] = [
    { id: 'all', label: t.shell.activity.typeAll },
    { id: 'database', label: t.shell.activity.typeDatabase },
    { id: 'ssh', label: t.shell.activity.typeSsh },
    { id: 'memory', label: t.shell.activity.typeMemory },
    { id: 'app', label: t.shell.activity.typeApp },
  ];

  return (
    <div className="h-full flex flex-col overflow-hidden">
      <PageHeader
        title={t.shell.trace.legacy}
        description={t.audit.description}
        actions={
          <>
            <Button size="sm" onClick={handleVerify} icon={<ShieldCheck className="w-3.5 h-3.5" />}>
              {t.audit.verifyBtn}
            </Button>
            <Button size="sm" variant="danger" onClick={handleClear} icon={<Trash2 className="w-3.5 h-3.5" />}>
              {t.audit.clearLogsBtn}
            </Button>
          </>
        }
      />

      <div className="px-8 pb-3 space-y-2 shrink-0">
        {(verification || logDir) && (
          <div className="flex items-center justify-between gap-3 text-[10px] font-mono">
            <span className="text-[#706e68] truncate">
              {t.audit.persistedAt} <span className="text-[#a7a49c] select-all">{logDir || '—'}</span>
            </span>
            {verification && (
              <StatusPill tone={verification.ok ? 'ok' : 'danger'} title={(verification.problems || []).join('\n')}>
                {verification.ok ? t.audit.verifyOk(verification.entries, verification.sessions) : t.audit.verifyFail((verification.problems || []).length)}
              </StatusPill>
            )}
          </div>
        )}

        <div className="flex items-center justify-between gap-4 flex-wrap font-mono text-xs">
          <div className="flex items-center gap-4 flex-wrap">
            <Segmented size="sm" value={typeFilter} onChange={setTypeFilter} items={typeItems} />
            <Segmented
              size="sm"
              value={filterStatus}
              onChange={setFilterStatus}
              items={[
                { id: 'all', label: t.audit.filterAll(logs.length) },
                { id: 'allowed', label: t.audit.filterAllowed(totalAllowed) },
                { id: 'blocked', label: t.audit.filterBlocked(totalBlocked) },
              ]}
            />
          </div>
          <input
            type="text"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder={t.audit.searchPlaceholder}
            className={`${inputClass} w-72`}
          />
        </div>
      </div>

      {/* Main Table / Detail Split View */}
      <div className="flex-1 flex overflow-hidden px-8 pb-6 gap-4">
        {/* Table Area */}
        <div className="flex-1 overflow-auto border border-[#1f1f1f] bg-[#0a0a0a]">
          {filteredLogs.length === 0 ? (
            <EmptyState icon={<Activity className="w-8 h-8" />} title={t.audit.emptyLogs} />
          ) : (
            <table className="w-full text-left font-mono text-xs border-collapse">
              <thead className="bg-[#101010] sticky top-0 z-10 border-b border-[#2e2e2e]">
                <tr>
                  <th className="py-2 px-3 text-[#a7a49c] text-[10px] uppercase font-bold w-28">
                    {t.audit.colStatus}
                  </th>
                  <th className="py-2 px-3 text-[#a7a49c] text-[10px] uppercase font-bold w-40">
                    {t.audit.colTool}
                  </th>
                  <th className="py-2 px-3 text-[#a7a49c] text-[10px] uppercase font-bold w-28">
                    {t.audit.colClient}
                  </th>
                  <th className="py-2 px-3 text-[#f2efe6] text-[11px] font-bold">
                    {t.audit.colQuery}
                  </th>
                  <th className="py-2 px-3 text-[#a7a49c] text-[10px] uppercase font-bold w-20 text-right">
                    {t.audit.colLatency}
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[#2e2e2e]/50">
                {filteredLogs.map((entry) => {
                  const isSelected = selectedEntry?.id === entry.id;
                  return (
                    <tr
                      key={entry.id}
                      onClick={() => setSelectedEntry(entry)}
                      className={`cursor-pointer transition-colors ${
                        isSelected
                          ? 'bg-[#171717] text-white border-l-2 border-[#d9ff3f]'
                          : 'hover:bg-[#121212] text-[#f2efe6]'
                      }`}
                    >
                      <td className="py-2 px-3 whitespace-nowrap">
                        <StatusPill tone={entry.allowed ? 'ok' : 'danger'}>
                          {entry.allowed ? t.audit.statusAllowed : t.audit.statusBlocked}
                        </StatusPill>
                      </td>
                      <td className="py-2 px-3 whitespace-nowrap font-bold">
                        <span className={entry.kind === 'ssh' ? 'text-[#38bdf8]' : 'text-[#a855f7]'}>{entry.toolName}</span>
                        {entry.target && <div className="text-[9px] text-[#a7a49c] font-normal truncate max-w-[150px]">{entry.target}</div>}
                      </td>
                      <td className="py-2 px-3 text-[#a7a49c] text-[10px] whitespace-nowrap truncate max-w-[120px]">
                        {entry.clientInfo || t.shell.activity.unknownClient}
                      </td>
                      <td className="py-2 px-3 truncate max-w-md">
                        {entry.query || <span className="text-[#a7a49c] italic">{t.shell.common.empty}</span>}
                      </td>
                      <td className="py-2 px-3 text-right text-[10px] text-[#a7a49c] whitespace-nowrap">
                        {entry.executionMs}ms
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          )}
        </div>

        {/* Selected Entry Detail Drawer */}
        {selectedEntry && (
          <div className="w-96 border border-[#2e2e2e] bg-[#0c0c0c] flex flex-col font-mono text-xs">
            <div className="flex items-center justify-between p-3 border-b border-[#2e2e2e] bg-[#101010]">
              <span className="font-bold text-[#f2efe6] tracking-wider">
                // {t.audit.drawerTitle}
              </span>
              <button
                onClick={() => setSelectedEntry(null)}
                className="text-[#a7a49c] hover:text-[#f2efe6] cursor-pointer"
              >
                <X className="w-4 h-4" />
              </button>
            </div>

            <div className="p-4 space-y-4 overflow-y-auto flex-1">
              <div>
                <span className="eyebrow text-[10px]">{t.audit.colStatus}:</span>
                <div className="mt-1">
                  {selectedEntry.allowed ? (
                    <div className="p-2 border border-[#d9ff3f] bg-[#d9ff3f]/10 text-[#d9ff3f] font-bold">
                      ✓ {t.audit.statusAllowed}
                    </div>
                  ) : (
                    <div className="p-2 border border-[#e11d48] bg-[#e11d48]/10 text-[#fb7185] font-bold">
                      ✕ {t.audit.statusBlocked}
                    </div>
                  )}
                </div>
              </div>

              {selectedEntry.reason && (
                <div>
                  <span className="eyebrow text-[10px]">{t.audit.drawerReason}</span>
                  <div className="p-2 bg-[#121212] border border-[#2e2e2e] text-[#fb7185] text-[11px] mt-1">
                    {selectedEntry.reason}
                  </div>
                </div>
              )}

              <div>
                <span className="eyebrow text-[10px]">{t.audit.drawerTool}</span>
                <div className="text-[#a855f7] font-bold mt-1 text-sm">
                  {selectedEntry.toolName}
                </div>
              </div>

              <div>
                <span className="eyebrow text-[10px]">{t.audit.drawerSqlPayload}</span>
                <pre className="p-3 bg-[#000000] border border-[#2e2e2e] text-[#f2efe6] text-[11px] mt-1 whitespace-pre-wrap overflow-x-auto leading-relaxed scanlines max-h-56">
                  {selectedEntry.query}
                </pre>
              </div>

              {selectedEntry.error && (
                <div>
                  <span className="eyebrow text-[10px] text-[#fb7185]">{t.common.error}:</span>
                  <div className="p-2 bg-[#e11d48]/15 border border-[#e11d48] text-[#fb7185] text-[11px] mt-1 whitespace-pre-wrap">
                    {selectedEntry.error}
                  </div>
                </div>
              )}

              {selectedEntry.target && (
                <div>
                  <span className="eyebrow text-[10px]">{t.audit.drawerTarget}</span>
                  <div className="text-[#38bdf8] font-bold mt-1 break-all">{selectedEntry.target}</div>
                </div>
              )}

              {(selectedEntry.exitCode !== undefined && selectedEntry.exitCode !== null) && (
                <div className="grid grid-cols-2 gap-2 text-[10px] bg-[#050505] p-2.5 border border-[#2e2e2e]">
                  <div>
                    <span className="text-[#a7a49c]">{t.audit.drawerExit}</span>
                    <div className={`font-bold ${selectedEntry.exitCode === 0 ? 'text-[#d9ff3f]' : 'text-[#fb7185]'}`}>{selectedEntry.exitCode}</div>
                  </div>
                  <div>
                    <span className="text-[#a7a49c]">{t.audit.drawerOutput}</span>
                    <div className="text-[#f2efe6] font-bold">{selectedEntry.outputBytes || 0} B</div>
                  </div>
                  {selectedEntry.outputSha256 && (
                    <div className="col-span-2 text-[9px] text-[#a7a49c] break-all">sha256 {selectedEntry.outputSha256}</div>
                  )}
                </div>
              )}

              {selectedEntry.hash && (
                <div>
                  <span className="eyebrow text-[10px]">{t.audit.drawerHash}</span>
                  <div className="text-[9px] text-[#a7a49c] break-all mt-1">
                    #{selectedEntry.seq} · {selectedEntry.sessionId}
                    <br />
                    {selectedEntry.hash}
                  </div>
                </div>
              )}

              <div className="grid grid-cols-2 gap-2 text-[10px] bg-[#050505] p-2.5 border border-[#2e2e2e]">
                <div>
                  <span className="text-[#a7a49c]">{t.audit.colLatency}:</span>
                  <div className="text-[#f2efe6] font-bold">{selectedEntry.executionMs}ms</div>
                </div>
                <div>
                  <span className="text-[#a7a49c]">{t.audit.drawerClient}</span>
                  <div className="text-[#f2efe6] font-bold truncate">{selectedEntry.clientInfo}</div>
                </div>
              </div>
            </div>
          </div>
        )}
      </div>
      {dialog}
    </div>
  );
};
