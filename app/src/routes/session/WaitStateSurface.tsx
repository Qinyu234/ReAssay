/**
 * `WaitStateSurface` (`frontend.md` §4.2, §7.3).
 *
 * All four `sessions.wait_state` values render, and each says what the human can
 * actually do about it:
 *
 *  - `Ready`        — nothing to do; the turn is running or idle.
 *  - `WaitingTool`  — a persistent strip with elapsed time and a detach
 *                     affordance; it never blocks the panel (§8.2).
 *  - `WaitingHuman` — the approval cards, docked above the composer. Batchable
 *                     writes merge into one checklist; destructive tickets are
 *                     each rendered alone and open the typed dialog.
 *  - `Stopped`      — `wait_reason_json` plus the linked span, and an explicit
 *                     `Stopped → Ready` action. **No auto-resume.**
 */

import { useMemo, useState } from 'react';
import type { SessionRow, SpanRow, Ticket } from '../../gateway/types';
import { useGateway } from '../../state/gateway';
import { useElapsedMs } from '../../state/clock';
import { useViewStore } from '../../state/stores';
import { css } from '../../theme/css';
import { useQuery } from '@tanstack/react-query';
import { ApprovalCard, DestructiveApprovalDialog } from './ApprovalCards';
import { partitionTickets } from './approvalRules';
import { formatDuration } from './format';

export function WaitStateSurface({
  session,
  spans,
}: {
  session: SessionRow;
  spans: SpanRow[];
  /** Kept for call-site stability; approval cards resolve via the right panel. */
  onResolved?: () => void;
}) {
  const override = useViewStore((s) => s.waitOverrides[session.session_id]);
  const state = override ?? session.wait_state;

  switch (state) {
    case 'WaitingHuman':
      // Full cards live in the Agent right panel (Approvals workspace).
      return <NeedsApprovalStrip session={session} />;
    case 'WaitingTool':
      return <WaitingToolStrip session={session} spans={spans} />;
    case 'Stopped':
      return <StoppedSurface session={session} spans={spans} />;
    default:
      return <ReadyStrip session={session} />;
  }
}

/* ------------------------------------------------------------------ */
/* WaitingHuman — compact strip; cards → right Approvals panel         */
/* ------------------------------------------------------------------ */

function NeedsApprovalStrip({ session }: { session: SessionRow }) {
  const gateway = useGateway();
  const setSessionTraceOpen = useViewStore((s) => s.setSessionTraceOpen);
  const tickets = useQuery({
    queryKey: ['approvals', 'session', session.session_id],
    queryFn: () => gateway['approval.list']({ status: 'pending', limit: 200 }),
    refetchInterval: 10_000,
  });
  const mine = useMemo(
    () => (tickets.data?.items ?? []).filter((ticket) => ticket.session_id === session.session_id),
    [tickets.data, session.session_id],
  );

  return (
    <div className="wait-surface">
      <div className="wait-surface__head mono">
        <span className="codicon codicon-shield" aria-hidden style={{ color: css.tierWrite }} />
        <span title="WaitingHuman">Needs approval</span>
        <span className="dim">·</span>
        <span>{mine.length} pending</span>
        <button
          type="button"
          className="btn btn--sm btn--ghost"
          style={{ marginLeft: 'auto' }}
          onClick={() => setSessionTraceOpen(true)}
          title="Open the Approvals workspace on the right"
        >
          Open Approvals
        </button>
      </div>
    </div>
  );
}

/** Agent right panel — pending tickets + approval workspace for this session. */
export function ApprovalWorkspacePanel({
  session,
  onResolved,
}: {
  session: SessionRow;
  onResolved: () => void;
}) {
  const gateway = useGateway();
  const [confirming, setConfirming] = useState<Ticket | null>(null);

  const tickets = useQuery({
    queryKey: ['approvals', 'session', session.session_id],
    queryFn: () => gateway['approval.list']({ status: 'pending', limit: 200 }),
    refetchInterval: 10_000,
  });

  const mine = useMemo(
    () => (tickets.data?.items ?? []).filter((ticket) => ticket.session_id === session.session_id),
    [tickets.data, session.session_id],
  );
  const partition = useMemo(() => partitionTickets(mine), [mine]);

  if (mine.length === 0) {
    return (
      <div className="empty-state" style={{ padding: 'var(--sp-12)' }}>
        <div>
          <div className="empty-state__title">No pending approvals</div>
          <div className="muted">
            Write and destructive tool calls land here. Inbox for all sessions stays on Approvals in
            the rail.
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="wait-surface wait-surface--human">
      <div className="wait-surface__head mono">
        <span className="codicon codicon-shield" aria-hidden style={{ color: css.tierWrite }} />
        <span title="WaitingHuman">Needs approval</span>
        <span className="dim">·</span>
        <span>
          {partition.batchable.length} write · {partition.singles.length} always-ask ·{' '}
          {partition.destructive.length} destructive
        </span>
      </div>

      <div className="wait-surface__stack">
        {partition.batchable.length > 0 ? (
          <ApprovalCard
            tickets={partition.batchable}
            batch={partition.batchable.length > 1}
            onResolved={onResolved}
          />
        ) : null}

        {partition.singles.map((ticket) => (
          <ApprovalCard key={ticket.ticket_id} tickets={[ticket]} onResolved={onResolved} />
        ))}

        {partition.destructive.map((ticket) => (
          <div
            key={ticket.ticket_id}
            className="approval-card approval-dock"
            style={{ borderLeft: `4px solid ${css.tierDestructive}` }}
          >
            <div className="approval-card__intent">
              <span className="chip chip--destructive">destructive · never batched</span>
              {ticket.tainted_private === 1 ? (
                <span className="chip chip--taint" title="tainted_private">
                  Private (tainted)
                </span>
              ) : null}
              <span className="approval-card__intent-text">{ticket.intent}</span>
            </div>
            <pre className="approval-card__command">
              <span className="approval-card__prompt">$</span> {ticket.args_human}
            </pre>
            <div className="approval-card__meta mono">
              <span>requires the typed dialog — no inline allow exists for this tier</span>
            </div>
            <div className="approval-card__actions">
              <button className="btn" onClick={() => setConfirming(ticket)}>
                Review…<kbd>↵</kbd>
              </button>
            </div>
          </div>
        ))}
      </div>

      {confirming ? (
        <DestructiveApprovalDialog
          ticket={confirming}
          onClose={() => setConfirming(null)}
          onResolved={onResolved}
        />
      ) : null}
    </div>
  );
}

/* ------------------------------------------------------------------ */
/* WaitingTool                                                         */
/* ------------------------------------------------------------------ */

function WaitingToolStrip({ session, spans }: { session: SessionRow; spans: SpanRow[] }) {
  const [detached, setDetached] = useState(false);

  const open = useMemo(
    () =>
      spans
        .filter((span) => span.session_id === session.session_id && span.end_time_ns === undefined)
        .sort((a, b) => a.start_time_ns - b.start_time_ns),
    [spans, session.session_id],
  );

  const primary = open[0];
  const reason = (session.wait_reason_json ?? {}) as Record<string, unknown>;
  const branchMoved = Boolean(reason.stale_verification);

  if (!primary) {
    return (
      <div className="wait-surface">
        <div className="wait-surface__head mono">
          <span
            className="codicon codicon-loading"
            aria-hidden
            style={{ color: css.statusRunning }}
          />
          WaitingTool · no open span
        </div>
        <div className="muted" style={{ padding: '0 var(--sp-12) var(--sp-8)' }}>
          The detached process is gone but the session has not resumed. Startup reconciliation marks
          dead children as <span className="mono">Stopped</span>, never silently Ready.
        </div>
      </div>
    );
  }

  return (
    <WaitingToolBody
      session={session}
      span={primary}
      argv={Array.isArray(reason.argv) ? (reason.argv as string[]).join(' ') : primary.name}
      slot={String(reason.slot ?? 'slot_?')}
      branchMoved={branchMoved}
      detached={detached}
      onToggleDetach={() => setDetached((value) => !value)}
    />
  );
}

function WaitingToolBody({
  session,
  span,
  argv,
  slot,
  branchMoved,
  detached,
  onToggleDetach,
}: {
  session: SessionRow;
  span: SpanRow;
  argv: string;
  slot: string;
  branchMoved: boolean;
  detached: boolean;
  onToggleDetach: () => void;
}) {
  // Elapsed comes from the injected clock; a wall jump cannot fake progress.
  const elapsedMs = useElapsedMs(span.start_time_ns / 1_000_000, true);

  return (
    <div className="wait-surface wait-surface--tool">
      <div className="wait-strip">
        <span
          className="codicon codicon-loading codicon-modifier-spin"
          aria-hidden
          style={{ color: css.statusRunning }}
        />
        <span className="mono wait-strip__name">{span.name}</span>
        <span className="mono dim truncate" style={{ maxWidth: 320 }}>
          {argv}
        </span>
        {branchMoved ? (
          <span
            className="chip chip--warn"
            title="probe.stale_verification — the branch head moved while this ran"
          >
            stale_verification
          </span>
        ) : null}
        <span className="mono wait-strip__elapsed">{formatDuration(elapsedMs * 1_000_000)}</span>
        <button
          className="btn btn--sm btn--ghost"
          onClick={onToggleDetach}
          title="Detach the strip so the panel keeps scrolling. It never blocks."
        >
          {detached ? 're-attach' : 'detach'}
        </button>
      </div>
      {!detached ? (
        <div className="wait-strip__detail mono">
          slot {slot} · turn {session.active_turn_id ?? '—'} · the panel is fully usable while this
          runs
        </div>
      ) : null}
    </div>
  );
}

/* ------------------------------------------------------------------ */
/* Stopped                                                             */
/* ------------------------------------------------------------------ */

function StoppedSurface({ session, spans }: { session: SessionRow; spans: SpanRow[] }) {
  const setWaitOverride = useViewStore((s) => s.setWaitOverride);
  const [acknowledged, setAcknowledged] = useState(false);
  const reason = (session.wait_reason_json ?? {}) as Record<string, unknown>;

  const halted = useMemo(
    () =>
      spans.find((span) => span.status_code === 'ERROR' && span.session_id === session.session_id),
    [spans, session.session_id],
  );

  return (
    <div className="wait-surface wait-surface--stopped">
      <div className="wait-surface__head mono">
        <span className="codicon codicon-debug-stop" aria-hidden style={{ color: css.statusErr }} />
        Stopped
        <span className="dim">·</span>
        <span>{String(reason.kind ?? 'halt')}</span>
      </div>

      <div className="stopped-card">
        <div className="stopped-card__grid mono">
          {reason.branch_id ? (
            <div>
              <span className="dim">branch</span> {String(reason.branch_id)}
            </div>
          ) : null}
          {reason.base_snap_id ? (
            <div>
              <span className="dim">base_snap</span> {String(reason.base_snap_id)}
            </div>
          ) : null}
          {reason.head_snap_id ? (
            <div>
              <span className="dim">head_snap</span> {String(reason.head_snap_id)}
            </div>
          ) : null}
          {halted ? (
            <div>
              <span className="dim">span</span> {halted.name} · {halted.span_id}
            </div>
          ) : null}
        </div>

        {reason.detail ? <div className="stopped-card__detail">{String(reason.detail)}</div> : null}

        <div className="stopped-card__notice">
          A halt cascades down the <span className="mono">parent_session_id</span> tree and never
          auto-resumes. Resuming is an explicit human action.
        </div>

        <label className="stopped-card__ack">
          <input
            type="checkbox"
            checked={acknowledged}
            onChange={(event) => setAcknowledged(event.target.checked)}
          />
          I have read the halt reason and the linked span.
        </label>

        <button
          className="btn"
          disabled={!acknowledged}
          onClick={() => setWaitOverride(session.session_id, 'Ready')}
          title="Stopped → Ready. No automatic retry of the failed operation."
        >
          Resume session (Stopped → Ready)
        </button>
      </div>
    </div>
  );
}

/* ------------------------------------------------------------------ */
/* Ready                                                               */
/* ------------------------------------------------------------------ */

function ReadyStrip({ session }: { session: SessionRow }) {
  return (
    <div className="ready-strip mono">
      <span className="codicon codicon-pass-filled" aria-hidden style={{ color: css.statusOk }} />
      Ready
      <span className="dim">·</span>
      <span>turn {session.active_turn_id ?? 'idle'}</span>
      <span className="dim">·</span>
      <span>{session.model_spec.model_id}</span>
      <span className="dim">·</span>
      <span>ctx {session.active_context_id}</span>
      {session.tainted_private === 1 ? (
        <>
          <span className="dim">·</span>
          <span style={{ color: css.taint }} title="tainted_private">
            Private (tainted)
          </span>
        </>
      ) : null}
    </div>
  );
}
