/**
 * THE theme module. `docs/ui_design.md` §2 is pinned; this file is its only
 * executable copy. Nothing else in the app may hard-code a colour, size,
 * duration, radius or shadow — import from here or use the CSS custom
 * properties this module installs.
 *
 * §5 Anti-Flash Invariants are honoured structurally here:
 *  - `installTheme()` runs before first render and writes tokens synchronously;
 *  - `setTheme()` cross-fades the whole token set over 200ms and flips
 *    `color-scheme` in the same frame (§5.6);
 *  - boot reveal (`html[data-booted]`) fades content *from dark*, and is set by
 *    this module once React has painted, never by a timer guess.
 */

export type ThemeMode = 'dark' | 'light';

/**
 * Dark is the product. Light is a mechanical inversion of the same token set —
 * no redesign, same names, same contrast relationships (§2).
 */
const dark = {
  bg: { base: '#2E3440', raised: '#3B4252', overlay: '#434C5E', inset: '#242933' },
  fg: { primary: '#ECEFF4', secondary: '#D8DEE9', muted: '#7B88A1', faint: '#4C566A' },
  accent: '#88C0D0',
  tier: { read: '#7B88A1', write: '#81A1C1', destructive: '#BF616A' },
  taint: '#B48EAD',
  lanes: ['#88C0D0', '#A3BE8C', '#EBCB8B', '#B48EAD', '#81A1C1', '#D08770'],
  status: { ok: '#A3BE8C', warn: '#EBCB8B', err: '#BF616A', running: '#88C0D0' },
  diff: {
    addedWash: 'rgb(163 190 140 / .12)',
    removedWash: 'rgb(191 97 106 / .12)',
    addedMark: '#A3BE8C',
    removedMark: '#BF616A',
    lineNumber: '#4C566A',
  },
} as const;

const light = {
  bg: { base: '#ECEFF4', raised: '#E5E9F0', overlay: '#D8DEE9', inset: '#F7F9FB' },
  fg: { primary: '#2E3440', secondary: '#3B4252', muted: '#5D6B85', faint: '#8D9BB2' },
  accent: '#5E81AC',
  tier: { read: '#5D6B85', write: '#5E81AC', destructive: '#BF616A' },
  taint: '#A16C9B',
  lanes: ['#5E81AC', '#6E8F5B', '#B5892B', '#A16C9B', '#4C6A93', '#B4653C'],
  status: { ok: '#6E8F5B', warn: '#B5892B', err: '#BF616A', running: '#5E81AC' },
  diff: {
    addedWash: 'rgb(110 143 91 / .14)',
    removedWash: 'rgb(191 97 106 / .12)',
    addedMark: '#6E8F5B',
    removedMark: '#BF616A',
    lineNumber: '#8D9BB2',
  },
} as const;

export interface ThemeTokens {
  bg: { base: string; raised: string; overlay: string; inset: string };
  fg: { primary: string; secondary: string; muted: string; faint: string };
  accent: string;
  tier: { read: string; write: string; destructive: string };
  taint: string;
  lanes: readonly string[];
  status: { ok: string; warn: string; err: string; running: string };
  diff: {
    addedWash: string;
    removedWash: string;
    addedMark: string;
    removedMark: string;
    lineNumber: string;
  };
}

export const tokenSets: Record<ThemeMode, ThemeTokens> = { dark, light };

/** Static, theme-independent geometry + type (§2). */
export const tokens = {
  font: {
    ui: "Inter, system-ui, -apple-system, 'Segoe UI', sans-serif",
    mono: "'JetBrains Mono', Consolas, 'SF Mono', monospace",
    /** The only permitted sizes. */
    scale: [11, 12.5, 13, 15, 18] as const,
    base: 13,
    monoSize: 12.5,
    lineHeight: 1.45,
  },
  /** px only; these seven values and nothing else. */
  space: [2, 4, 6, 8, 12, 16, 24] as const,
  radius: { card: 6, chip: 4, dialog: 8 },
  /** Overlays only. No raised-card shadows anywhere. */
  elevation: { overlay: '0 8px 24px rgb(0 0 0 / .35)' },
  /** §3 motion. Milliseconds. Nothing above 300ms exists. */
  motion: {
    hover: 80,
    panel: 120,
    lane: 200,
    headAdvance: 250,
    approval: 150,
    boot: 150,
    theme: 200,
    easing: {
      out: 'cubic-bezier(0.16, 1, 0.3, 1)',
      inOut: 'cubic-bezier(0.65, 0, 0.35, 1)',
    },
  },
  /** Density is the feature (§1.1). Two modes, no third. */
  density: {
    comfortable: { row: 28, padY: 4 },
    compact: { row: 22, padY: 2 },
  },
  /** §4 rendered view: one measured column, never wider. */
  rendered: { columnMax: 720 },
  /** §4 Time Tree geometry. */
  tree: {
    laneBand: 28,
    nodeGlyph: 10,
    spineWidth: 1,
    forkEdgeWidth: 1.5,
    densityRibbon: 4,
    minimap: { width: 160, height: 100 },
  },
} as const;

export type Density = keyof typeof tokens.density;

/** Deterministic lane colour by fork order (§2: `lanes`, assigned by fork order). */
export function laneColor(index: number): string {
  const mode = currentMode();
  const list = tokenSets[mode].lanes;
  return list[((index % list.length) + list.length) % list.length];
}

/** Tier colour from the semantic tier name. */
export function tierColor(tier: 'read' | 'write' | 'destructive'): string {
  return tokenSets[currentMode()].tier[tier];
}

/** Current mode as understood by the DOM (single source: the root attribute). */
export function currentMode(): ThemeMode {
  if (typeof document === 'undefined') return 'dark';
  return document.documentElement.getAttribute('data-theme') === 'light' ? 'light' : 'dark';
}

/**
 * Write the token set as CSS custom properties. Called at boot (dark, before
 * first paint) and again on theme change.
 */
export function applyTokens(
  mode: ThemeMode = 'dark',
  root: HTMLElement = document.documentElement,
): void {
  const set = tokenSets[mode];
  const style = root.style;
  const put = (name: string, value: string | number) => style.setProperty(name, String(value));

  root.setAttribute('data-theme', mode);

  put('--bg-base', set.bg.base);
  put('--bg-raised', set.bg.raised);
  put('--bg-overlay', set.bg.overlay);
  put('--bg-inset', set.bg.inset);

  put('--fg-primary', set.fg.primary);
  put('--fg-secondary', set.fg.secondary);
  put('--fg-muted', set.fg.muted);
  put('--fg-faint', set.fg.faint);

  put('--accent', set.accent);
  put('--tier-read', set.tier.read);
  put('--tier-write', set.tier.write);
  put('--tier-destructive', set.tier.destructive);
  put('--taint', set.taint);

  set.lanes.forEach((color, i) => put(`--lane-${i}`, color));

  put('--status-ok', set.status.ok);
  put('--status-warn', set.status.warn);
  put('--status-err', set.status.err);
  put('--status-running', set.status.running);

  put('--diff-added', set.diff.addedWash);
  put('--diff-removed', set.diff.removedWash);
  put('--diff-added-mark', set.diff.addedMark);
  put('--diff-removed-mark', set.diff.removedMark);
  put('--diff-lineno', set.diff.lineNumber);

  // Native surfaces follow in the SAME frame (§5.6).
  style.colorScheme = mode === 'light' ? 'light' : 'dark';
  style.backgroundColor = set.bg.base;
}

/**
 * One-time install: static geometry + type tokens, then the dark token set.
 * No transition is active during boot, so nothing can animate from a light
 * default into place.
 */
export function installTheme(root: HTMLElement = document.documentElement): void {
  const put = (name: string, value: string | number) => root.style.setProperty(name, String(value));

  put('--font-ui', tokens.font.ui);
  put('--font-mono', tokens.font.mono);
  put('--fs-11', `${tokens.font.scale[0]}px`);
  put('--fs-12', `${tokens.font.scale[1]}px`);
  put('--fs-13', `${tokens.font.scale[2]}px`);
  put('--fs-15', `${tokens.font.scale[3]}px`);
  put('--fs-18', `${tokens.font.scale[4]}px`);
  put('--lh', tokens.font.lineHeight);

  tokens.space.forEach((value, i) => put(`--sp-${i}`, `${value}px`));

  put('--radius-card', `${tokens.radius.card}px`);
  put('--radius-chip', `${tokens.radius.chip}px`);
  put('--radius-dialog', `${tokens.radius.dialog}px`);
  put('--elev-overlay', tokens.elevation.overlay);

  put('--motion-hover', `${tokens.motion.hover}ms`);
  put('--motion-panel', `${tokens.motion.panel}ms`);
  put('--motion-lane', `${tokens.motion.lane}ms`);
  put('--motion-head', `${tokens.motion.headAdvance}ms`);
  put('--motion-approval', `${tokens.motion.approval}ms`);
  put('--motion-theme', `${tokens.motion.theme}ms`);
  put('--ease-out', tokens.motion.easing.out);
  put('--ease-inout', tokens.motion.easing.inOut);

  put('--row-comfortable', `${tokens.density.comfortable.row}px`);
  put('--row-compact', `${tokens.density.compact.row}px`);
  put('--row', `${tokens.density.comfortable.row}px`);

  put('--rendered-col', `${tokens.rendered.columnMax}px`);

  put('--tree-lane-band', `${tokens.tree.laneBand}px`);
  put('--tree-node', `${tokens.tree.nodeGlyph}px`);
  put('--tree-spine', `${tokens.tree.spineWidth}px`);
  put('--tree-fork-edge', `${tokens.tree.forkEdgeWidth}px`);
  put('--tree-ribbon', `${tokens.tree.densityRibbon}px`);
  put('--tree-minimap-w', `${tokens.tree.minimap.width}px`);
  put('--tree-minimap-h', `${tokens.tree.minimap.height}px`);

  const booted = document.documentElement.getAttribute('data-theme');
  applyTokens(booted === 'light' ? 'light' : 'dark', root);
}

/**
 * Theme toggle (§5.6): a 200ms cross-fade of the token set with `color-scheme`
 * flipped in the same frame. The fade is done by transitioning
 * `background-color`/`color` on themed surfaces, which is why the surfaces use
 * the CSS variables and not hard-coded values.
 */
export function setTheme(mode: ThemeMode): void {
  const root = document.documentElement;
  if (root.getAttribute('data-theme') === mode) return;

  const prefersReduced =
    typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;

  if (!prefersReduced) root.classList.add('theme-fading');
  applyTokens(mode, root);

  try {
    localStorage.setItem('reassay.theme', JSON.stringify({ mode }));
  } catch {
    /* private mode: the theme simply does not persist */
  }

  if (!prefersReduced) {
    window.setTimeout(() => root.classList.remove('theme-fading'), tokens.motion.theme + 20);
  }
}

export function toggleTheme(): ThemeMode {
  const next: ThemeMode = currentMode() === 'dark' ? 'light' : 'dark';
  setTheme(next);
  return next;
}

/** Applies a density mode to a subtree by overriding `--row`. */
export function densityStyle(mode: Density): Record<string, string> {
  return { '--row': `${tokens.density[mode].row}px` };
}

/** True when the human asked for reduced motion. */
export function prefersReducedMotion(): boolean {
  return typeof window !== 'undefined'
    ? window.matchMedia('(prefers-reduced-motion: reduce)').matches
    : false;
}

/**
 * Boot reveal (§5.1): flip `data-booted` once React has actually painted, so
 * the fade is dark→content. Called from `main.tsx` inside a double rAF.
 */
export function revealAfterPaint(): void {
  const root = document.documentElement;
  let revealed = false;
  const reveal = () => {
    if (revealed) return;
    revealed = true;
    root.setAttribute('data-booted', '1');
  };
  // Two frames guarantee the browser has committed at least one dark paint.
  requestAnimationFrame(() => requestAnimationFrame(reveal));
  // Safety net: never leave the app invisible if rAF is throttled.
  window.setTimeout(reveal, 600);
}
