/**
 * Wuselfaktor rail glyphs — Mini Metro / Motorways abstract map language.
 *
 * Flat filled/stroke shapes, no codicon chrome on the primary rail. Monochrome
 * via `currentColor`; size fixed by the rail hit target.
 */

import type { ReactNode } from 'react';

export type RailGlyph =
  | 'workspace'
  | 'sessions'
  | 'tree'
  | 'approvals'
  | 'workflow'
  | 'experiment'
  | 'settings'
  | 'palette'
  | 'sun'
  | 'moon'
  | 'lock'
  | 'unlock'
  | 'follow-head'
  | 'key';

interface RailIconProps {
  name: RailGlyph;
  size?: number;
}

export function RailIcon({ name, size = 18 }: RailIconProps) {
  return (
    <svg
      className="rail-icon"
      width={size}
      height={size}
      viewBox="0 0 20 20"
      fill="none"
      aria-hidden
    >
      {GLYPHS[name]}
    </svg>
  );
}

const stroke = {
  stroke: 'currentColor',
  strokeWidth: 1.75,
  strokeLinecap: 'round' as const,
  strokeLinejoin: 'round' as const,
};

/** Thick map lines + tiny movers — not illustrated icons. */
const GLYPHS: Record<RailGlyph, ReactNode> = {
  // Three stacked route segments (files / mounts).
  workspace: (
    <>
      <rect x="3.5" y="3.5" width="13" height="3.2" rx="1.2" fill="currentColor" />
      <rect x="3.5" y="8.4" width="13" height="3.2" rx="1.2" fill="currentColor" opacity="0.72" />
      <rect x="3.5" y="13.3" width="9" height="3.2" rx="1.2" fill="currentColor" opacity="0.45" />
    </>
  ),
  // One busy unit + trail (session agent).
  sessions: (
    <>
      <circle cx="12.5" cy="7.5" r="3.4" fill="currentColor" />
      <circle cx="6.2" cy="13.2" r="2.2" fill="currentColor" opacity="0.55" />
      <path d="M9.6 10.2 L7.6 11.8" {...stroke} opacity="0.55" />
    </>
  ),
  // Vertical lane + fork stubs (Time Tree).
  tree: (
    <>
      <path d="M10 2.5 V17.5" {...stroke} strokeWidth={2.25} />
      <path d="M10 7 H15.5" {...stroke} strokeWidth={2} />
      <path d="M10 13 H5" {...stroke} strokeWidth={2} />
      <circle cx="15.5" cy="7" r="1.6" fill="currentColor" />
      <circle cx="5" cy="13" r="1.6" fill="currentColor" />
    </>
  ),
  // Stop / gate diamond (approvals).
  approvals: (
    <path
      d="M10 2.8 L17.2 10 L10 17.2 L2.8 10 Z"
      {...stroke}
      strokeWidth={1.9}
      fill="currentColor"
      fillOpacity={0.18}
    />
  ),
  // Play triangle — reserved / disabled group.
  workflow: <path d="M6.2 4.2 L15.5 10 L6.2 15.8 Z" fill="currentColor" />,
  // Flask silhouette — reserved / disabled group.
  experiment: (
    <>
      <path d="M8 3.2 H12" {...stroke} />
      <path d="M9.2 3.2 V8.2 L5.6 15.4 H14.4 L10.8 8.2 V3.2" {...stroke} />
      <path d="M6.8 12.6 H13.2" {...stroke} opacity="0.55" />
    </>
  ),
  // Knurl ring (settings).
  settings: (
    <>
      <circle cx="10" cy="10" r="2.4" fill="currentColor" />
      <circle cx="10" cy="10" r="6.2" {...stroke} strokeWidth={1.9} />
      <path
        d="M10 2.6 V4.4 M10 15.6 V17.4 M2.6 10 H4.4 M15.6 10 H17.4 M4.7 4.7 L6 6 M14 14 L15.3 15.3 M15.3 4.7 L14 6 M6 14 L4.7 15.3"
        {...stroke}
        strokeWidth={1.6}
      />
    </>
  ),
  // Search: circle + stem (palette).
  palette: (
    <>
      <circle cx="8.6" cy="8.6" r="4.4" {...stroke} strokeWidth={1.9} />
      <path d="M11.9 11.9 L16.2 16.2" {...stroke} strokeWidth={2.1} />
    </>
  ),
  sun: (
    <>
      <circle cx="10" cy="10" r="3.1" fill="currentColor" />
      <path
        d="M10 2.4 V4.2 M10 15.8 V17.6 M2.4 10 H4.2 M15.8 10 H17.6 M4.6 4.6 L5.9 5.9 M14.1 14.1 L15.4 15.4 M15.4 4.6 L14.1 5.9 M5.9 14.1 L4.6 15.4"
        {...stroke}
        strokeWidth={1.6}
      />
    </>
  ),
  moon: (
    <path
      d="M12.8 3.6 A7.2 7.2 0 1 0 16.4 12.6 A5.6 5.6 0 1 1 12.8 3.6 Z"
      fill="currentColor"
    />
  ),
  lock: (
    <>
      <rect x="5" y="9" width="10" height="7.5" rx="1.4" fill="currentColor" />
      <path d="M7.2 9 V6.6 A2.8 2.8 0 0 1 12.8 6.6 V9" {...stroke} strokeWidth={1.9} />
    </>
  ),
  unlock: (
    <>
      <rect x="5" y="9" width="10" height="7.5" rx="1.4" fill="currentColor" />
      <path d="M7.2 9 V6.6 A2.8 2.8 0 0 1 12.8 6.6 V4.8" {...stroke} strokeWidth={1.9} />
    </>
  ),
  'follow-head': (
    <path d="M4.5 12.2 L10 5.8 L15.5 12.2" {...stroke} strokeWidth={2.1} fill="none" />
  ),
  key: (
    <>
      <circle cx="7.2" cy="10" r="3.2" {...stroke} strokeWidth={1.9} />
      <path d="M10.2 10 H16.5 M14.2 10 V12.6 M16.5 10 V12.6" {...stroke} strokeWidth={1.9} />
    </>
  ),
};
