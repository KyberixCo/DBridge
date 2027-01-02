# Standardized Selectors

Objective: every select/dropdown uses the design already used by the Query Studio File menu (`Menu.tsx`: secondary small trigger, panel `bg-surface-1 border shadow-xl`, mono rows with hover state), replacing the native `<select>` controls, including Query Studio's connection selector.

Branch: `refactor/ui-skin-tokens` · Delivery: ask-on-risk (no PR opened) · Verification: `npm run build`, `npm run check:leaks`, `npm run check:tokens`, visual pass (no frontend unit runner).

## Specs

- **S1 (user):** "hay selectores por ejemplo en la seccion Rules que se ven genericos, porque no se está usando el diseño que se tiene en Query Studio que hay un selector que permite elegir File , Open SQL Script Save Script y Save As, ese selector tiene un buen diseño, deberia estar estandarizado para el resto de selectores".
- **S2 (user):** "Otro selector es select connection en el mismo Query Studio que no tiene un buen diseño".
- **S3 (assumptions):**
  - One `Select` component in `components/ui/Select.tsx` reuses `buttonClass`, `useOutsideClose` and the panel/row classes of `Menu.tsx`; no new dependency.
  - Native `<select>` elements are replaced everywhere (17 across 12 files). "New project" / "Manage connections" / "Other folder" become an action row at the end of the list instead of a selectable value.
  - No new i18n strings; existing labels and placeholders are reused.

## Tasks

| ID | Specs | Route | Status | Commit |
| --- | --- | --- | --- | --- |
| S1 | S1, S2 | inline (`Select.tsx`, `Menu.tsx` export, QueryStudio connection, RulesSection, RuleModal) · Risk: item 6 | done | a8a7587 |
| S2 | S1 | inline (remaining native selects in 9 files) · Risk: item 6 | done (0 native `<select>` left) | d1ede40 |

## Log

- **L1 (user):** "hay algo que no me gusta la UI, hay selectores por ejemplo en la seccion Rules que se ven genericos... deberia estar estandarizado para el resto de selectores. Otro selector es select connection en el mismo Query Studio que no tiene un buen diseño"
- **L2:** Inventory: 17 native `<select>` in 12 components; the reference design is `ui/Menu.tsx` (`MenuList` panel + `useOutsideClose`); Query Studio connection select uses `inputClass` inside the editor toolbar.
- **L3:** S1 as a8a7587: `ui/Select.tsx` (combobox trigger with `buttonClass('secondary','sm')`, panel and rows matching Menu, Check mark on selected, disabled options, optional action row, Arrow/Home/End/Enter/Escape/Tab keys, outside close via exported `useOutsideClose`). Query Studio connection uses it with `Manage connections` as an action row; RulesSection filters and RuleModal scope/severity/workspace migrated. RuleModal enforces the workspace requirement in `submit` now that native `required` is gone.
- **L4:** S2 as d1ede40: the other 12 native selects migrated (ConnectionImport x2 with local pick state, ObservationForm x2, ObservationsView x2, RelationsView, ProjectMemoryView, ResourceLinks, ClientsSection with "Other folder" action, ContextSelector with "New project" action, TraceActivity). `npm run build` green, both gates green, `grep "<select"` returns 0. Visual pass in the running app pending (rebuilt SDevTool.app).
