# Branded Skins

Objective: make the app name and window presentation part of the skin contract (a `skin.json` per skin, build script and ldflags), and add the `sdevtool` skin that follows the light enterprise design system from the reference document: red primary action colour, white surfaces on a light grey canvas, Inter, rounded controls and flat surfaces.

Branch: `refactor/ui-skin-tokens` (continues the skin work) · Delivery: ask-on-risk (no PR opened) · Test runners: `go test ./...`, `cd frontend && npm run build`, `npm run check:leaks`, `npm run check:tokens`.

## Specs

- **S1 — Implement the reference design system and support branded builds.** User (sanitized per S2): implement a theme from the provided reference document; "la app tambien soportar en la configuracion y en diseño la capacidad de crear un build".
  - The untracked reference document (never committed, never referenced in code) defines an enterprise design system: red primary action colour, ink/secondary text, light surfaces, semantic success/warning/error/info, Inter typography, 4–8px control radii, 24px primary buttons, minimal shadows, no decorative grid or scanlines.
  - A build can be created with its own configuration and design: the app name, window title, window background/theme, binary name and MCP server name come from the active skin.
- **S2 — The institution's name must not appear anywhere.** User (sanitized): the institution's name, in any form, must not appear anywhere in the project.
  - Neither form of the name appears in code, comments, filenames, identifiers, docs, commit messages or built artifacts. The input document is untracked, never referenced and never committed. This overrides the verbatim-quote logging rule: this log paraphrases instead of quoting.
- **S3 — The skin takes the SDevTool name.** User (sanitized): in that mode/skin the app should take the name SDevTool.
  - Skin id `sdevtool`. In that build the app shows SDevTool everywhere the product name appears: window title, HTML title, header brand, logo letter, i18n copy and the generated MCP client snippets.
- **S4 — Assumptions (flagged so they can be overturned).**
  - The default skin keeps today's strings and behavior exactly: appName `DBridge`, window title `KYBERIX // DBRIDGE`, HTML title `dbridge // ORACLE AI BRIDGE`, binary and MCP server name `dbridge`, background `#050505`, theme `dark`.
  - Internal storage keys (`dbridge_language`, `dbridge_context`, `dbridge_policies_reviewed`) and the repo memory path `.dbridge/memory.db` are contracts, not branding: they stay unchanged in every skin.
  - Geometry hooks (`--radius-button`, `--radius-input`, `--radius-card`) default to `0` so the default brutalist skin is visually unchanged.
  - The unused `oracleAiBridge` i18n key is left untouched (not rendered anywhere).

## Tasks

| ID | Specs | Route | Status | Commit |
| --- | --- | --- | --- | --- |
| B1 | S1, S4 | inline (`style.css` geometry hooks, defaults 0) · Risk: item 6 | done (default unchanged, gates green) | 98b3545 |
| B2 | S1, S3 | inline (`skin.json` contract, vite branding, i18n/component brand bindings, Go ldflags + tests, `scripts/build-skin.sh`, README) · Risk: items 3, 6 | done (default strings unchanged, go test green) | 458c5f3 |
| B3 | S1, S2, S3 | inline (`src/skins/sdevtool/**`) · Risk: item 6 | done (`SDevTool.app` + `dbridge.app` build) | cc0b588 |
| B4 | S1–S3 | inline verification: both builds, gates, `go test ./...`, forbidden-name scan · Risk: none | done | — |

## Log

- **L1 (2026-12-16, user, sanitized per S2):** implement a theme from the provided reference document; support creating branded builds in configuration and design; the institution's name must not appear anywhere; the skin takes the name SDevTool.
- **L2:** Reference document read: enterprise light design system with red primary (`#EC111A`, hover `#C81018`), ink `#242424`, secondary `#626262`, border `#D6D6D6`, secondary surface `#F5F5F5`, white `#FFFFFF`, success `#137A43`, warning `#946200`, error `#C81018`, info `#1769AA`, Inter, control radii 4–8px, card radius 8px, primary button radius 24px, minimal shadows, no decorative grid.
- **L3:** Existing surface: window title and background are hardcoded in `main.go`; brand strings live in `Header.tsx`, `ManualConfigSection.tsx`, `i18n/shell.ts` and `i18n/translations.ts`; the global `border-radius: 0 !important` reset and the `.brutal-*`/`.scanlines` rules are the only geometry obstacles.
- **L4:** B1 as 98b3545: `--radius-button`, `--radius-input`, `--radius-card` default to 0 in `style.css`; the `border-radius: 0 !important` reset now reads `var(--radius-button)` / `var(--radius-input)` and card-like containers framed with the default border read `var(--radius-card)`. Build green, gates green, default skin renders unchanged.
- **L5:** B2 as 458c5f3: `skin.json` added to `src/skins/default`; `vite.config.ts` injects `__APP_NAME__`, `__APP_TAGLINE__`, `__APP_LOGO_LETTER__`, `__APP_BRAND_UPPERCASE__`, `__APP_BINARY__`, `__APP_MCP__` and rewrites the document title; `main.go` reads `appTitle`, `appBackground`, `appTheme` from ldflags with `parseHexColor`, `windowBackground`, `windowTheme`, `macAppearance`; `main_brand_test.go` observed RED (undefined symbols) before GREEN. 22 i18n strings, `Header.tsx` and `ManualConfigSection.tsx` read the brand; internal storage keys and `.dbridge/memory.db` untouched. Default bundle keeps `Register DBridge...`, `Name it "dbridge"` and `<title>dbridge // ORACLE AI BRIDGE</title>`. Gate and `go test ./...` green.
- **L6:** B3 as cc0b588: `src/skins/sdevtool/{skin.json,tokens.css,icons.ts}`. Verified: `VITE_SKIN=sdevtool npm run build` emits `<title>SDevTool</title>`, `--bg: #f5f5f5` after the base, `--radius-button: 24px`, `Register SDevTool` and `Name it "sdevtool"`, and zero capital `DBridge`; `./scripts/build-skin.sh sdevtool` produced `build/bin/SDevTool.app` (ldflags recorded in build info; the macOS bundle name comes from `wails.json` `name`, so the script swaps it and restores it on exit); `./scripts/build-skin.sh` rebuilt `dbridge.app`; the forbidden-name scan is empty in sources, dist, binaries and commit messages; window title cannot be read headlessly (osascript lacks assistive access). B4 verification complete.
