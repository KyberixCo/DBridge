import React, { useEffect, useState } from 'react';
import { hardening, models } from '../../../wailsjs/go/models';
import { Button } from '../ui/Button';
import { Field, InlineError, InlineNotice, SectionLabel, inputClass } from '../ui/form';
import { errorMessage } from '../memory/ui';
import { useI18n } from '../../i18n/LanguageContext';
import { RootsEditor } from './RootsEditor';
import { AgentView } from './AgentView';
import { saveProject, overlapMessage } from './projectModel';

interface Props {
  project: hardening.Workspace;
  connections: models.ConnectionProfile[];
  sshProfiles: models.SSHProfile[];
  activeConnection: models.ConnectionProfile | null;
  securityPolicy: models.SecurityPolicy | null;
  onChanged: () => Promise<void> | void;
  onDelete: () => void;
}

export const ProjectOverviewTab: React.FC<Props> = ({ project, connections, sshProfiles, activeConnection, securityPolicy, onChanged, onDelete }) => {
  const { t } = useI18n();
  const c = t.shell.ctx.projects;
  const [name, setName] = useState(project.name);
  const [description, setDescription] = useState(project.description || '');
  const [roots, setRoots] = useState<string[]>(project.roots || []);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');

  useEffect(() => {
    setName(project.name);
    setDescription(project.description || '');
    setRoots(project.roots || []);
  }, [project]);

  const dirty = name !== project.name || description !== (project.description || '') || roots.join('\n') !== (project.roots || []).join('\n');

  const save = async () => {
    if (!name.trim()) {
      setError(c.nameRequired);
      return;
    }
    setBusy(true);
    setError('');
    setNotice('');
    try {
      await saveProject(project, { name: name.trim(), description, roots });
      await onChanged();
      setNotice(c.saved);
    } catch (e) {
      setError(overlapMessage(errorMessage(e), c.overlapHint));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="space-y-6 max-w-xl">
      <div className="space-y-3">
        <Field label={c.name}>
          <input className={inputClass} value={name} onChange={(e) => setName(e.target.value)} />
        </Field>
        <Field label={c.descriptionLabel}>
          <input className={inputClass} value={description} onChange={(e) => setDescription(e.target.value)} />
        </Field>
      </div>
      <div className="space-y-2">
        <SectionLabel>{c.repos}</SectionLabel>
        <p className="text-[10px] font-mono text-fg-subtle">{c.reposHint}</p>
        <RootsEditor roots={roots} onChange={setRoots} onError={setError} />
      </div>
      <InlineError message={error} />
      <InlineNotice message={notice} />
      <div className="flex items-center justify-between pt-3 border-t border-border-subtle">
        <Button variant="danger" onClick={onDelete}>{c.delete}</Button>
        <Button variant="primary" disabled={busy || !dirty} onClick={save}>{busy ? c.saving : c.save}</Button>
      </div>
      <AgentView project={project} connections={connections} sshProfiles={sshProfiles} activeConnection={activeConnection} securityPolicy={securityPolicy} />
    </div>
  );
};
