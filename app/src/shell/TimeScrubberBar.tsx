/**
 * Shared bottom time scrubber (owner IA §0.4): continuous pull across IDE / Agent / WF.
 *
 * Binds to the universal cursor lane (`tx_log` on `branch_id`). Scrub pins `?at=`
 * style via `pinTo`; returning to the head resumes follow.
 */

import { useMemo, useRef, useState } from 'react';
import { useLaneHistory } from '../state/queries';
import { useCursorStore } from '../state/stores';
import { css } from '../theme/css';

export function TimeScrubberBar({ label = 'Time' }: { label?: string }) {
  const { branch_id, snap_id, mode, pinTo, follow } = useCursorStore();
  const lane = useLaneHistory(branch_id || undefined, 200);
  const rows = lane.data?.items ?? [];
  const trackRef = useRef<HTMLDivElement | null>(null);
  const [hover, setHover] = useState<{ index: number; x: number } | null>(null);

  const activeIndex = useMemo(() => {
    if (rows.length === 0) return -1;
    const idx = rows.findIndex((r) => r.new_snap_id === snap_id);
    return idx >= 0 ? idx : rows.length - 1;
  }, [rows, snap_id]);

  if (!branch_id) {
    return (
      <div className="timeline-strip timeline-strip--shared">
        <div className="timeline-strip__labels">
          <span className="mono dim">{label}</span>
          <span className="mono dim">no branch</span>
        </div>
        <div className="timeline-strip__track ghost-region" style={{ height: 28 }} />
      </div>
    );
  }

  if (rows.length === 0) {
    return (
      <div className="timeline-strip timeline-strip--shared">
        <div className="timeline-strip__labels">
          <span className="mono dim">{label}</span>
          <span className="mono dim">reading history…</span>
        </div>
        <div className="timeline-strip__track ghost-region" style={{ height: 28 }} />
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
    const head = rows[rows.length - 1];
    const hlc = { wall_ms: row.hlc_wall_ms, counter: row.hlc_counter };
    if (row.tx_seq === head.tx_seq) {
      follow(branch_id, row.new_snap_id, hlc);
    } else {
      pinTo(row.new_snap_id, hlc, branch_id);
    }
  };

  return (
    <div className="timeline-strip timeline-strip--shared">
      <div className="timeline-strip__labels">
        <span className="mono dim">{label}</span>
        <span className="mono" style={{ color: css.fgSecondary }}>
          {mode === 'following'
            ? `head · ${snap_id}`
            : `tx #${rows[activeIndex]?.tx_seq} · ${rows[activeIndex]?.new_snap_id}`}
        </span>
        <span className="mono dim">{rows.length} tx · drag to scrub</span>
      </div>
      <div
        className="timeline-strip__track"
        ref={trackRef}
        role="slider"
        aria-label="Time scrubber"
        aria-valuemin={1}
        aria-valuemax={rows.length}
        aria-valuenow={activeIndex + 1}
        tabIndex={0}
        onPointerDown={(e) => {
          (e.target as HTMLElement).setPointerCapture?.(e.pointerId);
          pick(e.clientX);
        }}
        onPointerMove={(e) => {
          if (e.buttons === 1) pick(e.clientX);
          const el = trackRef.current;
          if (!el) return;
          const rect = el.getBoundingClientRect();
          const ratio = Math.min(1, Math.max(0, (e.clientX - rect.left) / rect.width));
          setHover({ index: Math.round(ratio * (rows.length - 1)), x: e.clientX - rect.left });
        }}
        onPointerLeave={() => setHover(null)}
        onKeyDown={(e) => {
          if (e.key === 'ArrowLeft' && activeIndex > 0) {
            const row = rows[activeIndex - 1];
            pinTo(
              row.new_snap_id,
              { wall_ms: row.hlc_wall_ms, counter: row.hlc_counter },
              branch_id,
            );
          }
          if (e.key === 'ArrowRight' && activeIndex < rows.length - 1) {
            const row = rows[activeIndex + 1];
            const hlc = { wall_ms: row.hlc_wall_ms, counter: row.hlc_counter };
            if (activeIndex + 1 === rows.length - 1) follow(branch_id, row.new_snap_id, hlc);
            else pinTo(row.new_snap_id, hlc, branch_id);
          }
        }}
      >
        {rows.map((row, i) => (
          <span
            key={row.tx_seq}
            className="timeline-strip__tick"
            style={{
              left: `${(i / Math.max(1, rows.length - 1)) * 100}%`,
              background: row.is_reversible === 0 ? css.tierDestructive : css.accent,
              borderRadius: row.is_reversible === 0 ? 1 : '50%',
              width: row.is_reversible === 0 ? 7 : 6,
              height: row.is_reversible === 0 ? 7 : 6,
            }}
            title={`tx ${row.tx_seq} · ${row.new_snap_id}`}
          />
        ))}
        {activeIndex >= 0 ? (
          <span
            className="timeline-strip__handle"
            style={{ left: `${(activeIndex / Math.max(1, rows.length - 1)) * 100}%` }}
          />
        ) : null}
        {hover ? (
          <span className="timeline-strip__hover" style={{ left: hover.x }}>
            #{rows[hover.index]?.tx_seq}
          </span>
        ) : null}
      </div>
    </div>
  );
}
