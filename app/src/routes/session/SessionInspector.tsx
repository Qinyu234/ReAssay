/**
 * Session rail + inspector panels (`frontend.md` §4.2 tree).
 *
 * `SessionListPanel` is the Sessions entry point: every session with its wait
 * state, so the four states are visible without opening one. `WaitingHuman` and
 * `Stopped` sort first because those are the ones that need a human.
 *
 * `ContextProjectionPanel` shows the exact projected blocks `1..BoundarySeq` of
 * the last send — what the model actually saw, not a paraphrase.
 */

import { useMemo } from 'react';
import { useNavigate } from 'react-router-dom';
import type { ContextEvent, SessionRow, SpanRow } from '../../gateway/types';
import { useCursorStore, useViewStore } from '../../state/stores';
import { useSessions } from '../../state/queries';
import { css } from '../../theme/css';
import { formatClock } from './format';

const WAIT_ORDER: Record<SessionRow['wait_state'], number> = {
  WaitingHuman: 0,
  Stopped: 1,
  WaitingTool: 2,
  Ready: 3,
};

export function SessionListPanel({ activeId }: { activeId?: string }) {
  const wpId = useCursorStore((s) => s.wp_id);
  const sessions = useSessions(wpId);
  const navigate = useNavigate();

  const rows = useMemo(() => {
    const list = [...(sessions.data?.items ?? [])];
    list.sort((a, b) => {
      const byWait = WAIT_ORDER[a.wait_state] - WAIT_ORDER[b.wait_state];
      if (byWait !== 0) return byWait;
      return (b.first_hlc?.wall_ms ?? 0) - (a.first_hlc?.wall_ms ?? 0);
    });
    return list;
  }, [sessions.data]);

  return (
    <div className="panel" style={{ height: '100%' }}>
      <div className="panel__head">
        <span className="codicon codicon-comment-discussion" aria-hidden />
        Sessions
        <div className="panel__head-actions">
          <span className="chip">{rows.length}</span>
        </div>
      </div>
      <div className="panel__body">
        {sessions.isLoading ? (
          <div className="ghost-region" style={{ height: 64, margin: 'var(--sp-8)' }}>
            reading sessions…
          </div>
        ) : (
          rows.map((session) => (
            <SessionRowView
              key={session.session_id}
              session={session}
              active={session.session_id === activeId}
              onOpen={() => navigate(`/s/${session.session_id}`)}
            />
          ))
        )}
      </div>
    </div>
  );
}

function SessionRowView({
  session,
  active,
  onOpen,
}: {
  session: SessionRow;
  active: boolean;
  onOpen: () => void;
}) {
  const tone =
    session.wait_state === 'WaitingHuman'
      ? css.tierWrite
      : session.wait_state === 'WaitingTool'
        ? css.statusRunning
        : session.wait_state === 'Stopped'
          ? css.statusErr
          : css.statusOk;

  return (
    <div
      className={`row${active ? ' row--selected' : ''}`}
      onClick={onOpen}
      title={session.session_id}
    >
      <span className="wait-dot" style={{ background: tone }} aria-hidden />
      <span className="mono">{session.session_id}</span>
      <span className="mono dim truncate" style={{ maxWidth: 90 }}>
        {session.branch_id.replace('br_harbor_', '')}
      </span>
      <span className="row__meta">
        <span style={{ color: tone }} title={session.wait_state}>
          {session.wait_state === 'WaitingHuman'
            ? 'Needs approval'
            : session.wait_state === 'WaitingTool'
              ? 'Running tool'
              : session.wait_state}
        </span>
        {session.first_hlc ? (
          <span className="dim">{formatClock(session.first_hlc.wall_ms)}</span>
        ) : null}
      </span>
    </div>
  );
}

/**
 * Exact projected blocks of the last send. Renders `1..BoundarySeq` and says so,
 * because "what the model saw" is a boundary, not the whole event log.
 */
export function ContextProjectionPanel({
  events,
  boundarySeq,
}: {
  events: ContextEvent[];
  boundarySeq: number;
}) {
  const projected = events.filter((e) => e.seq <= boundarySeq);
  const roleCount = useMemo(() => {
    const counts = new Map<string, number>();
    for (const e of projected) counts.set(e.role, (counts.get(e.role) ?? 0) + 1);
    return counts;
  }, [projected]);

  return (
    <div className="context-projection">
      <div className="context-projection__head mono">
        projection <span style={{ color: css.accent }}>1..{boundarySeq}</span> · {projected.length}{' '}
        events
      </div>
      <div className="context-projection__roles mono">
        {[...roleCount.entries()].map(([role, count]) => (
          <span key={role} className="chip">
            {role} {count}
          </span>
        ))}
      </div>
      {projected.map((event) => (
        <div key={event.seq} className="context-projection__event">
          <span className="mono dim">{String(event.seq).padStart(2, '0')}</span>
          <span className={`flow-role flow-role--${event.role}`}>{event.role}</span>
          <span className="mono dim">{event.blocks.length} blocks</span>
          <span className="truncate mono" style={{ color: css.fgMuted }}>
            {previewOf(event)}
          </span>
        </div>
      ))}
    </div>
  );
}

function previewOf(event: ContextEvent): string {
  for (const block of event.blocks) {
    if (block.kind === 'text') return block.text.slice(0, 90);
    if (block.kind === 'tool_call') return `${block.name}(${block.args_json.slice(0, 60)}…)`;
    if (block.kind === 'tool_result') return `result ${block.output_ref}`;
    if (block.kind === 'opaque') return `opaque ${block.byte_len}B`;
  }
  return '—';
}

/**
 * `eh.diff(input_snap_id, output_snap_id)` for the session's calls: what the
 * model changed, as a virtualized path list with per-row counts.
 */
export function DiffSummaryPanel({ spans }: { spans: SpanRow[] }) {
  const withSnaps = spans.filter((s) => s.input_snap_id && s.output_snap_id);
  const unique = new Map<string, SpanRow>();
  for (const span of withSnaps) {
    unique.set(`${span.input_snap_id}->${span.output_snap_id}`, span);
  }

  if (unique.size === 0) {
    return (
      <div className="empty-state">
        <div>
          <div className="empty-state__title">No snapshots written by this session</div>
          <div className="muted">
            Reads do not move the branch head; only commits produce a new snap.
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="diff-summary">
      {[...unique.values()].map((span) => (
        <div key={span.span_id} className="diff-summary__row">
          <span className="mono">{span.name}</span>
          <span className="mono dim">
            {span.input_snap_id} → {span.output_snap_id}
          </span>
          <span className="chip chip--ok">committed</span>
        </div>
      ))}
    </div>
  );
}

export type { SpanRow };
export { useViewStore };
