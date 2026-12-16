import React, { useState } from 'react';
import { CheckCircle2, XCircle, Plus, X, RotateCcw, Save, Lock } from 'lucide-react';
import { PageHeader } from './ui/PageHeader';
import { Button } from './ui/Button';
import { Collapsible } from './ui/Collapsible';
import { SectionLabel, Checkbox, inputClass, textareaClass } from './ui/form';
import { models } from '../../wailsjs/go/models';
import { ValidateQueryTest } from '../../wailsjs/go/main/App';
import { useI18n } from '../i18n/LanguageContext';

interface SecurityTabProps {
  policy: models.SecurityPolicy;
  onSavePolicy: (policy: models.SecurityPolicy) => Promise<void>;
}

export const SecurityTab: React.FC<SecurityTabProps> = ({ policy, onSavePolicy }) => {
  const { t } = useI18n();
  const [currentPolicy, setCurrentPolicy] = useState<models.SecurityPolicy>(
    models.SecurityPolicy.createFrom({
      ...policy,
      blockedKeywords: [...(policy.blockedKeywords || [])],
    })
  );

  const [newKeyword, setNewKeyword] = useState('');
  const [isSaving, setIsSaving] = useState(false);
  const [saveSuccess, setSaveSuccess] = useState(false);

  // Live validator playground state
  const [testQuery, setTestQuery] = useState(
    'SELECT id, name FROM employees WHERE status = \'ACTIVE\''
  );
  const [testResult, setTestResult] = useState<{ allowed: boolean; reason: string } | null>(null);

  const handleAddKeyword = () => {
    const kw = newKeyword.trim().toUpperCase();
    if (!kw) return;
    if (!currentPolicy.blockedKeywords.includes(kw)) {
      setCurrentPolicy((prev) =>
        models.SecurityPolicy.createFrom({
          ...prev,
          blockedKeywords: [...prev.blockedKeywords, kw],
        })
      );
    }
    setNewKeyword('');
  };

  const handleRemoveKeyword = (kwToRemove: string) => {
    setCurrentPolicy((prev) =>
      models.SecurityPolicy.createFrom({
        ...prev,
        blockedKeywords: prev.blockedKeywords.filter((k) => k !== kwToRemove),
      })
    );
  };

  const handleResetDefaults = () => {
    setCurrentPolicy(
      models.SecurityPolicy.createFrom({
        mode: 'read_only',
        blockedKeywords: [
          'INSERT', 'UPDATE', 'DELETE', 'DROP', 'ALTER',
          'TRUNCATE', 'CREATE', 'GRANT', 'REVOKE', 'MERGE',
          'RENAME', 'EXEC', 'EXECUTE',
        ],
        allowPlsql: false,
        maxRows: 500,
      })
    );
  };

  const handleSave = async () => {
    setIsSaving(true);
    setSaveSuccess(false);
    try {
      await onSavePolicy(currentPolicy);
      setSaveSuccess(true);
      setTimeout(() => setSaveSuccess(false), 3000);
    } catch (err) {
      console.error(err);
    } finally {
      setIsSaving(false);
    }
  };

  const handleRunValidationTest = async () => {
    try {
      const res = await ValidateQueryTest(testQuery);
      setTestResult({ allowed: res.allowed, reason: res.reason });
    } catch (err: any) {
      setTestResult({ allowed: false, reason: err?.message || String(err) });
    }
  };

  const modeCard = (id: 'read_only' | 'permissive', label: string, desc: string, tone: string, active: boolean) => (
    <button
      type="button"
      onClick={() => setCurrentPolicy((p) => models.SecurityPolicy.createFrom({ ...p, mode: id }))}
      className={`text-left p-3.5 border cursor-pointer transition-colors ${active ? tone : 'border-[#262626] hover:border-[#383838]'}`}
    >
      <div className="font-mono text-xs font-bold text-[#f2efe6]">{label}</div>
      <p className="text-[11px] font-mono text-[#706e68] leading-relaxed mt-1">{desc}</p>
    </button>
  );

  return (
    <div className="h-full flex flex-col overflow-hidden">
      <PageHeader
        title={t.security.title}
        description={t.security.description}
        actions={
          <>
            <Button variant="ghost" onClick={handleResetDefaults} icon={<RotateCcw className="w-3.5 h-3.5" />}>
              {t.security.resetDefaultsBtn}
            </Button>
            <Button variant="primary" onClick={handleSave} disabled={isSaving} icon={<Save className="w-3.5 h-3.5" />}>
              {isSaving ? t.security.savingPolicyBtn : t.security.savePolicyBtn}
            </Button>
          </>
        }
      />

      <div className="flex-1 overflow-y-auto border-t border-[#1f1f1f]">
        <div className="max-w-3xl px-8 py-6 space-y-8">
          {saveSuccess && (
            <div className="p-2.5 bg-[#d9ff3f]/10 border border-[#d9ff3f]/50 text-[#d9ff3f] font-mono text-xs flex items-center gap-2">
              <CheckCircle2 className="w-4 h-4" />
              <span className="font-bold">{t.security.savedSuccess}</span>
            </div>
          )}

          <section className="space-y-3">
            <SectionLabel>{t.security.policyModeTitle}</SectionLabel>
            <p className="text-xs font-mono text-[#a7a49c]">{t.security.policyModeDesc}</p>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
              {modeCard('read_only', t.security.modeReadOnly, t.security.modeReadOnlyDesc, 'border-[#d9ff3f] bg-[#d9ff3f]/5', currentPolicy.mode === 'read_only')}
              {modeCard(
                'permissive',
                t.security.modePermissive,
                t.security.modePermissiveDesc,
                'border-[#e11d48] bg-[#e11d48]/5',
                currentPolicy.mode === 'permissive' || currentPolicy.mode === 'full'
              )}
            </div>
          </section>

          <section className="space-y-3">
            <div className="flex items-center justify-between">
              <SectionLabel>{t.security.blockedKeywordsTitle}</SectionLabel>
              <span className="text-[10px] font-mono text-[#706e68]">{currentPolicy.blockedKeywords.length}</span>
            </div>
            <p className="text-xs font-mono text-[#a7a49c]">{t.security.blockedKeywordsDesc}</p>
            <div className="flex flex-wrap gap-2 min-h-[44px]">
              {currentPolicy.blockedKeywords.map((kw) => (
                <span
                  key={kw}
                  className="inline-flex items-center gap-1.5 px-2 py-1 text-xs font-mono font-bold bg-[#121212] text-[#fb7185] border border-[#e11d48]/30"
                >
                  <Lock className="w-2.5 h-2.5 text-[#e11d48]" />
                  <span>{kw}</span>
                  <button onClick={() => handleRemoveKeyword(kw)} className="hover:text-white transition-colors cursor-pointer ml-1" title={t.common.delete}>
                    <X className="w-3 h-3" />
                  </button>
                </span>
              ))}
            </div>
            <div className="flex items-center gap-2">
              <input
                type="text"
                value={newKeyword}
                onChange={(e) => setNewKeyword(e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && handleAddKeyword()}
                placeholder={t.security.addKeywordPlaceholder}
                className={`${inputClass} flex-1 uppercase`}
              />
              <Button onClick={handleAddKeyword} icon={<Plus className="w-3.5 h-3.5" />}>
                {t.security.addBtn}
              </Button>
            </div>
          </section>

          <section className="space-y-4">
            <SectionLabel>{t.security.plsqlSwitchTitle}</SectionLabel>
            <Checkbox
              checked={currentPolicy.allowPlsql}
              onChange={(v) => setCurrentPolicy((p) => models.SecurityPolicy.createFrom({ ...p, allowPlsql: v }))}
              label={t.security.plsqlSwitchTitle}
              hint={t.security.plsqlSwitchDesc}
            />
            <label className="block space-y-1 max-w-xs">
              <span className="text-xs font-mono font-bold text-[#f2efe6]">{t.security.maxRowsTitle}</span>
              <input
                type="number"
                value={currentPolicy.maxRows}
                onChange={(e) => setCurrentPolicy((p) => models.SecurityPolicy.createFrom({ ...p, maxRows: parseInt(e.target.value) || 100 }))}
                min={10}
                max={5000}
                className={inputClass}
              />
              <span className="block text-[10px] font-mono text-[#706e68]">{t.security.maxRowsDesc}</span>
            </label>
          </section>

          <Collapsible title={t.shell.policies.testStatement} description={t.security.validatorDesc}>
            <textarea
              value={testQuery}
              onChange={(e) => setTestQuery(e.target.value)}
              placeholder={t.security.testQueryPlaceholder}
              rows={4}
              className={textareaClass}
            />
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-3 text-[11px] font-mono">
                <button type="button" onClick={() => setTestQuery('DELETE FROM EMPLOYEES WHERE ID = 10')} className="text-[#fb7185] hover:underline cursor-pointer">
                  {t.shell.policies.sampleDelete}
                </button>
                <button type="button" onClick={() => setTestQuery('SELECT * FROM DUAL')} className="text-[#d9ff3f] hover:underline cursor-pointer">
                  {t.shell.policies.sampleSelect}
                </button>
              </div>
              <Button onClick={handleRunValidationTest}>{t.security.testQueryBtn}</Button>
            </div>
            {testResult && (
              <div
                className={`p-3 border font-mono text-xs ${
                  testResult.allowed ? 'border-[#d9ff3f]/50 bg-[#d9ff3f]/5 text-[#d9ff3f]' : 'border-[#e11d48]/60 bg-[#e11d48]/10 text-[#fb7185]'
                }`}
              >
                <div className="flex items-center gap-1.5 font-bold">
                  {testResult.allowed ? <CheckCircle2 className="w-4 h-4" /> : <XCircle className="w-4 h-4" />}
                  <span>{testResult.allowed ? t.security.queryPermitted : t.security.queryBlocked}</span>
                </div>
                {testResult.reason && <div className="text-[11px] opacity-90 mt-1">{testResult.reason}</div>}
              </div>
            )}
          </Collapsible>
        </div>
      </div>
    </div>
  );
};
