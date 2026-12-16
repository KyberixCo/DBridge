import React, { useEffect, useState } from 'react';
import { FolderOpen, Check } from 'lucide-react';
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
import { useI18n } from '../../i18n/LanguageContext';

export type ImportSource = 'tns' | 'dbeaver';
type Updater = (prev: models.ConnectionProfile) => Partial<models.ConnectionProfile>;

interface Props {
  source: ImportSource;
  onApply: (updater: Updater) => void;
}

const selectClass =
  'w-full bg-[#0f0f0f] border border-[#d9ff3f]/60 px-2.5 py-1.5 text-[#f2efe6] text-xs font-mono focus:outline-none cursor-pointer';

/** TNS / DBeaver import, extracted from the old connection modal. */
export const ConnectionImport: React.FC<Props> = ({ source, onApply }) => {
  const { t } = useI18n();
  const [detected, setDetected] = useState<string[]>([]);
  const [tnsEntries, setTnsEntries] = useState<models.TNSEntry[]>([]);
  const [dbeaverProfiles, setDbeaverProfiles] = useState<models.ConnectionProfile[]>([]);
  const [notice, setNotice] = useState('');
  const [error, setError] = useState('');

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
            className="text-[11px] font-mono text-[#d9ff3f] hover:underline cursor-pointer truncate max-w-[280px]"
          >
            {source === 'tns' ? `${t.modal.tnsDetectedLabel} ${detected[0].split('/').pop()}` : `${t.modal.dbeaverDetectedLabel} ${t.shell.databases.autoDetect}`}
          </button>
        )}
      </div>

      {source === 'tns' && tnsEntries.length > 0 && (
        <select
          defaultValue=""
          className={selectClass}
          onChange={(e) => {
            const entry = tnsEntries.find((x) => x.alias === e.target.value);
            if (entry) applyTns(entry);
          }}
        >
          <option value="" disabled>{t.modal.tnsSelectAliasPlaceholder}</option>
          {tnsEntries.map((e) => (
            <option key={e.alias} value={e.alias}>
              {e.alias} → {e.host}:{e.port} ({e.isSid ? `SID: ${e.sid}` : `SERVICE: ${e.serviceName}`})
            </option>
          ))}
        </select>
      )}

      {source === 'dbeaver' && dbeaverProfiles.length > 0 && (
        <select
          defaultValue=""
          className={selectClass}
          onChange={(e) => {
            const p = dbeaverProfiles.find((x) => x.id === e.target.value);
            if (p) applyDbeaver(p);
          }}
        >
          <option value="" disabled>{t.modal.dbeaverSelectConnPlaceholder}</option>
          {dbeaverProfiles.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name} → {p.host}:{p.port} ({p.isSid ? `SID: ${p.sid}` : `SERVICE: ${p.serviceName}`})
            </option>
          ))}
        </select>
      )}

      <p className="text-[10px] font-mono text-[#706e68]">{source === 'tns' ? t.modal.tnsNotice : t.modal.dbeaverNotice}</p>
      {notice && (
        <div className="flex items-center gap-1.5 text-[11px] text-[#d9ff3f] font-mono">
          <Check className="w-3 h-3 shrink-0" />
          <span>{notice}</span>
        </div>
      )}
      <InlineError message={error} />
    </div>
  );
};
