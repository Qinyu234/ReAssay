/**
 * Inline SVG glyphs for the Edit shell. No icon font, no icon package —
 * every glyph is a tiny self-contained `<svg>` that inherits `currentColor`.
 *
 * Structural reference: VS Code's activity bar / explorer rows use one icon
 * plus a label; here the icon markup is a string so the rest of the face can
 * stay innerHTML-based (same as the other engineering faces).
 */

const svg = (body: string): string =>
  `<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">${body}</svg>`;

export const icons = {
  /** Two stacked sheets — "Files". */
  files: svg(
    `<path d="M9.5 1.5H5a1 1 0 0 0-1 1v10a1 1 0 0 0 1 1h7a1 1 0 0 0 1-1V5z"/><path d="M9.5 1.5V5H13"/><path d="M3 4.5v9a1 1 0 0 0 1 1h6"/>`,
  ),
  /** Magnifier — "Search". */
  search: svg(
    `<circle cx="6.8" cy="6.8" r="4.3"/><path d="m10.1 10.1 3.4 3.4"/>`,
  ),
  /** Clock with a counter-clockwise arrow — "History". */
  history: svg(
    `<path d="M2.5 8a5.5 5.5 0 1 0 1.6-3.9"/><path d="M2.5 2.6v2.9h2.9"/><path d="M8 5.2V8l2 1.3"/>`,
  ),
  folder: svg(
    `<path d="M1.8 4.2a1 1 0 0 1 1-1h3l1.1 1.3h5.3a1 1 0 0 1 1 1v6.3a1 1 0 0 1-1 1H2.8a1 1 0 0 1-1-1z"/>`,
  ),
  folderOpen: svg(
    `<path d="M1.8 4.2a1 1 0 0 1 1-1h3l1.1 1.3h5.3a1 1 0 0 1 1 1v1.1"/><path d="M2.4 12.8h9.9a1 1 0 0 0 1-.8l1-3.9a.6.6 0 0 0-.6-.8H4a1 1 0 0 0-1 .8l-1 3.9a.6.6 0 0 0 .4.8z"/>`,
  ),
  file: svg(
    `<path d="M9.2 1.8H4.3a1 1 0 0 0-1 1v10.4a1 1 0 0 0 1 1h7.4a1 1 0 0 0 1-1V5.3z"/><path d="M9.2 1.8v3.5h3.5"/>`,
  ),
  /** Chevron used by the sidebar collapse control. */
  chevronLeft: svg(`<path d="m9.8 3.5-4.5 4.5 4.5 4.5"/>`),
} as const;
