import React, { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { coderepo, main } from '../../../wailsjs/go/models';
import { CodeSelection, CodeSelectRepository } from '../../../wailsjs/go/main/App';
import { useI18n } from '../../i18n/LanguageContext';
import { FileCode, FolderOpen } from '../../icons';
import { Button } from '../ui/Button';
import { EmptyState } from '../ui/EmptyState';
import { InlineError } from '../ui/form';
import { PageHeader } from '../ui/PageHeader';
import { Tabs } from '../ui/Tabs';
import { DeclarationDetail } from './DeclarationDetail';
import { FilesPane } from './FilesPane';
import { Muted } from './parts';
import { SearchPane } from './SearchPane';
import { StatusPanel } from './StatusPanel';
import { CodeError, codeError } from './useCodeQuery';

type Tab = 'search' | 'files';

/** Everything shown about one selection. Keyed by it, so nothing survives a change. */
const RepositoryView: React.FC<{ selection: main.CodeRepositorySelection; onRepositoryChanged: () => void }> = ({
  selection,
  onRepositoryChanged,
}) => {
  const { t } = useI18n();
  const [tab, setTab] = useState<Tab>('search');
  const [generation, setGeneration] = useState(0); // Bumped to ask everything again.
  const [trail, setTrail] = useState<coderepo.Declaration[]>([]);
  const selected = trail[trail.length - 1];
  const select = (declaration: coderepo.Declaration) => setTrail((prev) => [...prev.slice(-49), declaration]);
  // Another declaration is read from its top, not where the last one was left.
  const detailPane = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    detailPane.current?.scrollTo(0, 0);
  }, [selected]);
  const pane = { selectionId: selection.id, generation, selected, onSelect: select, onRepositoryChanged };

  return (
    <>
      <StatusPanel
        selectionId={selection.id}
        root={selection.root}
        generation={generation}
        onRefresh={() => setGeneration((n) => n + 1)}
        onRepositoryChanged={onRepositoryChanged}
      />
      <div className="flex-1 flex min-h-0 border-t border-border-subtle">
        <div className="w-2/5 min-w-[18rem] shrink-0 border-r border-border-subtle flex flex-col min-h-0">
          <div className="px-4">
            <Tabs<Tab>
              items={[
                { id: 'search', label: t.code.tabSearch },
                { id: 'files', label: t.code.tabFiles },
              ]}
              value={tab}
              onChange={setTab}
            />
          </div>
          <div className="flex-1 overflow-y-auto p-4">
            <div className={tab === 'search' ? '' : 'hidden'}>
              <SearchPane {...pane} />
            </div>
            <div className={tab === 'files' ? '' : 'hidden'}>
              <FilesPane {...pane} />
            </div>
          </div>
        </div>
        <div ref={detailPane} className="flex-1 min-w-0 overflow-y-auto p-6 space-y-3">
          {trail.length > 1 && (
            <Button size="sm" variant="ghost" onClick={() => setTrail((prev) => prev.slice(0, -1))}>
              {t.code.back}
            </Button>
          )}
          {selected ? <DeclarationDetail {...pane} selected={selected} /> : <Muted>{t.code.pickDeclaration}</Muted>}
        </div>
      </div>
    </>
  );
};

export const CodePage: React.FC = () => {
  const { t } = useI18n();
  const [selection, setSelection] = useState<main.CodeRepositorySelection>();
  const [choosing, setChoosing] = useState(false);
  const [error, setError] = useState<CodeError>();

  // The backend owns the selection; ids only grow, so an older answer is ignored.
  const adopt = (next: main.CodeRepositorySelection) => setSelection((prev) => (prev && prev.id > next.id ? prev : next));
  const restore = () => {
    CodeSelection().then(adopt, (err) => setError(codeError(err)));
  };
  useEffect(restore, []);

  const choose = async () => {
    setChoosing(true);
    setError(undefined);
    try {
      adopt(await CodeSelectRepository());
    } catch (err) {
      setError(codeError(err));
    } finally {
      setChoosing(false);
    }
  };

  const chooseButton = (
    <Button variant="primary" icon={<FolderOpen className="w-3.5 h-3.5" />} onClick={choose} disabled={choosing}>
      {selection?.id ? t.code.change : t.code.choose}
    </Button>
  );

  return (
    <div className="h-full flex flex-col overflow-hidden">
      <PageHeader title={t.code.title} description={t.code.description} actions={selection?.id ? chooseButton : undefined} />
      {error && (
        <div className="px-8 pb-3">
          <InlineError message={error === 'canceled' ? t.code.canceled : t.code.errors[error]} />
        </div>
      )}
      {selection?.id ? (
        <RepositoryView key={selection.id} selection={selection} onRepositoryChanged={restore} />
      ) : (
        selection && (
          <div className="flex-1 flex items-center justify-center">
            <EmptyState
              icon={<FileCode className="w-10 h-10" />}
              title={t.code.emptyTitle}
              description={t.code.emptyDesc}
              action={chooseButton}
            />
          </div>
        )
      )}
    </div>
  );
};
