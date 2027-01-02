import React, { useState } from 'react';
import { coderepo } from '../../../wailsjs/go/models';
import { CodeSearch } from '../../../wailsjs/go/main/App';
import { useI18n } from '../../i18n/LanguageContext';
import { Search } from '../../icons';
import { Button } from '../ui/Button';
import { inputClass } from '../ui/form';
import { DeclarationList, Muted, QueryState, SnapshotNotice } from './parts';
import { useCodeQuery } from './useCodeQuery';

interface Props {
  selectionId: number;
  generation: number;
  selected?: coderepo.Declaration;
  onSelect: (declaration: coderepo.Declaration) => void;
  onRepositoryChanged: () => void;
}

export const SearchPane: React.FC<Props> = ({ selectionId, generation, selected, onSelect, onRepositoryChanged }) => {
  const { t } = useI18n();
  const [text, setText] = useState('');
  const [submitted, setSubmitted] = useState({ text: '', times: 0 });
  const query = useCodeQuery(
    submitted.text ? `${generation}:${submitted.times}:${submitted.text}` : null,
    () => CodeSearch(selectionId, submitted.text),
    onRepositoryChanged,
  );
  const results = query.data;

  return (
    <div className="space-y-3">
      <form
        className="flex gap-2"
        onSubmit={(e) => {
          e.preventDefault();
          setSubmitted((prev) => ({ text: text.trim(), times: prev.times + 1 }));
        }}
      >
        <input
          className={inputClass}
          value={text}
          onChange={(e) => setText(e.target.value)}
          placeholder={t.code.searchPlaceholder}
          aria-label={t.code.searchPlaceholder}
          spellCheck={false}
        />
        <Button type="submit" size="sm" icon={<Search className="w-3 h-3" />} disabled={!text.trim()}>
          {t.code.search}
        </Button>
      </form>
      {!submitted.text && <Muted>{t.code.searchHint}</Muted>}
      <QueryState query={query} />
      {results && (
        <>
          <SnapshotNotice state={results} />
          {results.declarations.length === 0 && <Muted>{results.incomplete ? t.code.noResultsIncomplete : t.code.noResults}</Muted>}
          <DeclarationList rows={results.declarations} selected={selected} onSelect={onSelect} />
          {results.truncated && <Muted>{t.code.truncated}</Muted>}
        </>
      )}
    </div>
  );
};
