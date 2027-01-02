import { useEffect, useRef, useState } from 'react';

// Error codes returned by the bindings in app_code.go.
export type CodeError =
  | 'canceled'
  | 'repository_changed'
  | 'declaration_changed'
  | 'index_failed'
  | 'not_repository'
  | 'root_forbidden'
  | 'invalid_request'
  | 'failed';

const CODES: CodeError[] = [
  'canceled',
  'repository_changed',
  'declaration_changed',
  'index_failed',
  'not_repository',
  'root_forbidden',
  'invalid_request',
];

export const codeError = (err: unknown): CodeError => {
  const raw = typeof err === 'string' ? err : (err as { message?: string })?.message;
  return CODES.find((code) => code === raw) ?? 'failed';
};

export interface CodeQuery<T> {
  data?: T;
  error?: CodeError;
  loading: boolean;
  retry: () => void;
  /** Gives up on the request in flight; a late answer is then ignored. */
  cancel: () => void;
}

/**
 * Runs `fetch` whenever `key` changes (null means there is nothing to ask).
 * Only the answer to the newest request is ever returned: a superseded one, or
 * one that arrives after unmounting, is dropped.
 */
export function useCodeQuery<T>(key: string | null, fetch: () => Promise<T>, onRepositoryChanged: () => void): CodeQuery<T> {
  const [attempt, setAttempt] = useState(0);
  const request = key === null ? null : `${attempt}\n${key}`;
  const [answer, setAnswer] = useState<{ request: string; data?: T; error?: CodeError }>();
  // The latest closures, without making them reasons to ask again.
  const latest = useRef({ fetch, onRepositoryChanged });
  latest.current = { fetch, onRepositoryChanged };

  useEffect(() => {
    // A new request forgets the last answer: coming back to an earlier one
    // must ask again rather than show what the file used to hold.
    setAnswer(undefined);
    if (request === null) return;
    let current = true;
    latest.current.fetch().then(
      (data) => {
        // The first outcome of a request wins, so cancelling is final.
        if (current) setAnswer((prev) => (prev?.request === request ? prev : { request, data }));
      },
      (err) => {
        if (!current) return;
        const error = codeError(err);
        setAnswer((prev) => (prev?.request === request ? prev : { request, error }));
        if (error === 'repository_changed') latest.current.onRepositoryChanged();
      },
    );
    return () => {
      current = false;
    };
  }, [request]);

  const fresh = request !== null && answer?.request === request ? answer : undefined;
  return {
    data: fresh?.data,
    error: fresh?.error,
    loading: request !== null && !fresh,
    retry: () => setAttempt((n) => n + 1),
    cancel: () => {
      if (request !== null) setAnswer((prev) => (prev?.request === request ? prev : { request, error: 'canceled' }));
    },
  };
}
