/**
 * Token references for inline styles.
 *
 * Inline styles cannot read the CSS custom properties' *values*, but they can
 * use the properties themselves — which is strictly better: an inline
 * `color: var(--diff-added-mark)` re-themes with the rest of the app on a theme
 * toggle (§5.6), whereas a resolved hex string would not.
 *
 * Rule: components never write a literal colour. They use `css.*` here.
 */

export const css = {
  bgBase: 'var(--bg-base)',
  bgRaised: 'var(--bg-raised)',
  bgOverlay: 'var(--bg-overlay)',
  bgInset: 'var(--bg-inset)',

  fgPrimary: 'var(--fg-primary)',
  fgSecondary: 'var(--fg-secondary)',
  fgMuted: 'var(--fg-muted)',
  fgFaint: 'var(--fg-faint)',

  accent: 'var(--accent)',

  tierRead: 'var(--tier-read)',
  tierWrite: 'var(--tier-write)',
  tierDestructive: 'var(--tier-destructive)',

  taint: 'var(--taint)',

  statusOk: 'var(--status-ok)',
  statusWarn: 'var(--status-warn)',
  statusErr: 'var(--status-err)',
  statusRunning: 'var(--status-running)',

  diffAdded: 'var(--diff-added)',
  diffRemoved: 'var(--diff-removed)',
  diffAddedMark: 'var(--diff-added-mark)',
  diffRemovedMark: 'var(--diff-removed-mark)',
  diffLineNo: 'var(--diff-lineno)',

  /** `--lane-0` … `--lane-5`, assigned by fork order. */
  lane: (index: number) => `var(--lane-${((index % 6) + 6) % 6})`,

  /** A translucent wash of any token, for row backgrounds and traces. */
  wash: (token: string, percent: number) => `color-mix(in srgb, ${token} ${percent}%, transparent)`,
} as const;

/** Tier name → token reference. */
export function tierVar(tier: 'read' | 'write' | 'destructive'): string {
  return tier === 'destructive'
    ? css.tierDestructive
    : tier === 'write'
      ? css.tierWrite
      : css.tierRead;
}
