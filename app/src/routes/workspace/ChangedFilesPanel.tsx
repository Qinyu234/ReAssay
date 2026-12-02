/**
 * `ChangedFilesPanel` — VS Code SCM shape (`frontend.md` §0, §4.1).
 *
 * Group header **is** a `tx_log` row: writer, HLC, and `+/-` totals. Paths group
 * under their commit, counts come from `eh.diff(base, new)`, and `viewed` is
 * local-only (§0: "Viewed is local-only", never persisted).
 *
 * There is no staging area and no per-hunk accept: the only verbs are inspect
 * (open the diff), rewind (`eh.rollback_to`) and fork (`eh.fork`).
 */

import { useQuery } from '@tanstack/react-query';
import { useMemo, useState } from 'react';
import type { ChangedPath, TxLogRow } from '../../gateway/types';
import { useGateway } from '../../state/gateway';
import { useCursorStore, useViewStore } from '../../state/stores';
import { css } from '../../theme/css';
import { useWorkspace } from './context';

export function ChangedFilesPanel() {
  const {
    snap_id,
    baseSnapId,
    branch_id,
    selectPath,
    selectedPath,
    scrubTxSeq,
    setScrubTxSeq,
    density,
  } = useWorkspace();
  const gateway = useGateway();
  const wpId = useCursorStore((s) => s.wp_id);
  const viewed = useViewStore((s) => s.viewed);
  const toggleViewed = useViewStore((s) => s.toggleViewed);
  const markAllViewed = useViewStore((s) => s.markAllViewed);
  const [collapsed, setCollapsed] = useState<Set<number>>(new Set());

  // The SCM list is the lane's `tx_log`, newest first, windowed to 200 rows.
  const lane = useQuery({
    queryKey: ['scm-lane', branch_id, snap_id],
    queryFn: () =>
      gateway['eh.query']({
        wp_id: wpId,
        branch_id,
        scope: 'branch',
        limit: 200,
      }),
    enabled: Boolean(wpId && branch_id),
    staleTime: 2_000,
  });

  // Diff for the pinned pair only — the scrub position or the live head.
  const headDiff = useQuery({
    queryKey: ['scm-diff', baseSnapId, snap_id],
    queryFn: () =>
      gateway['eh.diff']({
        object: { kind: 'workspace', ref: branch_id },
        a: { snap_id: baseSnapId! },
        b: { snap_id },
      }),
    enabled: Boolean(baseSnapId && snap_id),
    staleTime: Infinity,
  });

  const rows = lane.data?.items ?? [];
  const changed = headDiff.data?.changed_paths ?? [];
  const additions = useMemo(
    () => changed.reduce((sum, e) => sum + countsOf(e).additions, 0),
    [changed],
  );
  const deletions = useMemo(
    () => changed.reduce((sum, e) => sum + countsOf(e).deletions, 0),
    [changed],
  );
  const allViewed = changed.length > 0 && changed.every((c) => viewed.has(c.path));

  const toggleGroup = (txSeq: number) => {
    setCollapsed((prev) => {
      const next = new Set(prev);
      if (next.has(txSeq)) next.delete(txSeq);
      else next.add(txSeq);
      return next;
    });
  };

  return (
    <div className="panel">
      <div className="panel__head">
        <span className="codicon codicon-source-control" aria-hidden />
        Changes
        <span className="mono dim" style={{ textTransform: 'none', letterSpacing: 0 }}>
          {changed.length} paths
        </span>
        <div className="panel__head-actions">
          <span className="mono" style={{ color: css.diffAddedMark }}>
            +{additions}
          </span>
          <span className="mono" style={{ color: css.diffRemovedMark }}>
            −{deletions}
          </span>
          <button
            className="icon-btn"
            title={allViewed ? 'Mark all unviewed' : 'Mark all viewed'}
            onClick={() =>
              markAllViewed(
                changed.map((c) => c.path),
                !allViewed,
              )
            }
          >
            <span className="codicon codicon-checklist" aria-hidden />
          </button>
        </div>
      </div>

      <div className="panel__body" style={{ ['--row' as string]: `var(--row-${density})` }}>
        {changed.length > 0 ? (
          <div>
            <div
              className="row row--selected"
              style={{ fontWeight: 600 }}
              onClick={() => setScrubTxSeq(null)}
              title="Diff base → scratch position. Click to return to the live head."
            >
              <span className="codicon codicon-git-commit" aria-hidden />
              <span className="truncate">{headSummary(rows, snap_id)}</span>
              <span className="row__meta">
                <span style={{ color: css.diffAddedMark }}>+{additions}</span>
                <span style={{ color: css.diffRemovedMark }}>−{deletions}</span>
              </span>
            </div>
            {changed.map((entry) => (
              <FileRow
                key={entry.path}
                entry={entry}
                selected={selectedPath === entry.path}
                viewed={viewed.has(entry.path)}
                onOpen={() => selectPath(entry.path)}
                onToggleViewed={() => toggleViewed(entry.path)}
              />
            ))}
          </div>
        ) : headDiff.isLoading ? (
          <div className="ghost-region" style={{ height: 64, margin: 'var(--sp-8)' }}>
            resolving diff…
          </div>
        ) : (
          <div className="empty-state">
            <div>
              <div className="empty-state__title">No changed paths between these pins</div>
              <div className="muted">
                Snapshots are immutable, so an empty diff is a fact — not a stale cache.
              </div>
            </div>
          </div>
        )}

        <div
          style={{
            marginTop: 'var(--sp-8)',
            borderTop: '1px solid color-mix(in srgb, var(--fg-faint) 30%, transparent)',
            paddingTop: 'var(--sp-4)',
          }}
        >
          <div className="panel__head" style={{ border: 0, height: 22 }}>
            History · tx_log
          </div>
          {rows
            .slice()
            .reverse()
            .map((row) => (
              <TxGroup
                key={row.tx_seq}
                row={row}
                collapsed={collapsed.has(row.tx_seq)}
                onToggle={() => toggleGroup(row.tx_seq)}
                onSelect={() => setScrubTxSeq(row.tx_seq)}
                active={scrubTxSeq === row.tx_seq}
              />
            ))}
          {lane.isLoading ? (
            <div className="ghost-region" style={{ height: 48, margin: 'var(--sp-8)' }}>
              reading lane…
            </div>
          ) : null}
        </div>
      </div>
    </div>
  );
}

function TxGroup({
  row,
  collapsed,
  onToggle,
  onSelect,
  active,
}: {
  row: TxLogRow;
  collapsed: boolean;
  onToggle: () => void;
  onSelect: () => void;
  active: boolean;
}) {
  return (
    <div>
      <div
        className={`row${active ? ' row--selected' : ''}`}
        onClick={() => {
          onSelect();
          onToggle();
        }}
        title={row.summary ?? row.writer_principal}
      >
        <span
          className={`codicon ${collapsed ? 'codicon-chevron-right' : 'codicon-chevron-down'}`}
          aria-hidden
          style={{ fontSize: 11, color: css.fgMuted }}
        />
        <span className="mono dim" style={{ fontVariantNumeric: 'tabular-nums', minWidth: 36 }}>
          #{row.tx_seq}
        </span>
        <span className="truncate">{row.summary ?? `${row.changed_path_count} paths`}</span>
        <span className="row__meta">
          {row.is_reversible === 0 ? (
            <span className="chip chip--destructive" title="is_reversible = 0 — cannot be rewound">
              irrev
            </span>
          ) : null}
          <span>{row.changed_path_count}p</span>
        </span>
      </div>
      {!collapsed ? (
        <div
          className="mono dim"
          style={{ fontSize: 'var(--fs-11)', padding: '0 0 var(--sp-4) var(--sp-24)' }}
        >
          {row.writer_principal} · hlc {row.hlc_wall_ms.toString(16)}.{row.hlc_counter.toString(16)}{' '}
          · {row.new_snap_id}
        </div>
      ) : null}
    </div>
  );
}

function FileRow({
  entry,
  selected,
  viewed,
  onOpen,
  onToggleViewed,
}: {
  entry: ChangedPath;
  selected: boolean;
  viewed: boolean;
  onOpen: () => void;
  onToggleViewed: () => void;
}) {
  const { additions, deletions } = countsOf(entry);
  const icon =
    entry.kind === 'added'
      ? 'codicon-diff-added'
      : entry.kind === 'removed'
        ? 'codicon-diff-removed'
        : 'codicon-diff-modified';

  return (
    <div
      className={`row${selected ? ' row--selected' : ''}`}
      style={{ paddingLeft: 'var(--sp-16)' }}
      onClick={onOpen}
      title={entry.path}
    >
      <span
        className={`codicon ${icon}`}
        aria-hidden
        style={{
          color:
            entry.kind === 'added'
              ? css.diffAddedMark
              : entry.kind === 'removed'
                ? css.diffRemovedMark
                : css.fgMuted,
          fontSize: 11,
        }}
      />
      <span className="truncate" style={{ opacity: viewed ? 0.45 : 1 }}>
        {entry.path.split('/').pop()}
      </span>
      <span className="dim truncate" style={{ fontSize: 'var(--fs-11)', maxWidth: 120 }}>
        {entry.path.split('/').slice(0, -1).join('/')}
      </span>
      <span className="row__meta">
        <span style={{ color: css.diffAddedMark }}>+{additions}</span>
        <span style={{ color: css.diffRemovedMark }}>−{deletions}</span>
        <button
          className="icon-btn"
          style={{ width: 16, height: 16 }}
          title={viewed ? 'Mark unviewed' : 'Mark viewed (local only)'}
          onClick={(e) => {
            e.stopPropagation();
            onToggleViewed();
          }}
        >
          <span
            className={`codicon ${viewed ? 'codicon-check' : 'codicon-circle-outline'}`}
            aria-hidden
          />
        </button>
      </span>
    </div>
  );
}

function countsOf(entry: ChangedPath): { additions: number; deletions: number } {
  if (!entry.hunks) {
    return entry.kind === 'added'
      ? { additions: 1, deletions: 0 }
      : entry.kind === 'removed'
        ? { additions: 0, deletions: 1 }
        : { additions: 0, deletions: 0 };
  }
  let additions = 0;
  let deletions = 0;
  for (const hunk of entry.hunks) {
    for (const line of hunk.lines) {
      if (line.startsWith('+')) additions++;
      else if (line.startsWith('-')) deletions++;
    }
  }
  return { additions, deletions };
}

function headSummary(rows: TxLogRow[], snapId: string): string {
  const match = rows.find((r) => r.new_snap_id === snapId);
  return match?.summary ?? `snapshot ${snapId}`;
}
