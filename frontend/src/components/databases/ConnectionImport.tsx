import React, { useEffect, useState } from 'react';
import { FolderOpen, Check } from '../../icons';
import { models } from '../../../wailsjs/go/models';
import {
  SelectTNSFile,
  DetectTNSFiles,
  ParseTNSFile,
  SelectDBeaverFile,
  DetectDBeaverFiles,
  ParseDBeaverFile,
} from '../../../wailsjs/go/main/App';
import { Button } from '../ui/Button';
import { InlineError } from '../ui/form';
import { Select } from '../ui/Select';
import { useI18n } from '../../i18n/LanguageContext';

export type ImportSource = 'tns' | 'dbeaver';
type Updater = (prev: models.ConnectionProfile) => Partial<models.ConnectionProfile>;

interface Props {
  source: ImportSource;
  onApply: (updater: Updater) => void;
}

/** TNS / DBeaver import, extracted from the old connection modal. */
export const ConnectionImport: React.FC<Props> = ({ source, onApply }) => {
  const { t } = useI18n();
  const [detected, setDetected] = useState<string[]>([]);
  const [tnsEntries, setTnsEntries] = useState<models.TNSEntry[]>([]);
  const [dbeaverProfiles, setDbeaverProfiles] = useState<models.ConnectionProfile[]>([]);
  const [notice, setNotice] = useState('');
  const [error, setError] = useState('');
  const [tnsPick, setTnsPick] = useState('');
  const [dbeaverPick, setDbeaverPick] = useState('');

  useEffect(() => {
    const detect = source === 'tns' ? DetectTNSFiles : DetectDBeaverFiles;
    detect().then((files) => setDetected(files || [])).catch(() => {});
  }, [source]);

  const fail = (err: any) => setError(err?.message || String(err));

  const loadPath = async (path: string) => {
    setError('');
    try {
      if (source === 'tns') {
        const entries = await ParseTNSFile(path);
        setTnsEntries(entries || []);
        setNotice(t.modal.tnsAliasesLoaded((entries || []).length));
      } else {
        const profiles = await ParseDBeaverFile(path);
        setDbeaverProfiles(profiles || []);
        setNotice(t.modal.dbeaverConnsLoaded((profiles || []).length));
      }
    } catch (err) {
      fail(err);
    }
  };

  const browse = async () => {
    setError('');
    try {
      const file = await (source === 'tns' ? SelectTNSFile() : SelectDBeaverFile());
      if (file) await loadPath(file);
    } catch (err) {
      fail(err);
    }
  };

  const applyTns = (entry: models.TNSEntry) => {
    onApply((prev) => ({
      name: prev.name && prev.name !== 'localhost' ? prev.name : entry.alias,
      host: entry.host || prev.host,
      port: entry.port || 1521,
      isSid: entry.isSid,
      serviceName: entry.serviceName || (entry.isSid ? '' : prev.serviceName),
      sid: entry.sid || (entry.isSid ? prev.sid : ''),
      ssl: entry.ssl,
    }));
    setNotice(`${entry.alias} (${entry.isSid ? 'SID: ' + entry.sid : 'SERVICE: ' + entry.serviceName})`);
  };

  const applyDbeaver = (p: models.ConnectionProfile) => {
    onApply((prev) => ({
      name: p.name || prev.name,
      host: p.host || prev.host,
      port: p.port || 1521,
      isSid: p.isSid,
      serviceName: p.serviceName,
      sid: p.sid,
      username: p.username || prev.username,
      ssl: p.ssl,
    }));
    setNotice(`DBeaver: ${p.name} (${p.isSid ? 'SID: ' + p.sid : 'SERVICE: ' + p.serviceName})`);
  };

  return (
    <div className="space-y-3">
      <div className="flex items-center gap-3 flex-wrap">
        <Button size="sm" icon={<FolderOpen className="w-3.5 h-3.5" />} onClick={browse}>
          {source === 'tns' ? t.modal.tnsImportBtn : t.modal.dbeaverImportBtn}
        </Button>
        {detected.length > 0 && (
          <button
            type="button"
            onClick={() => loadPath(detected[0])}
            title={detected[0]}
            className="text-[11px] font-mono text-accent hover:underline cursor-pointer truncate max-w-[280px]"
          >
            {source === 'tns' ? `${t.modal.tnsDetectedLabel} ${detected[0].split('/').pop()}` : `${t.modal.dbeaverDetectedLabel} ${t.shell.databases.autoDetect}`}
          </button>
        )}
      </div>

      {source === 'tns' && tnsEntries.length > 0 && (
        <Select
          value={tnsPick}
          onChange={(alias) => {
            setTnsPick(alias);
            const entry = tnsEntries.find((x) => x.alias === alias);
            if (entry) applyTns(entry);
          }}
          placeholder={t.modal.tnsSelectAliasPlaceholder}
          className="w-full"
          menuClassName="w-full"
          options={tnsEntries.map((e) => ({
            value: e.alias,
            label: `${e.alias} → ${e.host}:${e.port} (${e.isSid ? `SID: ${e.sid}` : `SERVICE: ${e.serviceName}`})`,
          }))}
        />
      )}

      {source === 'dbeaver' && dbeaverProfiles.length > 0 && (
        <Select
          value={dbeaverPick}
          onChange={(id) => {
            setDbeaverPick(id);
            const p = dbeaverProfiles.find((x) => x.id === id);
            if (p) applyDbeaver(p);
          }}
          placeholder={t.modal.dbeaverSelectConnPlaceholder}
          className="w-full"
          menuClassName="w-full"
          options={dbeaverProfiles.map((p) => ({
            value: p.id,
            label: `${p.name} → ${p.host}:${p.port} (${p.isSid ? `SID: ${p.sid}` : `SERVICE: ${p.serviceName}`})`,
          }))}
        />
      )}

      <p className="text-[10px] font-mono text-fg-subtle">{source === 'tns' ? t.modal.tnsNotice : t.modal.dbeaverNotice}</p>
      {notice && (
        <div className="flex items-center gap-1.5 text-[11px] text-accent font-mono">
          <Check className="w-3 h-3 shrink-0" />
          <span>{notice}</span>
        </div>
      )}
      <InlineError message={error} />
    </div>
  );
};
