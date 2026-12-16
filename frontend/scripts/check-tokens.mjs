#!/usr/bin/env node
/**
 * Token gate.
 *
 * Fails when a color utility class references a token that the `@theme` block of
 * src/style.css does not declare. Non-color utilities of the same prefixes
 * (sizes, widths, alignment, keywords) are allow-listed.
 *
 * Unused tokens are reported as a warning, not a failure.
 *
 * Usage: node scripts/check-tokens.mjs
 */
import { readFileSync, readdirSync } from 'node:fs';
import { join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('..', import.meta.url));
const srcDir = join(root, 'src');

const css = readFileSync(join(srcDir, 'style.css'), 'utf8');
const themeBlock = css.match(/@theme\s*\{([\s\S]*?)\n\}/);
if (!themeBlock) {
  console.error('check:tokens FAILED — no @theme block found in src/style.css');
  process.exit(2);
}
const tokens = new Set([...themeBlock[1].matchAll(/--color-([a-z0-9-]+)\s*:/g)].map((m) => m[1]));

const PREFIXES = [
  'bg', 'text', 'border', 'ring', 'outline', 'shadow', 'from', 'to', 'via',
  'fill', 'stroke', 'divide', 'placeholder', 'caret', 'accent', 'decoration',
];

const NON_COLOR = {
  bg: /^(?:transparent|current|inherit|none|auto|cover|contain|center|top|bottom|left|right|repeat|no-repeat|repeat-x|repeat-y|fixed|local|scroll|clip-\w+|origin-\w+|gradient-to-\w+|blend-\w+|opacity-\d+)$/,
  text: /^(?:xs|sm|base|lg|xl|2xl|3xl|4xl|5xl|6xl|7xl|8xl|9xl|left|center|right|justify|start|end|wrap|nowrap|balance|pretty|ellipsis|clip|uppercase|lowercase|capitalize|none|inherit|current|transparent)$/,
  border: /^(?:\d+|[trblxyse](?:-\d+)?|solid|dashed|dotted|double|hidden|none|collapse|separate|spacing-[\w.-]+|inherit|current|transparent)$/,
  ring: /^(?:\d+|inset|none|offset-[\w.-]+|inherit|current|transparent)$/,
  outline: /^(?:\d+|none|dashed|dotted|double|solid|hidden|offset-[\w.-]+|inherit|current|transparent)$/,
  shadow: /^(?:none|sm|md|lg|xl|2xl|inner|inherit|current|transparent)$/,
  from: /^(?:transparent|current|inherit)$/,
  to: /^(?:transparent|current|inherit)$/,
  via: /^(?:transparent|current|inherit)$/,
  fill: /^(?:none|current|transparent|inherit)$/,
  stroke: /^(?:none|current|transparent|inherit)$/,
  divide: /^(?:[xy](?:-\d+)?|reverse|solid|dashed|dotted|double|none|inherit|current|transparent)$/,
  placeholder: /^(?:transparent|current|inherit)$/,
  caret: /^(?:transparent|current|inherit)$/,
  accent: /^(?:auto|transparent|current|inherit)$/,
  decoration: /^(?:none|solid|dashed|dotted|double|wavy|\d+|auto|skip-ink-\w+|from-font|inherit|current|transparent)$/,
};

const CLASS = new RegExp(
  `\\b(?:[a-z-]+:)*(${PREFIXES.join('|')})-([a-z][a-z0-9-]*)(?:\\/\\d{1,3})?\\b`,
  'g',
);

function walk(dir) {
  const out = [];
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const full = join(dir, entry.name);
    if (entry.isDirectory()) out.push(...walk(full));
    else if (/\.(tsx?)$/.test(entry.name)) out.push(full);
  }
  return out;
}

const files = walk(srcDir);
const findings = [];
const used = new Set();

for (const file of files) {
  const rel = relative(root, file);
  const text = readFileSync(file, 'utf8');
  // Mask CSS var references (e.g. var(--border-strong) inside an arbitrary shadow
  // value) so the prefix regex does not mistake the variable name for a class.
  const scan = text.replace(/var\(--[a-z0-9-]+\)/g, (m) => ' '.repeat(m.length));
  for (const match of scan.matchAll(CLASS)) {
    const [, prefix, name] = match;
    if (NON_COLOR[prefix]?.test(name)) continue;
    if (tokens.has(name)) {
      used.add(name);
      continue;
    }
    const line = text.slice(0, match.index).split('\n').length;
    findings.push({ file: rel, line, value: match[0] });
  }
}

// A token also counts as used when style.css itself references its raw variable.
for (const token of tokens) {
  if (css.includes(`var(--${token})`)) used.add(token);
}

if (findings.length > 0) {
  const distinct = [...new Set(findings.map((f) => f.value))].sort();
  console.error(`check:tokens FAILED — ${findings.length} class(es) reference an undeclared token`);
  console.error(`  distinct: ${distinct.join(', ')}`);
  console.error('');
  for (const f of findings.slice(0, 40)) console.error(`  ${f.file}:${f.line} ${f.value}`);
  if (findings.length > 40) console.error(`  … and ${findings.length - 40} more`);
  process.exit(1);
}

const unused = [...tokens].filter((t) => !used.has(t)).sort();
console.log(`check:tokens OK — ${tokens.size} tokens declared, all color utilities resolve`);
if (unused.length > 0) {
  console.warn(`  warning: ${unused.length} token(s) not referenced yet: ${unused.join(', ')}`);
}
process.exit(0);
