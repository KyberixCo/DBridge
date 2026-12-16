import { main, memory } from '../../../wailsjs/go/models';
import {
  MemoryList,
  MemoryGet,
  MemorySave,
  MemoryUpdate,
  MemorySetPinned,
  MemoryDelete,
  MemoryRestore,
  MemoryLayerList,
  MemoryLayerGet,
  MemoryLayerSave,
  MemoryLayerUpdate,
  MemoryLayerSetPinned,
  MemoryLayerDelete,
  MemoryLayerRestore,
  MemoryListInherited,
  MemoryContextChain,
} from '../../../wailsjs/go/main/App';

export type MemoryRow = memory.Observation & { layer?: string };

/** Uniform access to one memory store (repo, project or global layer) so views do not care which. */
export interface MemoryApi {
  /** Changes whenever the underlying store changes (resets selection). */
  key: string;
  /** Rows come from several layers (read-only snapshots; edit in the source layer). */
  inherited?: boolean;
  /** Repo layer only: legacy project/personal scope selector. */
  showScope: boolean;
  list: (input: memory.ListInput) => Promise<MemoryRow[]>;
  get: (id: number) => Promise<memory.ObservationDetail>;
  save: (input: memory.SaveInput) => Promise<memory.SaveResult>;
  update: (id: number, input: memory.UpdateInput) => Promise<memory.Observation>;
  setPinned: (id: number, pinned: boolean) => Promise<void>;
  remove: (id: number, hard: boolean) => Promise<void>;
  restore: (id: number) => Promise<void>;
  /** One layer up, when promotion applies. */
  promote?: { target: 'project' | 'global'; ref: main.MemoryLayerRef };
}

const noop = async (): Promise<never> => {
  throw new Error('read-only view');
};

export const repoApi = (root: string, inProject: boolean): MemoryApi => ({
  key: `repo:${root}`,
  showScope: true,
  list: (i) => MemoryList(root, i),
  get: (id) => MemoryGet(root, id),
  save: (i) => MemorySave(root, i),
  update: (id, i) => MemoryUpdate(root, id, i),
  setPinned: (id, p) => MemorySetPinned(root, id, p),
  remove: (id, hard) => MemoryDelete(root, id, hard),
  restore: (id) => MemoryRestore(root, id),
  promote: inProject ? { target: 'project', ref: main.MemoryLayerRef.createFrom({ level: 'repo', path: root, projectId: '' }) } : undefined,
});

export const layerApi = (ref: main.MemoryLayerRef): MemoryApi => ({
  key: `${ref.level}:${ref.projectId}:${ref.path}`,
  showScope: false,
  list: (i) => MemoryLayerList(ref, i),
  get: (id) => MemoryLayerGet(ref, id),
  save: (i) => MemoryLayerSave(ref, i),
  update: (id, i) => MemoryLayerUpdate(ref, id, i),
  setPinned: (id, p) => MemoryLayerSetPinned(ref, id, p),
  remove: (id, hard) => MemoryLayerDelete(ref, id, hard),
  restore: (id) => MemoryLayerRestore(ref, id),
  promote: ref.level === 'project' ? { target: 'global', ref } : undefined,
});

export const globalApi = () => layerApi(main.MemoryLayerRef.createFrom({ level: 'global', path: '', projectId: '' }));
export const projectApi = (projectId: string) =>
  layerApi(main.MemoryLayerRef.createFrom({ level: 'project', path: '', projectId }));

export const inheritedApi = (path: string, projectId: string, mismatch: string): MemoryApi => ({
  key: `inherited:${projectId}:${path}`,
  inherited: true,
  showScope: false,
  list: async (i) => {
    const rows = await MemoryListInherited(path, i);
    // Legacy overlapping roots may resolve to a different project. IDs are store-local.
    const chain = await MemoryContextChain(path);
    if (chain.project?.id !== projectId) throw new Error(mismatch);
    return rows;
  },
  get: noop,
  save: noop,
  update: noop,
  setPinned: noop,
  remove: noop,
  restore: noop,
});
