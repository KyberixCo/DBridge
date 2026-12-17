import React, { useEffect, useRef, useState } from 'react';
import { Activity, RefreshCw, ShieldCheck } from '../icons';
import { ListTraces, VerifyTraces } from '../../wailsjs/go/main/App';
import { models } from '../../wailsjs/go/models';
import { useI18n } from '../i18n/LanguageContext';
import { Button } from './ui/Button';
import { EmptyState } from './ui/EmptyState';
import { Field, InlineError, inputClass } from './ui/form';
import { Select } from './ui/Select';
import { StatusPill } from './ui/StatusPill';
import { TraceTimeline } from './TraceTimeline';
import { SessionCompliancePanel } from './SessionCompliancePanel';

const pageSize = 50;
const emptyFilters = { agent: '', project: '', tool: '', outcome: '', from: '', until: '' };
type FilterDraft = typeof emptyFilters;

// Take midnight in local time and advance by a calendar day across DST changes.
function dateBoundary(value: string, nextDay = false) {
  if (!value) return 0;
  const date = new Date(`${value}T00:00:00`);
  if (nextDay) date.setDate(date.getDate() + 1);
  return date.getTime();
}

type Query = Omit<FilterDraft, 'from' | 'until'> & { from: number; until: number; beforeId: number };
const initialQuery: Query = { ...emptyFilters, from: 0, until: 0, beforeId: 0 };

export function TraceActivity({ active }: { active: boolean }) {
  const { t, language } = useI18n();
  const labels = t.shell.trace;
  const [draft, setDraft] = useState(emptyFilters);
  const [query, setQuery] = useState(initialQuery);
  const [entries, setEntries] = useState<models.TraceEntry[]>([]);
  const [hasMore, setHasMore] = useState(false);
  const [openId, setOpenId] = useState<number | null>(null);
  const [loading, setLoading] = useState(true);
  const [listFailed, setListFailed] = useState(false);
  const generation = useRef(0);
  const [invalidDates, setInvalidDates] = useState(false);
  const [verification, setVerification] = useState<models.AuditVerification | null>(null);
  const [verifying, setVerifying] = useState(false);
  const [verifyFailed, setVerifyFailed] = useState(false);
  const [complianceReload, setComplianceReload] = useState(0);

  useEffect(() => {
    if (!active) {
      setQuery(previous => previous.beforeId ? { ...previous, beforeId: 0 } : previous);
      setEntries([]);
      setHasMore(false);
      setOpenId(null);
      setLoading(true);
      setListFailed(false);
      return;
    }
    let ignore = false;
    const request = generation.current;
    const currentRequest = () => !ignore && request === generation.current;
    ListTraces(models.TraceFilter.createFrom(query)).then(result => {
      if (!currentRequest()) return;
      const page = result ?? [];
      setEntries(current => query.beforeId ? [...current, ...page] : page);
      setHasMore(page.length === pageSize);
    }).catch(() => {
      if (currentRequest()) setListFailed(true);
    }).finally(() => {
      if (currentRequest()) setLoading(false);
    });
    return () => { ignore = true; };
  }, [active, query]);

  function load(next: Query) {
    generation.current++;
    setLoading(true);
    setListFailed(false);
    if (!next.beforeId) {
      setEntries([]);
      setHasMore(false);
      setOpenId(null);
      setComplianceReload((n) => n + 1);
    }
    setQuery(next);
  }

  function applyFilters(event: React.FormEvent) {
    event.preventDefault();
    const from = dateBoundary(draft.from);
    const until = dateBoundary(draft.until, true);
    const invalid = !Number.isFinite(from) || !Number.isFinite(until) || Boolean(draft.from && draft.until && from >= until);
    setInvalidDates(invalid);
    if (!invalid) load({ agent: draft.agent.trim(), project: draft.project.trim(), tool: draft.tool.trim(), outcome: draft.outcome, from, until, beforeId: 0 });
  }

  function change(field: keyof FilterDraft, value: string) {
    setDraft(previous => ({ ...previous, [field]: value }));
    if (field === 'from' || field === 'until') setInvalidDates(false);
  }

  async function verify() {
    setVerifying(true);
    setVerifyFailed(false);
    setVerification(null);
    try { setVerification(await VerifyTraces()); }
    catch { setVerifyFailed(true); }
    finally { setVerifying(false); }
  }

  return (
    <>
      <div className="px-8 pt-4 pb-3 space-y-3 shrink-0">
        <div className="flex items-start justify-between gap-3 flex-wrap">
          <p className="max-w-xl text-xs leading-relaxed font-mono text-fg-muted">{labels.description}</p>
          <div className="flex gap-2">
            <Button size="sm" disabled={loading} onClick={() => load({ ...query, beforeId: 0 })} icon={<RefreshCw className="w-3.5 h-3.5" />}>
              {t.shell.common.refresh}
            </Button>
            <Button size="sm" disabled={verifying} onClick={verify} icon={<ShieldCheck className="w-3.5 h-3.5" />}>
              {t.audit.verifyBtn}
            </Button>
          </div>
        </div>
        <form className="grid grid-cols-2 lg:grid-cols-3 xl:grid-cols-6 gap-2" onSubmit={applyFilters} aria-label={labels.filters}>
          {(['agent', 'project', 'tool'] as const).map(field => (
            <Field key={field} label={labels[field]}>
              <input className={inputClass} value={draft[field]} onChange={event => change(field, event.target.value)} />
            </Field>
          ))}
          <Field label={labels.outcome}>
            <Select
              value={draft.outcome}
              onChange={(value) => change('outcome', value)}
              className="w-full"
              options={[
                { value: '', label: t.common.all },
                ...Object.entries(labels.outcomes).map(([value, name]) => ({ value, label: name })),
              ]}
            />
          </Field>
          {(['from', 'until'] as const).map(field => (
            <Field key={field} label={labels[field]}>
              <input type="date" className={`${inputClass} [color-scheme:dark]`} value={draft[field]} onChange={event => change(field, event.target.value)} />
            </Field>
          ))}
          <div className="col-span-full flex gap-2">
            <Button size="sm" type="submit">{labels.applyFilters}</Button>
            <Button size="sm" variant="ghost" onClick={() => {
              setDraft(emptyFilters);
              setInvalidDates(false);
              load({ ...initialQuery });
            }}>{t.common.clear}</Button>
          </div>
        </form>
        {invalidDates && <InlineError message={labels.invalidDates} />}
        <div aria-live="polite" className="font-mono text-xs text-fg-muted empty:hidden">
          {verifying && t.common.loading}
          {verifyFailed && <InlineError message={labels.verifyFailed} />}
          {verification && (
            <div className="flex items-center gap-2 flex-wrap">
              <StatusPill tone={verification.ok ? 'ok' : 'danger'}>
                {verification.ok ? labels.verified(verification.entries) : t.audit.verifyFail(verification.problems?.length ?? 0)}
              </StatusPill>
              <span>{new Date(verification.verifiedAt).toLocaleString(language)}</span>
              {!!verification.problems?.length && <ul className="w-full max-h-24 overflow-auto break-words select-text">{verification.problems.map((problem, index) => <li key={index}>{problem}</li>)}</ul>}
            </div>
          )}
        </div>
      </div>
      <div className="min-h-0 flex-1 overflow-auto px-8 pb-6 space-y-4" aria-busy={loading}>
        <SessionCompliancePanel refreshKey={complianceReload} active={active} />
        {listFailed && <InlineError message={labels.listFailed} />}
        {!entries.length && !listFailed && <EmptyState icon={<Activity className="w-6 h-6" />} title={loading ? t.common.loading : labels.empty} />}
        <TraceTimeline entries={entries} openId={openId} onToggle={id => setOpenId(current => current === id ? null : id)} />
        {hasMore && <Button className="mt-3" size="sm" disabled={loading} onClick={() => load({ ...query, beforeId: entries[entries.length - 1].id })}>
          {loading ? t.common.loading : labels.older}
        </Button>}
      </div>
    </>
  );
}
