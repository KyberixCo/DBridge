#!/usr/bin/env node
/**
 * Leak gate.
 *
 * Fails when a color literal or a Tailwind palette class appears outside the token
 * layer, or when a component imports the icon library directly instead of the icon
 * set boundary (src/icons.ts). The token layer is the `:root` block of src/style.css.
 * `.scanlines` is a declared design-essence exception and is masked before scanning.
 *
 * Usage: node scripts/check-leaks.mjs
 */
import { readFileSync, readdirSync } from 'node:fs';
import { join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('..', import.meta.url));
const srcDir = join(root, 'src');

const HEX = /#[0-9a-fA-F]{3,8}\b/g;
const FUNC = /\b(?:rgba?|hsla?)\s*\(/g;
const PALETTE =
  /\b(?:bg|text|border|ring|outline|shadow|from|to|via|fill|stroke|divide|placeholder|caret|accent|decoration)-(?:white|black|slate|gray|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose)(?:-\d{2,3})?(?:\/\d{1,3})?\b/g;
const ICON_IMPORT = /from\s+['"]lucide-react['"]/g;

function walk(dir) {
  const out = [];
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const full = join(dir, entry.name);
    if (entry.isDirectory()) out.push(...walk(full));
    else if (/\.(tsx?|css)$/.test(entry.name)) out.push(full);
  }
  return out;
}

/** Blank out allowed regions while preserving offsets and newlines. */
function blank(match) {
  return match.replace(/[^\n]/g, ' ');
}

function maskCss(text) {
  return text.replace(/:root\s*\{[^}]*\}/g, blank).replace(/\.scanlines\s*\{[^}]*\}/g, blank);
}

const findings = [];
const perFile = new Map();

for (const file of walk(srcDir)) {
  const rel = relative(root, file);
  let text = readFileSync(file, 'utf8');
  if (rel.endsWith('.css')) text = maskCss(text);

  const patterns = [
    [HEX, 'hex'],
    [FUNC, 'color-function'],
    [PALETTE, 'palette-class'],
  ];
  const isIconBoundary = rel.endsWith('src/icons.ts') || rel.includes('/skins/');
  if (!isIconBoundary) patterns.push([ICON_IMPORT, 'icon-import']);

  for (const [regex, kind] of patterns) {
    for (const match of text.matchAll(regex)) {
      const line = text.slice(0, match.index).split('\n').length;
      findings.push({ file: rel, line, kind, value: match[0] });
      perFile.set(rel, (perFile.get(rel) ?? 0) + 1);
    }
  }
}

if (findings.length === 0) {
  console.log('check:leaks OK — no color literals or palette classes outside the token layer');
  process.exit(0);
}

const byKind = findings.reduce((acc, f) => ((acc[f.kind] = (acc[f.kind] ?? 0) + 1), acc), {});
console.error(`check:leaks FAILED — ${findings.length} leak(s) outside the token layer`);
console.error(`  by kind: ${Object.entries(byKind).map(([k, v]) => `${k}=${v}`).join(' ')}`);
console.error(`  files: ${perFile.size}`);
console.error('');
for (const [file, count] of [...perFile.entries()].sort((a, b) => b[1] - a[1])) {
  console.error(`  ${String(count).padStart(4)}  ${file}`);
}
console.error('');
for (const f of findings.slice(0, 40)) {
  console.error(`  ${f.file}:${f.line} ${f.kind} ${f.value}`);
}
if (findings.length > 40) console.error(`  … and ${findings.length - 40} more`);
process.exit(1);
