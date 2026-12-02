/**
 * `DiffTimelineStrip` — VS Code Timeline shape, HLC-addressed
 * (`frontend.md` §4.1, §5.1).
 *
 * One tick per `tx_log` row on the current lane, ordered by `tx_seq`, coloured by
 * `is_reversible`: an irreversible row is a hard-filled square (the only
 * non-rewindable thing in the lane), reversible rows are circles. Dragging the
 * scrubber resolves a position to a snapshot and re-pins the URL with
 * `?at=<snap_id>`, so the address stays shareable.
 *
 * The strip owns `scrubIndex` locally and reports the resolved `tx_seq` upward;
 * the route owns the pin.
 */

import { useMemo, useRef, useState } from 'react';
import type { TxLogRow } from '../../gateway/types';
import { css } from '../../theme/css';
import { useWorkspace } from './context';

export function DiffTimelineStrip() {
  const { snap_id, scrubTxSeq, setScrubTxSeq } = useWorkspace();
  const rows = useTimelineRows();
  const trackRef = useRef<HTMLDivElement | null>(null);
  const [hover, setHover] = useState<{ index: number; x: number } | null>(null);

  const activeIndex = useMemo(() => {
    if (rows.length === 0) return -1;
    if (scrubTxSeq === null) {
      const idx = rows.findIndex((r) => r.new_snap_id === snap_id);
      return idx >= 0 ? idx : rows.length - 1;
    }
    const idx = rows.findIndex((r) => r.tx_seq === scrubTxSeq);
    return idx >= 0 ? idx : rows.length - 1;
  }, [rows, scrubTxSeq, snap_id]);

  if (rows.length === 0) {
    return (
      <div className="timeline-strip">
        <div className="timeline-strip__track ghost-region" style={{ height: 34 }}>
          reading tx_log…
        </div>
      </div>
    );
  }

  const pick = (clientX: number) => {
    const el = trackRef.current;
    if (!el) return;
    const rect = el.getBoundingClientRect();
    const ratio = Math.min(1, Math.max(0, (clientX - rect.left) / rect.width));
    const index = Math.round(ratio * (rows.length - 1));
    const row = rows[index];
    if (!row) return;
    // Returning to the head clears the pin back to "following".
    setScrubTxSeq(row.new_snap_id === snap_id ? null : row.tx_seq);
  };

  return (
    <div className="timeline-strip">
      <div className="timeline-strip__labels">
        <span className="mono dim">tx 1</span>
        <span className="mono" style={{ color: css.fgSecondary }}>
          {scrubTxSeq === null
            ? `head · ${snap_id}`
            : `tx #${rows[activeIndex]?.tx_seq} · ${rows[activeIndex]?.new_snap_id}`}
        </span>
        <span className="mono dim">tx {rows[rows.length - 1]?.tx_seq}</span>
      </div>

      <div
        className="timeline-strip__track"
        ref={trackRef}
        role="slider"
        aria-label="Timeline scrubber"
        aria-valuemin={1}
        aria-valuemax={rows.length}
        aria-valuenow={activeIndex + 1}
        tabIndex={0}
        onPointerDown={(e) => {
          (e.target as HTMLElement).setPointerCapture?.(e.pointerId);
          pick(e.clientX);
        }}
        onPointerMove={(e) => {
          if (e.buttons !== 1) {
            const el = trackRef.current;
            if (!el) return;
            const rect = el.getBoundingClientRect();
            const ratio = Math.min(1, Math.max(0, (e.clientX - rect.left) / rect.width));
            setHover({ index: Math.round(ratio * (rows.length - 1)), x: e.clientX - rect.left });
            return;
          }
          pick(e.clientX);
        }}
        onPointerUp={(e) => {
          (e.target as HTMLElement).releasePointerCapture?.(e.pointerId);
        }}
        onPointerLeave={() => setHover(null)}
        onKeyDown={(e) => {
          if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
            e.preventDefault();
            const delta = e.key === 'ArrowLeft' ? -1 : 1;
            const next = Math.min(rows.length - 1, Math.max(0, activeIndex + delta));
            const row = rows[next];
            setScrubTxSeq(row.new_snap_id === snap_id ? null : row.tx_seq);
          }
          if (e.key === 'End') setScrubTxSeq(null);
        }}
      >
        {/* Ticks: one per tx_log row, shape by is_reversible (§6.1). */}
        {rows.map((row, i) => {
          const left = rows.length === 1 ? 0 : (i / (rows.length - 1)) * 100;
          const active = i === activeIndex;
          return (
            <span
              key={row.tx_seq}
              className="timeline-strip__tick"
              title={`tx #${row.tx_seq} · ${row.writer_principal} · ${row.is_reversible === 0 ? 'irreversible' : 'reversible'}`}
              style={{
                left: `${left}%`,
                background: active
                  ? css.accent
                  : row.is_reversible === 0
                    ? css.tierDestructive
                    : css.fgMuted,
                width: row.is_reversible === 0 ? 7 : 6,
                height: row.is_reversible === 0 ? 7 : 6,
                borderRadius: row.is_reversible === 0 ? 1 : '50%',
                opacity: active ? 1 : row.is_reversible === 0 ? 0.95 : 0.6,
              }}
            />
          );
        })}

        {/* Scrubbable handle */}
        <span
          className="timeline-strip__handle"
          style={{
            left: `${rows.length === 1 ? 0 : (activeIndex / (rows.length - 1)) * 100}%`,
          }}
        />

        {hover ? (
          <span className="timeline-strip__hover" style={{ left: hover.x }}>
            {hoverRowText(rows[hover.index])}
          </span>
        ) : null}
      </div>

      <div className="timeline-strip__legend">
        <span className="legend-item">
          <span className="legend-dot" /> reversible
        </span>
        <span className="legend-item">
          <span className="legend-square" /> irreversible
        </span>
        <button
          className="btn btn--sm btn--ghost"
          style={{ marginLeft: 'auto' }}
          onClick={() => setScrubTxSeq(null)}
          disabled={scrubTxSeq === null}
          title="Return to the branch head (keeps following live commits)"
        >
          <span className="codicon codicon-debug-continue" aria-hidden /> follow head
        </button>
      </div>
    </div>
  );
}

function hoverRowText(row: TxLogRow | undefined): string {
  if (!row) return '';
  return `#${row.tx_seq} · ${row.changed_path_count}p · ${row.writer_principal.split(':')[0]}`;
}

/**
 * The lane window. Kept as a hook so the strip and the changed-files panel share
 * one cache entry rather than issuing the same `eh.query` twice.
 */
function useTimelineRows(): TxLogRow[] {
  const { laneRows } = useWorkspace();
  return laneRows;
}
