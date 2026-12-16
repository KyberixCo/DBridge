import React, { useCallback, useEffect, useState } from 'react';
import { memory } from '../../../wailsjs/go/models';
import {
  MemoryListProjects,
  MemorySelectProjectFolder,
  MemoryOpenProject,
  MemoryForgetProject,
} from '../../../wailsjs/go/main/App';
import { useI18n } from '../../i18n/LanguageContext';
import { ProjectList } from './ProjectList';
import { RepoMemoryPane } from './RepoMemoryPane';
import { InlineError, errorMessage } from './ui';

/** Registered repositories and their repo-layer memory (the original memory browser). */
export const RepositoriesBrowser: React.FC<{ projectRoots: string[] }> = ({ projectRoots }) => {
  const { t } = useI18n();
  const [repos, setRepos] = useState<memory.ProjectInfo[]>([]);
  const [selectedRoot, setSelectedRoot] = useState('');
  const [error, setError] = useState('');

  const load = useCallback(async () => {
    try {
      setRepos((await MemoryListProjects()) || []);
    } catch (e) {
      setError(errorMessage(e));
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const add = async () => {
    try {
      const folder = await MemorySelectProjectFolder();
      if (!folder) return;
      const info = await MemoryOpenProject(folder);
      await load();
      setSelectedRoot(info.root);
      setError('');
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  const forget = async (root: string) => {
    try {
      await MemoryForgetProject(root);
      if (root === selectedRoot) setSelectedRoot('');
      await load();
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  const inProject = projectRoots.some((r) => selectedRoot === r || selectedRoot.startsWith(r + '/') || selectedRoot.startsWith(r + '\\') || r.startsWith(selectedRoot + '/'));

  return (
    <div className="flex-1 flex min-h-0">
      <ProjectList projects={repos} selectedRoot={selectedRoot} onSelect={setSelectedRoot} onAdd={add} onForget={forget} />
      <div className="flex-1 flex flex-col min-w-0 min-h-0">
        {error && <div className="p-3"><InlineError message={error} /></div>}
        {!selectedRoot ? (
          <p className="p-6 text-xs font-mono text-[#a7a49c]">{t.memory.selectProject}</p>
        ) : (
          <RepoMemoryPane key={selectedRoot} root={selectedRoot} inProject={inProject} />
        )}
      </div>
    </div>
  );
};
