import React, { useEffect, useMemo, useState } from 'react';
import { hardening } from '../../../wailsjs/go/models';
import { MemoryListProjects } from '../../../wailsjs/go/main/App';
import { useI18n } from '../../i18n/LanguageContext';
import { Segmented } from '../ui/Segmented';
import { inputClass } from '../ui/form';
import { ObservationsView } from './ObservationsView';
import { RepoMemoryPane } from './RepoMemoryPane';
import { globalApi, inheritedApi, projectApi } from './api';

type Layer = 'inherited' | 'repo' | 'project' | 'global';

const within = (path: string, root: string) =>
  path === root || path.startsWith(root.replace(/[\\/]+$/, '') + '/') || path.startsWith(root.replace(/[\\/]+$/, '') + '\\');

/** Memory while a project context is selected: repo picker plus layer filter. */
export const ProjectMemoryView: React.FC<{ project: hardening.Workspace }> = ({ project }) => {
  const { t } = useI18n();
  const [registered, setRegistered] = useState<string[]>([]);
  const [choice, setRepo] = useState('');
  const [requestedLayer, setLayer] = useState<Layer>('inherited');

  useEffect(() => {
    MemoryListProjects()
      .then((ps) => setRegistered((ps || []).map((p) => p.root)))
      .catch(() => {});
  }, [project.id]);

  const repos = useMemo(() => {
    const roots = project.roots || [];
    const extra = registered.filter((r) => roots.some((root) => within(r, root)) && !roots.includes(r));
    return [...roots, ...extra];
  }, [project.roots, registered]);

  const repo = repos.includes(choice) ? choice : repos[0] || '';
  const hasRepo = !!repo;
  const layer = !hasRepo && (requestedLayer === 'repo' || requestedLayer === 'inherited')
    ? 'project' : requestedLayer;

  const api = useMemo(() => {
    if (layer === 'inherited') return inheritedApi(repo, project.id, t.shell.ctx.memory.contextMismatch);
    if (layer === 'project') return projectApi(project.id);
    return globalApi();
  }, [layer, repo, project.id, t]);

  const items: { id: Layer; label: string }[] = [
    ...(hasRepo ? [{ id: 'inherited' as Layer, label: t.shell.ctx.memory.layerInherited }, { id: 'repo' as Layer, label: t.shell.ctx.memory.layerRepo }] : []),
    { id: 'project', label: t.shell.ctx.memory.layerProject },
    { id: 'global', label: t.shell.ctx.memory.layerGlobal },
  ];

  return (
    <div className="flex-1 flex flex-col min-h-0">
      <div className="px-4 py-2.5 border-b border-[#2e2e2e] flex flex-wrap items-center gap-3">
        {repos.length > 0 ? (
          <label className="flex items-center gap-2 text-[11px] font-mono text-[#a7a49c]">
            {t.shell.ctx.memory.repoPicker}
            <select className={`${inputClass} !w-auto max-w-xs`} value={repo} onChange={(e) => setRepo(e.target.value)}>
              {repos.map((r) => (
                <option key={r} value={r}>{r}</option>
              ))}
            </select>
          </label>
        ) : (
          <span className="text-[11px] font-mono text-[#fbbf24]">{t.shell.ctx.memory.noRepoInProject}</span>
        )}
        <Segmented size="sm" items={items} value={layer} onChange={setLayer} />
        {layer === 'inherited' && <span className="text-[10px] font-mono text-[#706e68]">{t.shell.ctx.memory.inheritedHint}</span>}
      </div>
      {layer === 'repo' ? (
        <RepoMemoryPane key={repo} root={repo} inProject />
      ) : (
        <ObservationsView
          key={api.key}
          api={api}
          canCreate={layer !== 'inherited'}
          onChanged={() => {}}
        />
      )}
    </div>
  );
};
