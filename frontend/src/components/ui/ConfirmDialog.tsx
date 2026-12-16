import React, { useCallback, useRef, useState } from 'react';
import { Modal } from './Modal';
import { Button } from './Button';
import { inputClass } from './form';
import { useI18n } from '../../i18n/LanguageContext';

export interface ConfirmOptions {
  title: string;
  message?: string;
  confirmLabel?: string;
  tone?: 'default' | 'danger';
  /** When set, the user must type this exact text before confirming. */
  requireText?: string;
}

interface ConfirmDialogProps {
  options: ConfirmOptions;
  onConfirm: () => void;
  onCancel: () => void;
}

export const ConfirmDialog: React.FC<ConfirmDialogProps> = ({ options, onConfirm, onCancel }) => {
  const { t } = useI18n();
  const [typed, setTyped] = useState('');
  const ready = !options.requireText || typed.trim() === options.requireText;
  return (
    <Modal
      title={options.title}
      size="sm"
      onClose={onCancel}
      footer={
        <div className="flex justify-end gap-2">
          <Button variant="ghost" onClick={onCancel}>
            {t.common.cancel}
          </Button>
          <Button variant={options.tone === 'danger' ? 'danger' : 'primary'} disabled={!ready} onClick={onConfirm}>
            {options.confirmLabel || t.shell.common.confirm}
          </Button>
        </div>
      }
    >
      {options.message && <p className="text-[#a7a49c] leading-relaxed whitespace-pre-wrap">{options.message}</p>}
      {options.requireText && (
        <div className="space-y-1.5">
          <p className="text-[#a7a49c]">
            {t.shell.common.typeToConfirm} <code className="text-[#f2efe6] select-all">{options.requireText}</code>
          </p>
          <input
            autoFocus
            className={inputClass}
            value={typed}
            onChange={(e) => setTyped(e.target.value)}
            onKeyDown={(e) => e.key === 'Enter' && ready && onConfirm()}
          />
        </div>
      )}
    </Modal>
  );
};

/**
 * Promise based confirmation. Render `dialog` once in the component tree and
 * `await confirm({...})` where `window.confirm` used to be.
 */
export function useConfirm() {
  const [pending, setPending] = useState<ConfirmOptions | null>(null);
  const resolver = useRef<((v: boolean) => void) | null>(null);

  const confirm = useCallback(
    (options: ConfirmOptions) =>
      new Promise<boolean>((resolve) => {
        resolver.current = resolve;
        setPending(options);
      }),
    []
  );

  const settle = (value: boolean) => {
    resolver.current?.(value);
    resolver.current = null;
    setPending(null);
  };

  const dialog = pending ? (
    <ConfirmDialog options={pending} onConfirm={() => settle(true)} onCancel={() => settle(false)} />
  ) : null;

  return { confirm, dialog };
}
