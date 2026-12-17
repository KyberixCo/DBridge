import type { hardening } from '../../../wailsjs/go/models';

type Check = Pick<hardening.RuleCheck, 'kind' | 'argv' | 'glob' | 'regex'>;
type Draft = { kind: string; text: string };

export function checkDraft(check?: Check): Draft {
  if (check?.kind === 'forbidden_path') return { kind: check.kind, text: check.glob ?? '' };
  if (check?.kind === 'forbidden_diff') return { kind: check.kind, text: check.regex ?? '' };
  if (check?.kind === 'command') return { kind: check.kind, text: JSON.stringify(check.argv ?? []) };
  return { kind: '', text: '' };
}

export function parseCheckDraft({ kind, text }: Draft): { check?: Check; invalidArgv?: true } {
  if (kind === 'forbidden_path') return { check: { kind, glob: text } };
  if (kind === 'forbidden_diff') return { check: { kind, regex: text } };
  if (kind === 'command') {
    try {
      const argv: unknown = JSON.parse(text);
      if (Array.isArray(argv) && argv.every((arg) => typeof arg === 'string') && argv[0]?.trim()) {
        return { check: { kind, argv } };
      }
    } catch {
      // The editor reports the same validation message for malformed JSON and argv.
    }
    return { invalidArgv: true };
  }
  return { check: undefined };
}
