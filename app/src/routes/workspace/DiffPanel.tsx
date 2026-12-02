/**
 * `DiffPanel` — GitHub diff grammar in our tokens (`frontend.md` §4.1,
 * `docs/ui_design.md` §4 "Diffs").
 *
 * Rendered from `eh.diff`'s git-shaped hunks: added/removed washes come from the
 * token module, hunk headers use the `inset` surface in mono 11px, line numbers
 * are `faint`, and there is **no syntax highlighting** — the spec is explicit
 * that highlighting inside a diff lies about context.
 *
 * Rendering is hand-rolled for unified/split control and because a diff of a
 * CodeMirror document is not what `@pierre/diffs` is aimed at here; the hunks
 * themselves are still the library-compatible shape, so swapping the renderer
 * is a local change.
 */

import { useMemo, useState } from 'react';
import type { ChangedPath, Hunk } from '../../gateway/types';
import { useQuery } from '@tanstack/react-query';
import { useGateway } from '../../state/gateway';
import { tokens } from '../../theme/tokens';
import { css } from '../../theme/css';
import { useWorkspace } from './context';

type Layout = 'unified' | 'split';

export function DiffPanel() {
  const { snap_id, baseSnapId, branch_id, selectedPath, selectPath } = useWorkspace();
  const gateway = useGateway();
  const [layout, setLayout] = useState<Layout>('unified');
  const [collapsedFiles, setCollapsedFiles] = useState<Set<string>>(new Set());

  const diff = useQuery({
    queryKey: ['diff', baseSnapId, snap_id, branch_id, selectedPath],
    queryFn: () =>
      gateway['eh.diff']({
        object: selectedPath
          ? { kind: 'path', ref: selectedPath }
          : { kind: 'workspace', ref: branch_id },
        a: { snap_id: baseSnapId! },
        b: { snap_id },
      }),
    enabled: Boolean(baseSnapId && snap_id),
    staleTime: Infinity,
    retry: 0,
  });

  const entries = diff.data?.changed_paths ?? [];
  const totals = useMemo(() => {
    let added = 0;
    let removed = 0;
    for (const entry of entries) {
      for (const hunk of entry.hunks ?? []) {
        for (const line of hunk.lines) {
          if (line.startsWith('+')) added++;
          else if (line.startsWith('-')) removed++;
        }
      }
    }
    return { added, removed };
  }, [entries]);

  return (
    <div className="panel">
      <div className="panel__head">
        <span className="codicon codicon-diff" aria-hidden />
        Diff
        <span className="mono dim" style={{ textTransform: 'none', letterSpacing: 0 }}>
          {baseSnapId ?? '∅'} → {snap_id}
        </span>
        <div className="panel__head-actions">
          <span className="mono" style={{ color: css.diffAddedMark }}>
            +{totals.added}
          </span>
          <span className="mono" style={{ color: css.diffRemovedMark }}>
            −{totals.removed}
          </span>
          <div className="density-toggle" role="group" aria-label="Diff layout">
            <button aria-pressed={layout === 'unified'} onClick={() => setLayout('unified')}>
              unified
            </button>
            <button aria-pressed={layout === 'split'} onClick={() => setLayout('split')}>
              split
            </button>
          </div>
          {selectedPath ? (
            <button className="btn btn--sm btn--ghost" onClick={() => selectPath(null)}>
              whole workspace
            </button>
          ) : null}
        </div>
      </div>

      <div className="panel__body diff-host" style={{ padding: 0 }}>
        {diff.isLoading ? (
          <div className="ghost-region" style={{ height: 120, margin: 'var(--sp-8)' }}>
            computing changed paths…
          </div>
        ) : entries.length === 0 ? (
          <div className="empty-state">
            <div>
              <div className="empty-state__title">No difference at this pair</div>
              <div className="muted">
                Both sides resolve to the same <span className="mono">root_tree_sha256</span>, so
                there is nothing to show — and nothing to accept, because there is no staging area.
              </div>
            </div>
          </div>
        ) : (
          entries.map((entry) => (
            <FileDiffBlock
              key={entry.path}
              entry={entry}
              layout={layout}
              collapsed={collapsedFiles.has(entry.path)}
              onToggle={() =>
                setCollapsedFiles((prev) => {
                  const next = new Set(prev);
                  if (next.has(entry.path)) next.delete(entry.path);
                  else next.add(entry.path);
                  return next;
                })
              }
              onOpen={() => selectPath(entry.path)}
            />
          ))
        )}
      </div>

      <div className="panel__footer" style={{ display: 'flex', gap: 'var(--sp-8)' }}>
        <span>verbs: inspect · rewind (eh.rollback_to) · fork (eh.fork)</span>
        <span style={{ marginLeft: 'auto', color: css.fgFaint }}>
          per-hunk accept is deliberately absent
        </span>
      </div>
    </div>
  );
}

function FileDiffBlock({
  entry,
  layout,
  collapsed,
  onToggle,
  onOpen,
}: {
  entry: ChangedPath;
  layout: Layout;
  collapsed: boolean;
  onToggle: () => void;
  onOpen: () => void;
}) {
  const counts = countLines(entry);
  return (
    <div style={{ borderBottom: '1px solid color-mix(in srgb, var(--fg-faint) 28%, transparent)' }}>
      {/* Sticky per-file header: GitHub's shape, our tokens. */}
      <div
        className="diff-file-header"
        onClick={onToggle}
        style={{
          position: 'sticky',
          top: 0,
          zIndex: 2,
          display: 'flex',
          alignItems: 'center',
          gap: 'var(--sp-8)',
          height: 28,
          padding: '0 var(--sp-8)',
          background: 'var(--bg-raised)',
          borderBottom: '1px solid color-mix(in srgb, var(--fg-faint) 32%, transparent)',
          cursor: 'pointer',
          fontSize: 'var(--fs-12)',
        }}
      >
        <span
          className={`codicon ${collapsed ? 'codicon-chevron-right' : 'codicon-chevron-down'}`}
          aria-hidden
          style={{ fontSize: 11, color: css.fgMuted }}
        />
        <span className="mono truncate" style={{ color: css.fgSecondary }} title={entry.path}>
          {entry.path}
        </span>
        <span
          className="chip"
          style={{
            color:
              entry.kind === 'added'
                ? css.diffAddedMark
                : entry.kind === 'removed'
                  ? css.diffRemovedMark
                  : css.fgMuted,
          }}
        >
          {entry.kind}
        </span>
        <span style={{ marginLeft: 'auto', display: 'flex', gap: 'var(--sp-6)' }} className="mono">
          <span style={{ color: css.diffAddedMark }}>+{counts.added}</span>
          <span style={{ color: css.diffRemovedMark }}>−{counts.removed}</span>
        </span>
        <button
          className="btn btn--sm btn--ghost"
          onClick={(e) => {
            e.stopPropagation();
            onOpen();
          }}
        >
          open
        </button>
      </div>

      {!collapsed ? (
        entry.hunks && entry.hunks.length > 0 ? (
          <div
            style={{ fontFamily: tokens.font.mono, fontSize: 'var(--fs-11)', lineHeight: '1.55' }}
          >
            {entry.hunks.map((hunk, i) => (
              <HunkBlock key={i} hunk={hunk} layout={layout} />
            ))}
          </div>
        ) : (
          <div
            className="mono"
            style={{
              padding: 'var(--sp-8) var(--sp-12)',
              color: css.fgMuted,
              fontSize: 'var(--fs-11)',
            }}
          >
            hunks withheld — this diff changed more than 50 paths, so `eh.diff` returns counts only.
            Open the file to read its window.
          </div>
        )
      ) : null}
    </div>
  );
}

function HunkBlock({ hunk, layout }: { hunk: Hunk; layout: Layout }) {
  if (layout === 'split') {
    const rows = buildSplitRows(hunk);
    return (
      <div>
        <HunkHeader hunk={hunk} />
        <table style={{ width: '100%', borderCollapse: 'collapse', tableLayout: 'fixed' }}>
          <tbody>
            {rows.map((row, i) => (
              <tr key={i}>
                <SplitCell side="old" row={row} />
                <SplitCell side="new" row={row} />
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    );
  }

  return (
    <div>
      <HunkHeader hunk={hunk} />
      {hunk.lines.map((line, i) => {
        const kind = line[0];
        const text = line.slice(1);
        const bg = kind === '+' ? css.diffAdded : kind === '-' ? css.diffRemoved : 'transparent';
        return (
          <div
            key={i}
            style={{
              display: 'flex',
              background: bg,
              borderLeft:
                kind === '+'
                  ? `2px solid ${css.diffAddedMark}`
                  : kind === '-'
                    ? `2px solid ${css.diffRemovedMark}`
                    : '2px solid transparent',
            }}
          >
            <span style={{ width: 3, flex: '0 0 3px' }} />
            <span
              style={{
                width: 46,
                flex: '0 0 46px',
                textAlign: 'right',
                paddingRight: 8,
                color: css.diffLineNo,
                userSelect: 'none',
              }}
            >
              {lineNumberFor(hunk, i, 'old') ?? ''}
            </span>
            <span
              style={{
                width: 46,
                flex: '0 0 46px',
                textAlign: 'right',
                paddingRight: 8,
                color: css.diffLineNo,
                userSelect: 'none',
              }}
            >
              {lineNumberFor(hunk, i, 'new') ?? ''}
            </span>
            <span style={{ width: 12, flex: '0 0 12px', color: css.fgMuted }}>
              {kind === ' ' ? '' : kind}
            </span>
            <span style={{ whiteSpace: 'pre-wrap', wordBreak: 'break-word', paddingRight: 12 }}>
              {text}
            </span>
          </div>
        );
      })}
    </div>
  );
}

function HunkHeader({ hunk }: { hunk: Hunk }) {
  return (
    <div
      className="mono"
      style={{
        background: css.bgInset,
        color: css.fgMuted,
        fontSize: 'var(--fs-11)',
        padding: 'var(--sp-2) var(--sp-8)',
        borderTop: '1px solid color-mix(in srgb, var(--fg-faint) 24%, transparent)',
      }}
    >
      {`@@ -${hunk.old_start},${hunk.old_lines} +${hunk.new_start},${hunk.new_lines} @@`}
    </div>
  );
}

interface SplitRow {
  oldNo: number | null;
  oldText: string | null;
  oldKind: ' ' | '-' | null;
  newNo: number | null;
  newText: string | null;
  newKind: ' ' | '+' | null;
}

function buildSplitRows(hunk: Hunk): SplitRow[] {
  const rows: SplitRow[] = [];
  let oldNo = hunk.old_start;
  let newNo = hunk.new_start;

  let i = 0;
  while (i < hunk.lines.length) {
    const line = hunk.lines[i];
    const kind = line[0];
    if (kind === ' ') {
      rows.push({
        oldNo: oldNo++,
        oldText: line.slice(1),
        oldKind: ' ',
        newNo: newNo++,
        newText: line.slice(1),
        newKind: ' ',
      });
      i++;
      continue;
    }
    // Collect a run of removals then a run of additions and pair them visually.
    const removed: string[] = [];
    while (i < hunk.lines.length && hunk.lines[i][0] === '-') {
      removed.push(hunk.lines[i].slice(1));
      i++;
    }
    const added: string[] = [];
    while (i < hunk.lines.length && hunk.lines[i][0] === '+') {
      added.push(hunk.lines[i].slice(1));
      i++;
    }
    const depth = Math.max(removed.length, added.length);
    for (let k = 0; k < depth; k++) {
      rows.push({
        oldNo: k < removed.length ? oldNo++ : null,
        oldText: k < removed.length ? removed[k] : null,
        oldKind: k < removed.length ? '-' : null,
        newNo: k < added.length ? newNo++ : null,
        newText: k < added.length ? added[k] : null,
        newKind: k < added.length ? '+' : null,
      });
    }
    if (removed.length === 0 && added.length === 0) i++;
  }
  return rows;
}

function SplitCell({ side, row }: { side: 'old' | 'new'; row: SplitRow }) {
  const isOld = side === 'old';
  const kind = isOld ? row.oldKind : row.newKind;
  const text = isOld ? row.oldText : row.newText;
  const no = isOld ? row.oldNo : row.newNo;
  const bg = kind === '+' ? css.diffAdded : kind === '-' ? css.diffRemoved : 'transparent';
  return (
    <td
      style={{
        background: bg,
        padding: 0,
        verticalAlign: 'top',
        borderRight: isOld
          ? '1px solid color-mix(in srgb, var(--fg-faint) 32%, transparent)'
          : 'none',
        width: '50%',
      }}
    >
      <div style={{ display: 'flex' }}>
        <span
          style={{
            width: 44,
            flex: '0 0 44px',
            textAlign: 'right',
            paddingRight: 8,
            color: css.diffLineNo,
            userSelect: 'none',
          }}
        >
          {no ?? ''}
        </span>
        <span style={{ width: 10, flex: '0 0 10px', color: css.fgMuted }}>
          {kind && kind !== ' ' ? kind : ''}
        </span>
        <span style={{ whiteSpace: 'pre-wrap', wordBreak: 'break-word', paddingRight: 8 }}>
          {text ?? ''}
        </span>
      </div>
    </td>
  );
}

function lineNumberFor(hunk: Hunk, index: number, side: 'old' | 'new'): number | null {
  let oldNo = hunk.old_start;
  let newNo = hunk.new_start;
  for (let i = 0; i < index; i++) {
    const kind = hunk.lines[i][0];
    if (kind === ' ') {
      oldNo++;
      newNo++;
    } else if (kind === '-') oldNo++;
    else newNo++;
  }
  const kind = hunk.lines[index][0];
  if (side === 'old') return kind === '+' ? null : oldNo;
  return kind === '-' ? null : newNo;
}

function countLines(entry: ChangedPath): { added: number; removed: number } {
  let added = 0;
  let removed = 0;
  for (const hunk of entry.hunks ?? []) {
    for (const line of hunk.lines) {
      if (line.startsWith('+')) added++;
      else if (line.startsWith('-')) removed++;
    }
  }
  return { added, removed };
}
