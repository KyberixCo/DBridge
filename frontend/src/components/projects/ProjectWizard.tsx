import React, { useState } from 'react';
import { hardening, models } from '../../../wailsjs/go/models';
import { Modal } from '../ui/Modal';
import { Button } from '../ui/Button';
import { Field, InlineError, inputClass } from '../ui/form';
import { errorMessage } from '../memory/ui';
import { useI18n } from '../../i18n/LanguageContext';
import { RootsEditor } from './RootsEditor';
import { ResourceLinks, LinkState } from './ResourceLinks';
import { saveProject, overlapMessage } from './projectModel';

interface Props {
  connections: models.ConnectionProfile[];
  sshProfiles: models.SSHProfile[];
  onClose: () => void;
  onCreated: (ws: hardening.Workspace) => void;
}

export const ProjectWizard: React.FC<Props> = ({ connections, sshProfiles, onClose, onCreated }) => {
  const { t } = useI18n();
  const c = t.shell.ctx.projects;
  const [step, setStep] = useState(0);
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [roots, setRoots] = useState<string[]>([]);
  const [links, setLinks] = useState<LinkState>({ connectionIds: [], sshProfileIds: [], defaultConnectionId: '' });
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const steps = [c.stepBasics, c.stepRepos, c.stepResources];
  const last = step === steps.length - 1;

  const next = () => {
    if (step === 0 && !name.trim()) {
      setError(c.nameRequired);
      return;
    }
    setError('');
    setStep(step + 1);
  };

  const create = async () => {
    setBusy(true);
    setError('');
    try {
      const saved = await saveProject(hardening.Workspace.createFrom({ id: '' }), { name: name.trim(), description, roots, ...links });
      onCreated(saved);
      onClose();
    } catch (e) {
      setError(overlapMessage(errorMessage(e), c.overlapHint));
      if (/overlaps/i.test(errorMessage(e))) setStep(1);
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal
      title={`${c.wizardTitle} · ${t.shell.common.stepOf(step + 1, steps.length)} · ${steps[step]}`}
      size="lg"
      onClose={onClose}
      footer={
        <div className="flex items-center justify-between">
          <Button variant="ghost" onClick={step === 0 ? onClose : () => setStep(step - 1)}>
            {step === 0 ? t.common.cancel : t.shell.common.back}
          </Button>
          {last ? (
            <Button variant="primary" disabled={busy} onClick={create}>{c.create}</Button>
          ) : (
            <Button variant="primary" onClick={next}>{t.shell.common.next}</Button>
          )}
        </div>
      }
    >
      {step === 0 && (
        <div className="space-y-3">
          <Field label={c.name}>
            <input className={inputClass} autoFocus value={name} onChange={(e) => setName(e.target.value)} />
          </Field>
          <Field label={c.descriptionLabel}>
            <input className={inputClass} value={description} onChange={(e) => setDescription(e.target.value)} />
          </Field>
        </div>
      )}
      {step === 1 && (
        <div className="space-y-2">
          <p className="text-[10px] text-fg-subtle">{c.reposHint}</p>
          <RootsEditor roots={roots} onChange={setRoots} onError={setError} />
        </div>
      )}
      {step === 2 && (
        <div className="space-y-3">
          <ResourceLinks connections={connections} sshProfiles={sshProfiles} value={links} onChange={setLinks} />
          <p className="text-[10px] text-fg-subtle">{c.skipResources}</p>
        </div>
      )}
      <InlineError message={error} />
    </Modal>
  );
};
