import React, { useEffect, useState } from 'react';
import { GetTraceRetention, SetTraceRetention } from '../../../wailsjs/go/main/App';
import { useI18n } from '../../i18n/LanguageContext';
import { Button } from '../ui/Button';
import { Field, InlineError, InlineNotice, inputClass } from '../ui/form';

const minDays = 1;
const maxDays = 3650;

export function TraceRetentionSection() {
  const { t } = useI18n();
  const labels = t.shell.trace.retention;
  const [days, setDays] = useState('');
  const [stored, setStored] = useState<number | null>(null);
  const [retry, setRetry] = useState(0);
  const [loadFailed, setLoadFailed] = useState(false);
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState(false);
  const [saveFailed, setSaveFailed] = useState(false);
  useEffect(() => {
    let ignore = false;
    GetTraceRetention().then(value => {
      if (ignore) return;
      setStored(value);
      setDays(String(value));
    }).catch(() => { if (!ignore) setLoadFailed(true); });
    return () => { ignore = true; };
  }, [retry]);

  const value = Number(days);
  const valid = Number.isInteger(value) && value >= minDays && value <= maxDays;

  async function save(event: React.FormEvent) {
    event.preventDefault();
    if (saving || stored === null || !valid || value === stored) return;
    setSaving(true);
    setSaved(false);
    setSaveFailed(false);
    try {
      await SetTraceRetention(value);
      setStored(value);
      setSaved(true);
    } catch { setSaveFailed(true); }
    finally { setSaving(false); }
  }

  return (
    <section className="space-y-3">
      <h3 className="text-sm font-mono font-black text-[#f2efe6]">{labels.title}</h3>
      <p className="text-xs font-mono text-[#a7a49c]">{labels.description}</p>
      {loadFailed ? (
        <>
          <InlineError message={labels.loadFailed} />
          <Button size="sm" onClick={() => { setLoadFailed(false); setRetry(previous => previous + 1); }}>{t.shell.common.refresh}</Button>
        </>
      ) : stored === null ? <p className="text-xs font-mono text-[#a7a49c]">{t.common.loading}</p> : (
        <form onSubmit={save} className="space-y-2">
          <div className="flex gap-2 items-end">
            <Field label={labels.days} className="w-36">
              <input type="number" required min={minDays} max={maxDays} step={1} className={inputClass} value={days} disabled={saving} onChange={event => {
                setDays(event.target.value);
                setSaved(false);
                setSaveFailed(false);
              }} />
            </Field>
            <Button type="submit" variant="primary" disabled={saving || !valid || value === stored}>{saving ? t.common.loading : t.common.save}</Button>
          </div>
          {valid && value < stored && <p className="text-xs font-mono text-[#fbbf24]">{labels.decreaseWarning}</p>}
          <div aria-live="polite" className="empty:hidden">
            {saved && <InlineNotice message={labels.saved} />}
            {saveFailed && <InlineError message={labels.saveFailed} />}
          </div>
        </form>
      )}
    </section>
  );
}
