import assert from 'node:assert/strict';
import test from 'node:test';
import { checkDraft, parseCheckDraft } from '../src/components/hardening/ruleCheckDraft.ts';

test('an unchanged rule draft preserves the check in the save payload', () => {
  for (const check of [
    { kind: 'forbidden_path', glob: '**/file name' },
    { kind: 'forbidden_diff', regex: '\\bDEBUG\\b' },
    { kind: 'command', argv: ['formatter', '', 'a b', 'literal ; argument'] },
  ]) {
    assert.deepEqual(parseCheckDraft(checkDraft(check)), { check });
  }
});

test('prompt-only explicitly clears an old check', () => {
  assert.deepEqual(parseCheckDraft(checkDraft()), { check: undefined });
  assert.deepEqual(parseCheckDraft({ kind: '', text: 'old content' }), { check: undefined });
});

test('a command must be an explicit, nonempty JSON string array', () => {
  for (const text of ['formatter --check', '[]', '[""]', '["formatter",42]']) {
    assert.deepEqual(parseCheckDraft({ kind: 'command', text }), { invalidArgv: true });
  }
});
