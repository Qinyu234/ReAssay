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

  lane: (index: number) => `var(--lane-${((index % 6) + 6) % 6})`,

  wash: (token: string, percent: number) => `color-mix(in srgb, ${token} ${percent}%, transparent)`,
} as const;

export function tierVar(tier: 'read' | 'write' | 'destructive'): string {
  return tier === 'destructive'
    ? css.tierDestructive
    : tier === 'write'
      ? css.tierWrite
      : css.tierRead;
}
