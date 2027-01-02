import React, { useState } from 'react';
import { codeintel, coderepo } from '../../../wailsjs/go/models';
import { CodeFiles, CodeOutline } from '../../../wailsjs/go/main/App';
import { useI18n } from '../../i18n/LanguageContext';
import { ChevronRight, FileCode, FolderOpen } from '../../icons';
import { DeclarationList, Muted, QueryState, SnapshotNotice } from './parts';
import { useCodeQuery } from './useCodeQuery';

interface Props {
  selectionId: number;
  generation: number;
  selected?: coderepo.Declaration;
  onSelect: (declaration: coderepo.Declaration) => void;
  onRepositoryChanged: () => void;
}

const baseName = (path: string) => path.slice(path.lastIndexOf('/') + 1);

export const FilesPane: React.FC<Props> = ({ selectionId, generation, selected, onSelect, onRepositoryChanged }) => {
  const { t } = useI18n();
  const [folder, setFolder] = useState('');
  const [file, setFile] = useState('');
  const listing = useCodeQuery(`${generation}:${folder}`, () => CodeFiles(selectionId, folder), onRepositoryChanged);
  const outline = useCodeQuery(file ? `${generation}:${file}` : null, () => CodeOutline(selectionId, file), onRepositoryChanged);

  const open = (next: string) => {
    setFolder(next);
    setFile('');
  };
  const parts = folder ? folder.split('/') : [];
  const crumb = 'text-xs font-mono font-bold cursor-pointer text-fg-muted hover:text-accent';

  const row = (entry: codeintel.FileEntry) => (
    <li key={entry.path}>
      <button
        onClick={() => (entry.directory ? open(entry.path) : setFile(entry.path))}
        disabled={!!entry.omitted}
        className={`w-full flex items-center gap-2 px-2 py-1 text-left text-xs font-mono cursor-pointer disabled:cursor-default ${
          entry.path === file ? 'bg-surface-3 text-fg' : 'text-fg-muted hover:bg-surface-1 hover:text-fg'
        }`}
      >
        {entry.directory ? <FolderOpen className="w-3.5 h-3.5 shrink-0" /> : <FileCode className="w-3.5 h-3.5 shrink-0" />}
        <span className="min-w-0 flex-1 break-all">{baseName(entry.path)}</span>
        <span className={`text-[10px] shrink-0 ${entry.omitted || entry.partial ? 'text-warn' : 'text-fg-subtle'}`}>
          {entry.omitted
            ? t.code.omittedFile(entry.omitted)
            : entry.directory
              ? t.code.filesBelow(entry.files || 0)
              : t.code.declarationCount(entry.declarations || 0)}
          {entry.partial && ` · ${t.code.partialFile}`}
        </span>
      </button>
    </li>
  );

  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-center gap-1">
        <button className={crumb} onClick={() => open('')}>
          {t.code.rootFolder}
        </button>
        {parts.map((part, i) => (
          <React.Fragment key={i}>
            <ChevronRight className="w-3 h-3 text-fg-disabled" />
            <button className={crumb} onClick={() => open(parts.slice(0, i + 1).join('/'))}>
              {part}
            </button>
          </React.Fragment>
        ))}
      </div>
      <QueryState query={listing} />
      {listing.data && (
        <>
          <SnapshotNotice state={listing.data} />
          {listing.data.entries.length === 0 && <Muted>{t.code.folderEmpty}</Muted>}
          <ul>{listing.data.entries.map(row)}</ul>
          {listing.data.truncated && <Muted>{t.code.truncated}</Muted>}
        </>
      )}
      {file && (
        <div className="space-y-2 border-t border-border-subtle pt-3">
          <div className="text-[11px] font-mono font-bold text-fg break-all">{file}</div>
          <QueryState query={outline} />
          {outline.data && (
            <>
              <SnapshotNotice state={outline.data} />
              {outline.data.declarations.length === 0 && (
                <Muted>{outline.data.incomplete ? t.code.noResultsIncomplete : t.code.noDeclarations}</Muted>
              )}
              <DeclarationList rows={outline.data.declarations} selected={selected} onSelect={onSelect} />
              {outline.data.truncated && <Muted>{t.code.truncated}</Muted>}
            </>
          )}
        </div>
      )}
    </div>
  );
};
