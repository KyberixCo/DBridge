import type { Translations } from '../../i18n/translations';

/** Backend errors from the OS vault start like "failed to save password in OS keychain: exit status 154". */
const KEYCHAIN_ERROR = /\bOS keychain\b/i;

/** Turns a thrown backend error into user-facing text, explaining vault failures in the UI language. */
export const errorText = (err: unknown, t: Translations): string => {
  const raw = typeof err === 'string' ? err : (err as { message?: string })?.message || String(err);
  return KEYCHAIN_ERROR.test(raw) ? `${t.common.keychainError} (${raw})` : raw;
};
