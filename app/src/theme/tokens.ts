export type ThemeMode = 'dark' | 'light';

const light = {
  bg: {
    base: '#F5F6F8',
    raised: '#FFFFFF',
    overlay: '#FFFFFF',
    inset: '#EBEEF2',
    hover: '#E4E8EE',
  },
  border: { subtle: '#DCE1E8', strong: '#B8C2CC' },
  fg: { primary: '#0F1419', secondary: '#1A2330', muted: '#3A4658', faint: '#5C6B7E' },
  accent: '#0B6BCB',
  accentFg: '#FFFFFF',
  tier: { read: '#546E7A', write: '#1565C0', destructive: '#C62828' },
  taint: '#7B1FA2',
  lanes: ['#0B6BCB', '#2E7D32', '#B28900', '#7B1FA2', '#00695C', '#D84315'],
  status: { ok: '#2E7D32', warn: '#B28900', err: '#C62828', running: '#0B6BCB' },
  diff: {
    addedWash: 'rgb(46 125 50 / .12)',
    removedWash: 'rgb(198 40 40 / .12)',
    addedMark: '#2E7D32',
    removedMark: '#C62828',
    lineNumber: '#5C6B7E',
  },
} as const;

const dark = {
  bg: {
    base: '#121212',
    raised: '#1C1C1C',
    overlay: '#2A2A2A',
    inset: '#0A0A0A',
    hover: '#2A2A2A',
  },
  border: { subtle: '#333333', strong: '#555555' },
  fg: { primary: '#FAFAFA', secondary: '#E6E6E6', muted: '#B3B3B3', faint: '#8A8A8A' },
  accent: '#4DA3FF',
  accentFg: '#0A0A0A',
  tier: { read: '#B3B3B3', write: '#64B5F6', destructive: '#FF5252' },
  taint: '#CE93D8',
  lanes: ['#4DA3FF', '#66BB6A', '#FFD54F', '#CE93D8', '#4DB6AC', '#FF8A65'],
  status: { ok: '#66BB6A', warn: '#FFD54F', err: '#FF5252', running: '#4DA3FF' },
  diff: {
    addedWash: 'rgb(102 187 106 / .16)',
    removedWash: 'rgb(255 82 82 / .16)',
    addedMark: '#66BB6A',
    removedMark: '#FF5252',
    lineNumber: '#8A8A8A',
  },
} as const;

export interface ThemeTokens {
  bg: { base: string; raised: string; overlay: string; inset: string; hover: string };
  border: { subtle: string; strong: string };
  fg: { primary: string; secondary: string; muted: string; faint: string };
  accent: string;
  accentFg: string;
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

export const tokens = {
  font: {
    ui: '"Source Han Sans SC", "Noto Sans SC", "Segoe UI", system-ui, sans-serif',
    mono: "'JetBrains Mono', Consolas, 'SF Mono', monospace",
    scale: [13, 14, 16, 20, 24] as const,
    base: 16,
    monoSize: 14,
    lineHeight: 1.5,
  },
  space: [2, 4, 6, 8, 12, 16, 24] as const,
  radius: { card: 6, chip: 4, dialog: 8 },
  elevation: {
    overlayLight: '0 8px 24px rgb(0 0 0 / .18)',
    overlayDark: '0 8px 24px rgb(0 0 0 / .45)',
  },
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
  density: {
    comfortable: { row: 32, padY: 6 },
    compact: { row: 26, padY: 3 },
  },
  rendered: { columnMax: 720 },
  tree: {
    laneBand: 32,
    nodeGlyph: 11,
    spineWidth: 2,
    forkEdgeWidth: 1.5,
    densityRibbon: 4,
    minimap: { width: 160, height: 100 },
  },
} as const;

export type Density = keyof typeof tokens.density;

export function laneColor(index: number): string {
  const mode = currentMode();
  const list = tokenSets[mode].lanes;
  return list[((index % list.length) + list.length) % list.length];
}

export function tierColor(tier: 'read' | 'write' | 'destructive'): string {
  return tokenSets[currentMode()].tier[tier];
}

export function currentMode(): ThemeMode {
  if (typeof document === 'undefined') return 'light';
  return document.documentElement.getAttribute('data-theme') === 'dark' ? 'dark' : 'light';
}

export function applyTokens(
  mode: ThemeMode = 'light',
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
  put('--bg-hover', set.bg.hover);

  put('--border-subtle', set.border.subtle);
  put('--border-strong', set.border.strong);
  put('--accent-fg', set.accentFg);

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

  put(
    '--elev-overlay',
    mode === 'light' ? tokens.elevation.overlayLight : tokens.elevation.overlayDark,
  );

  style.colorScheme = mode === 'light' ? 'light' : 'dark';
  style.backgroundColor = set.bg.base;
}

export function installTheme(root: HTMLElement = document.documentElement): void {
  const put = (name: string, value: string | number) => root.style.setProperty(name, String(value));

  put('--font-ui', tokens.font.ui);
  put('--font-mono', tokens.font.mono);
  put('--fs-11', `${tokens.font.scale[0]}px`);
  put('--fs-12', `${tokens.font.scale[1]}px`);
  put('--fs-13', `${tokens.font.scale[2]}px`);
  put('--fs-15', `${tokens.font.scale[3]}px`);
  put('--fs-18', `${tokens.font.scale[4]}px`);
  put('--fs-base', `${tokens.font.base}px`);
  put('--fs-mono', `${tokens.font.monoSize}px`);
  put('--lh', tokens.font.lineHeight);

  tokens.space.forEach((value, i) => put(`--sp-${i}`, `${value}px`));

  put('--radius-card', `${tokens.radius.card}px`);
  put('--radius-chip', `${tokens.radius.chip}px`);
  put('--radius-dialog', `${tokens.radius.dialog}px`);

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

  let stored: ThemeMode | null = null;
  try {
    const raw = localStorage.getItem('reassay.theme');
    if (raw) {
      const parsed = JSON.parse(raw) as { mode?: string };
      if (parsed.mode === 'dark' || parsed.mode === 'light') stored = parsed.mode;
    }
  } catch {
    stored = null;
  }

  const booted = stored ?? document.documentElement.getAttribute('data-theme');
  applyTokens(booted === 'dark' ? 'dark' : 'light', root);
}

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
    applyTokens(mode, root);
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

export function densityStyle(mode: Density): Record<string, string> {
  return { '--row': `${tokens.density[mode].row}px` };
}

export function prefersReducedMotion(): boolean {
  return typeof window !== 'undefined'
    ? window.matchMedia('(prefers-reduced-motion: reduce)').matches
    : false;
}

export function revealAfterPaint(): void {
  const root = document.documentElement;
  let revealed = false;
  const reveal = () => {
    if (revealed) return;
    revealed = true;
    root.setAttribute('data-booted', '1');
  };
  requestAnimationFrame(() => requestAnimationFrame(reveal));
  window.setTimeout(reveal, 600);
}
