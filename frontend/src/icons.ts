/**
 * Icon set boundary.
 *
 * Components import icons from here and never from the icon library directly.
 * The `@skin` alias in vite.config.ts resolves to the active skin directory
 * (`VITE_SKIN`, defaulting to `default`), so a skin can replace the whole
 * iconography by providing another module with the same exported names.
 */
export * from '@skin/icons';
