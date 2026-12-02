/**
 * `FileViewPanel` — the reading surface (`frontend.md` §4.1).
 *
 * Stateless with respect to content: props are `{path, snap_id, mode}` and the
 * content is a derived `fs_sed_r` window at that pin. Local state is limited to
 * the window offset, which is a view over one file.
 *
 * Anti-flash (§5.3): opening a file cross-fades the incoming view over the
 * previous one at 120ms; while the new window is in flight the previous file
 * stays visible under a hatched wash. The panel is never blank and never light.
 */

import { useEffect, useMemo, useRef, useState } from 'react';
import { useGateway } from '../../state/gateway';
import { useQuery } from '@tanstack/react-query';
import { useViewStore } from '../../state/stores';
import { css } from '../../theme/css';
import { useWorkspace } from './context';
import { RenderedView, type RenderedViewHandle } from './RenderedView';
import { SourceView, type SourceViewHandle } from './SourceView';
import { CrossFade } from '../../shell/CrossFade';
import type { FileMode } from '../../state/stores';

const WINDOW = 2000;

export function FileViewPanel() {
  const { snap_id, selectedPath, fileMode, setFileMode, baseSnapId } = useWorkspace();
  const gateway = useGateway();
  const [offset, setOffset] = useState(0);
  /** Absolute LogicalLineSpan anchor for Source ↔ Rendered (and edit squeeze). */
  const [anchorLine, setAnchorLine] = useState<number | null>(null);
  const scrollRef = useRef<HTMLDivElement | null>(null);
  const sourceRef = useRef<SourceViewHandle | null>(null);
  const renderedRef = useRef<RenderedViewHandle | null>(null);

  // Reset the window when the path or the pin changes.
  useEffect(() => {
    setOffset(0);
    setAnchorLine(null);
  }, [selectedPath, snap_id]);

  const switchMode = (next: FileMode) => {
    if (next === fileMode) return;
    if (fileMode === 'source') {
      setAnchorLine(sourceRef.current?.getTopLogicalLine() ?? null);
    } else {
      setAnchorLine(renderedRef.current?.getTopLogicalLine() ?? null);
    }
    setFileMode(next);
  };

  const file = useQuery({
    queryKey: ['file', snap_id, selectedPath, offset],
    queryFn: () =>
      gateway['fs_sed_r']({
        path: selectedPath!,
        base_snap_id: snap_id,
        start_line: offset + 1,
        end_line: offset + WINDOW,
      }),
    enabled: Boolean(selectedPath && snap_id),
    staleTime: Infinity, // a snapshot-pinned window cannot change
    placeholderData: (previous) => previous, // keep the old file painted
  });

  // Diff for this path only — powers the change gutter and the head counts.
  const diff = useQuery({
    queryKey: ['file-diff', snap_id, baseSnapId, selectedPath],
    queryFn: () =>
      gateway['eh.diff']({
        object: { kind: 'path', ref: selectedPath! },
        a: { snap_id: baseSnapId! },
        b: { snap_id },
      }),
    enabled: Boolean(selectedPath && snap_id && baseSnapId),
    staleTime: Infinity,
    retry: 0,
  });

  const content = file.data ? file.data.lines.join('\n') : '';
  const changedLines = useMemo(() => {
    const entry = diff.data?.changed_paths.find((c) => c.path === selectedPath);
    if (!entry?.hunks) return [];
    const lines: number[] = [];
    for (const hunk of entry.hunks) {
      let n = hunk.new_start;
      for (const line of hunk.lines) {
        if (line.startsWith('+')) lines.push(n++);
        else if (line.startsWith(' ')) n++;
      }
    }
    return lines;
  }, [diff.data, selectedPath]);

  const isPending = file.isFetching || (file.isLoading && Boolean(content));

  const modeToggle = (
    <div className="density-toggle" role="group" aria-label="View mode">
      <button
        aria-pressed={fileMode === 'source'}
        onClick={() => switchMode('source')}
        title="Source — LogicalLineSpan 1..N; toggles keep the same logical line"
      >
        source
      </button>
      <button
        aria-pressed={fileMode === 'rendered'}
        onClick={() => switchMode('rendered')}
        title="Rendered — VisualDOMBlock ↔ LogicalLineSpan; scripts disabled"
      >
        rendered
      </button>
    </div>
  );

  if (!selectedPath) {
    return (
      <div className="panel">
        <div className="panel__head">
          <span className="codicon codicon-file-code" aria-hidden />
          File
          <div className="panel__head-actions">{modeToggle}</div>
        </div>
        <div className="empty-state">
          <div>
            <div className="empty-state__title">Stage: no file selected</div>
            <div className="muted">
              Open a path from Mounts or Changes. Reads stay pinned to{' '}
              <span className="mono">{snap_id || 'branch head'}</span> — the stage does not drift.
            </div>
          </div>
        </div>
      </div>
    );
  }

  const renderable = /\.(md|markdown|html?)$/i.test(selectedPath);

  return (
    <div className="panel">
      <div className="panel__head">
        <span className="codicon codicon-file-code" aria-hidden />
        <span
          className="truncate"
          title={selectedPath}
          style={{ textTransform: 'none', letterSpacing: 0 }}
        >
          {selectedPath.split('/').pop()}
        </span>
        <span
          className="mono dim truncate"
          style={{ textTransform: 'none', letterSpacing: 0, maxWidth: 320 }}
        >
          {selectedPath.split('/').slice(0, -1).join('/')}
        </span>
        <div className="panel__head-actions">
          <span className="chip" title="read pinned to this snapshot">
            {snap_id}
          </span>
          {modeToggle}
        </div>
      </div>

      <div
        className="panel__body panel__body--flush"
        style={{ position: 'relative' }}
        ref={scrollRef}
      >
        {/* Incoming view fades over the outgoing one; the wash covers the gap. */}
        <CrossFade token={`${selectedPath}@${snap_id}:${fileMode}`}>
          {fileMode === 'rendered' && renderable ? (
            <div style={{ height: '100%', minHeight: 0 }}>
              <RenderedView
                ref={renderedRef}
                token={`${selectedPath}@${snap_id}`}
                path={selectedPath}
                content={content}
                startLine={offset + 1}
                focusLine={anchorLine}
              />
            </div>
          ) : (
            <div style={{ height: '100%', minHeight: 0 }}>
              <SourceView
                ref={sourceRef}
                path={selectedPath}
                content={content}
                startLine={offset + 1}
                totalLines={file.data?.total_lines ?? 0}
                addedLines={changedLines}
                focusLine={anchorLine}
                onLoadMore={() => setOffset((o) => o + WINDOW)}
              />
            </div>
          )}
        </CrossFade>

        {isPending ? (
          <>
            <div className="file-pending-wash" />
            <div className="file-pending-label">reading {selectedPath.split('/').pop()} …</div>
          </>
        ) : null}
      </div>

      {!renderable && fileMode === 'rendered' ? (
        <div className="panel__footer">
          <span style={{ color: css.statusWarn }}>
            no rendered representation for this path — showing source
          </span>
        </div>
      ) : null}
    </div>
  );
}

export type { FileMode } from '../../state/stores';
export { useViewStore };

/** Re-export bridge types for IDE/edit surfaces that must keep logical anchors. */
export type { LogicalLineSpan, VisualDOMBlock } from './lineBridge';
