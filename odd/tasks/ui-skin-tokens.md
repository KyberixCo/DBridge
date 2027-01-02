# UI Skin Tokens (normalized)

Objective: make the desktop UI skin-ready — every color comes from a normalized semantic token, icons and fonts sit behind their own layers — so a skin can change color, iconography and fonts without touching features or the design essence (geometry, brutal shadows, grid, scanlines).

Branch: `refactor/ui-skin-tokens` (from `main` 7ecf1ef) · Delivery: ask-on-risk (no PR opened; push and PR stay human decisions) · Test runner: `cd frontend && npm run build` (tsc + vite), gates `npm run check:leaks` and `npm run check:tokens`; `go test ./...` must stay green; visual verification runs against the real Wails app.

## Specs

- **S1 — Visual fork, skin only.** User: "necesito que me ayudes a crear un fork visual de este proyecto, el asunto es que solo un skin de la app mantienen mismos features y diseño, como podria hacerlo?"
  - A skin changes color, iconography and fonts. Features and design (layout, spacing, geometry) stay identical.
- **S2 — Refactor first.** User: "entonces te propongo algo, primero hay que hacer un refactor de la UI para poder aplicar SKINS, los skins implican cambios de color, iconografia, fuentes, pero la esencia del diseño no tendria porque verse alterada. Te parece viable este primer paso?"
  - Step one is the UI refactor that makes skins possible. The design essence must not be altered by it.
- **S3 — Normalize, do not preserve every value.** User: "normaliza, quizas hay demasiado ruido en el codebase"
  - Collapse near-duplicate shades into a semantic scale instead of keeping the default skin pixel-identical. Every intentional color shift is listed and reviewed.
- **S4 — Verify remote state before branching.** User: "no, primero has fetch y verifica"
  - `git fetch` and verify before creating the branch; base the work on the real current `main`.
- **S5 — Assumptions (not requested explicitly; flagged so they can be overturned):**
  - The default skin keeps the current look except for the intentional normalizations of S3.
  - Icons keep the current Lucide set behind a semantic map; fonts keep the current stacks.
  - Out of skin scope: `border-radius: 0 !important`, the `3px 3px 0` brutal shadows, the background grid and the scanlines. A skin that can change those is a different design, not a skin.
  - Wails app identity (`wails.json` name and output filename, bundle id, window title, MCP server name) is not part of a skin; changing it is a product decision.

## Measurements (base 7ecf1ef, identical tree to d2bbd7b)

- 775 hex occurrences inside Tailwind arbitrary values, in 69 files, as 101 distinct `(modifier, utility, hex, opacity)` pairs.
- Utilities involved: `text` 446 uses / 18 hex, `border` 175 / 12, `bg` 144 / 25, `divide` 8 / 3, `accent` 2 / 1.
- 45 distinct hex values; 16 of them used exactly once; 21 distinct dark surfaces and 10 gray borders.
- 13 Tailwind palette escapes (`text-white` x8, `bg-black`, `text-black`, `bg-white`, `bg-black/75`); 8 `rgba()` literals.
- 2 hex inside arbitrary shadows (`components/atoms/TacticalButton.tsx:28-29`); 5 stray hex in `style.css` (lines 131, 136, 148, 204, 210).
- `frontend/src/App.css` (58 lines) is never imported. `frontend/src/assets/fonts/nunito-v16-latin-regular.woff2` + `OFL.txt` are referenced nowhere and there is no `@font-face`.
- Icons: `lucide-react` imported directly in 34 files, 54 distinct icons (40 in single-line imports, 14 in two multi-line ones), no central map, all `currentColor`.
- No frontend unit runner and no CI workflows in the repo.

## Token vocabulary (24 color tokens after T2)

- Surfaces: `--bg` #05090c · `--surface-1` #0c0c0c · `--surface-2` #121212 · `--surface-3` #171717 · `--accent-surface` #1c2e12 · `--accent-2-surface` #150a1e
- Borders: `--border-subtle` #1f1f1f · `--border` #2e2e2e · `--border-strong` #383838
- Text: `--fg` #f2efe6 · `--fg-muted` #a7a49c · `--fg-subtle` #706e68 · `--fg-disabled` #5a5a5a · `--fg-on-accent` #050505 · `--fg-on-danger` #ffffff
- Brand: `--accent` #d9ff3f · `--accent-hover` #e6ff7a · `--accent-2` #a855f7
- States: `--danger` #e11d48 · `--danger-soft` #fb7185 · `--warn` #fbbf24 · `--info` #38bdf8 · `--success` #00ea8d
- Overlay: `--overlay` rgba(0, 0, 0, 0.75)

## Intentional color shifts to review (S3)

| Old | New | Uses | Why |
| --- | --- | --- | --- |
| #262626 | #2e2e2e (`--border`) | 18 | second border gray, imperceptible on panels |
| #1a1a1a, #1e1e1e | #1f1f1f (`--border-subtle`) | 7 | three near-identical subtle borders |
| #4a4a4a | #383838 (`--border-strong`) | 1 | bright border used once |
| #080808, #0a0a0a, #0d0d0d, #0f0f0f, #101010 | #0c0c0c (`--surface-1`) | 25 | five shades within 4 RGB steps of the panel |
| #141414, #161616 | #171717 (`--surface-3`) | 8 | two shades between card and hover |
| #000000, `bg-black` | #050505 (`--bg`) | 5 | pure black next to the ink background |
| #737373 | #706e68 (`--fg-subtle`) | 1 | one-off gray |
| #383838, #2e2e2e as text | #5a5a5a (`--fg-disabled`) | 7 | ghost text tier |
| #f87171 | #fb7185 (`--danger-soft`) | 6 | two light reds |
| `text-white` on panels | #f2efe6 (`--fg`) | 8 | white next to paper |

## Tasks

| ID | Specs | Route | Status | Commit |
| --- | --- | --- | --- | --- |
| T1 | S1, S2, S3 | inline (`frontend/src/style.css`, gates, npm scripts) · Risk: item 6 (no test catches a visual regression) | done (build green; gates RED by design) | ad71651 |
| T2 | S1, S3 | inline codemod over `frontend/src/**` · Risk: item 6 | done (gates green, build green) | d2ca4d6 |
| T3 | S1, S2 | inline (icon indirection, 34 files) · Risk: item 6 | done (build green, gates green) | dc68ffc |
| T4 | S1, S2 | inline (font layer, `@font-face` infrastructure) · Risk: item 6 | done | db3294f |
| T5 | S1, S2 | inline (skin mechanism + proof skin) · Risk: item 6 | done (default + proof builds green) | 8cf215e |
| T6 | S3 | inline (user: "T6: si borra contenido huerfano"; dead `App.css` was removed in T2) · Risk: none | done | ad29c02 |

## Log

- **L1 (2026-12-16, user):** "necesito que me ayudes a crear un fork visual de este proyecto, el asunto es que solo un skin de la app mantienen mismos features y diseño, como podria hacerlo?"
- **L2 (2026-12-16, user):** "entonces te propongo algo, primero hay que hacer un refactor de la UI para poder aplicar SKINS, los skins implican cambios de color, iconografia, fuentes, pero la esencia del diseño no tendria porque verse alterada. Te parece viable este primer paso?"
- **L3 (2026-12-16, user):** "normaliza, quizas hay demasiado ruido en el codebase"
- **L4 (2026-12-16, user):** "no, primero has fetch y verifica"
- **L5:** Exploration found a real token layer in `style.css` (`@theme` + `:root`) that components bypass with arbitrary hex values; iconography and fonts are not tokenized at all. Viability confirmed with the numbers under Measurements.
- **L6:** `git fetch` showed the 9 stacked PRs already merged into `main` as `--no-ff` merges (#2 → #10, 21:46–21:53Z). `origin/main` = 7ecf1ef, tree identical to d2bbd7b, so every measurement taken on the stack tip still holds. The base approved as "stack tip" is now `main` itself; branch `refactor/ui-skin-tokens` created from `origin/main`.
- **L7:** Verification design, since there is no frontend test runner: (1) a codemod integrity check asserting that every replacement keeps the exact old value unless the pair is declared intentional, (2) a durable leak gate forbidding hex, `rgba()` and Tailwind palette classes outside the token file, (3) a token coverage gate failing on classes whose token does not exist in `@theme`, (4) `npm run build`, (5) visual review against the real Wails app. A browser harness is not viable as-is: the generated bridge calls `window['go']['main']['App']`, which throws outside Wails.
- **L8:** T1 committed as ad71651 (414 changed lines): 26 semantic tokens in `style.css` mapped through `@theme`, every internal reference renamed, gates `check:leaks` and `check:tokens` added with npm entry points, both READMEs document them. Evidence: `npm run build` green; `check:leaks` exit 1 with 799 leaks (hex 783, color-function 3, palette-class 13) in 70 files; `check:tokens` exit 1 with exactly the 13 palette escapes and no false positives. That RED is the contract for T2. Native assess on ad71651: risk `high` (configuration_change + escalated item 6), `review_due`; the lifecycle then required an explicit intended-untracked selection before offering START. That selection was presented and dismissed, so the native review of T1 is still pending; it was not invented.
- **L9:** T2 committed as d2ca4d6 (72 files, +515/-573): codemod with integrity check; the dry run aborted twice before applying, because `App.tsx:226` held two uppercase hex values (`#05090C`, `#E0E6ED`) that the case-sensitive grep missed. Discovery: the real app background is #05090c (root div) and the inherited default text was #E0E6ED, so `--bg` moved from #050505 to #05090c, `--info-surface` was dropped, the root div now uses `bg-bg text-fg`, and #050505 survives only as `--fg-on-accent`. Dead `App.css` removed. Gates green: `check:leaks` OK (0 leaks), `check:tokens` OK (24 tokens, all color utilities resolve); `npm run build` green. `TacticalButton` `hover:box-shadow-[...]` never emitted a rule and stays dead with its color literal tokenized. T3 next.
- **L10:** T3 committed as dc68ffc (38 files): `src/icons.ts` is the icon set boundary, exporting the 54 icons the app uses from one place; every component imports from it and `check:leaks` now fails on a direct `lucide-react` import outside that module. The first extraction counted 40 icons because the grep only read single-line imports; the build caught 14 more in the multi-line imports of `Sidebar.tsx` and `QueryStudioTab.tsx`. Build green, both gates green. T4 next.
- **L11:** T4 committed as db3294f: `--font-inter`/`--font-jetbrains` renamed to `--font-ui`/`--font-code`, the two values a skin overrides; `@theme` keeps mapping `--font-sans`/`--font-mono` to them, so no component changed. Build green, gates green.
- **L12:** T5 committed as 8cf215e: skins are build-time. `src/skins/<name>/{tokens.css,icons.ts}`; `@skin` alias in `vite.config.ts` resolves to `VITE_SKIN` (default `default`); `main.tsx` imports `@skin/tokens.css` after `style.css`; `src/icons.ts` re-exports `@skin/icons`; `tsconfig.json` maps `@skin/*` to the default skin for type-checking; `check:leaks` exempts `src/skins`. Proof skin (blue palette, system typefaces, 8 remapped glyphs) verified: default build emits only `--bg:#05090c`, `VITE_SKIN=proof` emits `--bg:#070b14` and `--accent:#38bdf8`, and the unminified proof bundle contains `HardDrive`. Still pending: T6 orphan Nunito decision, the native review blocked on the intended-untracked declaration, and a visual pass of either skin in the running app (not done; it opens a GUI window on your machine).
- **L13 (2026-12-16, user):** "T6: si borra contenido huerfano" → T6 committed as ad29c02: removed the four orphan assets nothing referenced — `nunito-v16-latin-regular.woff2` + `OFL.txt`, `logo-universal.png` and `public/favicon.png` (index.html only uses icon.png and favicon.ico). `frontend/src/assets` no longer exists. Build green, gates green, `go test ./...` green. T1–T6 are done on `refactor/ui-skin-tokens`; pending: native review (blocked on the intended-untracked declaration) and a visual pass in the running app.
