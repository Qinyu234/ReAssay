/**
 * Page 2 — Session route (`frontend.md` §3, §4.2; phases F3, F4, F5).
 *
 * Owns `sessionId` + `followLive`. Everything else is a projection:
 * `context.read` for the transcript, `trace.query` for spans, `approval.list` for
 * the gate.
 *
 * Streaming wiring is the hold / compare / flag protocol, split across three
 * places on purpose:
 *  - the **notification bridge** holds the buffer on `context.event_appended`;
 *  - **this route** reconciles a freshly-read committed event against the held
 *    buffer (the only place that knows both the refetched event and the store);
 *  - **MentalFlowList** renders `committing…` and gap markers.
 */

import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback, useEffect, useMemo, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import type { ContextEvent, SpanEventRow, SpanRow } from '../../gateway/types';
import type { ContextReadResult } from '../../gateway/client';
import {
  committedBlocksFromEvent,
  contextCacheAfterTailRead,
  tailFromSeqForTurn,
} from '../../state/contextTail';
import { useGateway } from '../../state/gateway';
import { useSession, useTrace } from '../../state/queries';
import { useCursorStore, useViewStore } from '../../state/stores';
import { useStreamStore } from '../../state/stream';
import { StatusBar } from '../../shell/StatusBar';
import { CrossFade } from '../../shell/CrossFade';
import { css } from '../../theme/css';
import { MentalFlowList, type FlowRow } from './MentalFlowList';
import { useStreamRefetchDrain } from './useStreamRefetchDrain';
import { ContextProjectionPanel, DiffSummaryPanel, SessionListPanel } from './SessionInspector';
import { SpanTree } from './SpanTree';
import { WaitStateSurface } from './WaitStateSurface';
import { formatClock, formatDuration } from './format';
import { Composer } from './Composer';

export function SessionRoute() {
  const { sessionId, turnId } = useParams<{ sessionId?: string; turnId?: string }>();
  const navigate = useNavigate();
  const gateway = useGateway();
  const qc = useQueryClient();
  const cursor = useCursorStore();
  const followLive = useViewStore((s) => s.followLive);
  const density = useViewStore((s) => s.density);
  const setDensity = useViewStore((s) => s.setDensity);

  const session = useSession(sessionId);
  const trace = useTrace(sessionId);

  const events = useQuery({
    queryKey: ['context', session.data?.active_context_id ?? ''],
    queryFn: () =>
      gateway['context.read']({ context_id: session.data!.active_context_id, limit: 200 }),
    enabled: Boolean(session.data?.active_context_id),
  });

  useEffect(() => {
    if (session.data?.branch_id && cursor.branch_id !== session.data.branch_id) {
      cursor.setBranch(session.data.branch_id);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [session.data?.branch_id]);

  const spans = trace.data?.items ?? [];
  const spanEvents = trace.data?.events ?? [];
  const contextEvents = events.data?.items ?? [];

  /**
   * Phase 2 + 3. A committed event is authoritative for which blocks exist; the
   * store compares it to what we streamed and raises gap markers for anything it
   * cannot attribute. Idempotent, so repeated renders are harmless.
   */
  const contextId = session.data?.active_context_id ?? '';
  const reconcile = useCallback(
    (turnIdValue: string, event: ContextEvent) => {
      if (!contextId) return;
      const stream = useStreamStore.getState();
      // Only reconcile turns we actually streamed; a turn that was never held has
      // nothing to compare and must not be marked `committed` (that would make a
      // later legitimate delta look like a gap).
      if (stream.phaseOf(contextId, turnIdValue) === 'streaming') return;
      stream.reconcile({
        context_id: contextId,
        turn_id: turnIdValue,
        blocks: committedBlocksFromEvent(event),
      });
    },
    [contextId],
  );

  const refetchTurnTail = useCallback(
    async (turnIdValue: string) => {
      const activeContextId = session.data?.active_context_id;
      if (!activeContextId) return;
      const cacheKey = ['context', activeContextId] as const;
      const prev = qc.getQueryData<ContextReadResult>(cacheKey);
      const from_seq = tailFromSeqForTurn(prev?.items ?? [], turnIdValue);
      const page = await gateway['context.read']({
        context_id: activeContextId,
        from_seq,
        limit: 200,
      });
      qc.setQueryData(cacheKey, contextCacheAfterTailRead(prev, page));
      const merged = qc.getQueryData<ContextReadResult>(cacheKey)?.items ?? [];
      const event = merged.find(
        (item) => item.turn_id === turnIdValue && item.role === 'assistant',
      );
      if (!event) return;
      const stream = useStreamStore.getState();
      if (stream.phaseOf(activeContextId, turnIdValue) !== 'streaming') {
        stream.reconcile({
          context_id: activeContextId,
          turn_id: turnIdValue,
          blocks: committedBlocksFromEvent(event),
        });
      }
      stream.clearGapsForTurn(activeContextId, turnIdValue);
    },
    [gateway, qc, session.data?.active_context_id],
  );

  useStreamRefetchDrain(contextId || undefined, refetchTurnTail);

  const rows = useMemo<FlowRow[]>(() => {
    const list: FlowRow[] = [];
    const filtered = turnId
      ? contextEvents.filter((event) => event.turn_id === turnId)
      : contextEvents;
    let summarySeen = false;

    for (const event of filtered) {
      if (event.role === 'system_summary' && !summarySeen) {
        summarySeen = true;
        list.push({
          kind: 'divider',
          id: `compact-${event.seq}`,
          label: '/compact boundary',
          detail: `/compact completed · new context segment · ${event.output_snap_id ?? 'no snapshot'}`,
        });
        continue;
      }
      list.push({
        kind: 'event',
        seq: event.seq,
        event,
        spans: spans.filter(
          (span) =>
            span.context_seq === event.seq && span.context_id === session.data?.active_context_id,
        ),
      });
    }
    return list;
  }, [contextEvents, spans, session.data?.active_context_id, turnId]);

  const sessionDetail = useMemo(() => {
    if (!session.data) return 'loading session…';
    const open = spans.filter((span) => span.end_time_ns === undefined).length;
    return `${session.data.wait_state} · ${spans.length} spans${open ? ` · ${open} open` : ''} · ctx ${session.data.active_context_id}`;
  }, [session.data, spans]);

  const sendTurn = async (text: string) => {
    if (!session.data) return;
    await gateway['context.append']({
      context_id: session.data.active_context_id,
      role: 'user',
      text,
      principal_token: 'ui-human-plane',
    });
    await qc.invalidateQueries({ queryKey: ['context', session.data.active_context_id] });
  };

  const openWorkspaceAt = (snapId: string, path?: string) => {
    const params = new URLSearchParams({ at: snapId });
    if (path) params.set('path', path);
    navigate(`/w/files?${params.toString()}`);
  };

  return (
    <div className="session-route">
      <div className="session-route__toolbar route-toolbar">
        <span className="codicon codicon-comment-discussion" aria-hidden />
        <span className="mono">{sessionId ?? 'no session'}</span>
        {turnId ? (
          <>
            <span className="dim">·</span>
            <span className="mono">turn {turnId}</span>
            <button className="btn btn--sm btn--ghost" onClick={() => navigate(`/s/${sessionId}`)}>
              whole session
            </button>
          </>
        ) : null}
        <span className="dim">·</span>
        <span className="mono dim">{session.data?.model_spec.model_id}</span>
        {session.data?.tainted_private === 1 ? (
          <span className="chip chip--taint">tainted_private</span>
        ) : null}
        <div
          className="density-toggle"
          style={{ marginLeft: 'auto' }}
          role="group"
          aria-label="Density"
        >
          <button
            aria-pressed={density === 'comfortable'}
            onClick={() => setDensity('comfortable')}
          >
            comfortable
          </button>
          <button aria-pressed={density === 'compact'} onClick={() => setDensity('compact')}>
            compact
          </button>
        </div>
      </div>

      <div className="session-route__body">
        <aside className="session-rail">
          <SessionListPanel activeId={sessionId} />
        </aside>

        <main className="session-main">
          {sessionId ? (
            session.isLoading && !session.data ? (
              <div className="ghost-region" style={{ height: '100%', margin: 'var(--sp-8)' }}>
                reading context stream…
              </div>
            ) : session.data ? (
              <>
                <SessionHeader session={session.data} spans={spans} />

                <div
                  className="session-flow"
                  style={{ ['--row' as string]: `var(--row-${density})` }}
                >
                  <CrossFade
                    token={`${sessionId}:${turnId ?? 'all'}:${session.data.active_context_id}`}
                  >
                    <MentalFlowList
                      rows={rows}
                      contextId={session.data.active_context_id}
                      onOpenSnap={openWorkspaceAt}
                      onReconcile={reconcile}
                      onRefetchTurnTail={refetchTurnTail}
                    />
                  </CrossFade>
                </div>

                <WaitStateSurface
                  session={session.data}
                  spans={spans}
                  onResolved={() => {
                    void qc.invalidateQueries({ queryKey: ['session', sessionId] });
                    void qc.invalidateQueries({ queryKey: ['approvals'] });
                  }}
                />

                <Composer
                  onSend={sendTurn}
                  followLive={followLive}
                  disabled={session.data.wait_state === 'WaitingHuman'}
                />
              </>
            ) : (
              <div className="empty-state">
                <div>
                  <div className="empty-state__title">Session not found</div>
                  <div className="muted">{sessionId} is not in this workspace.</div>
                </div>
              </div>
            )
          ) : (
            <div className="empty-state">
              <div>
                <div className="empty-state__title">Select a unit</div>
                <div className="muted">
                  A session is one agent unit’s quest log: what it saw, which tools it called, and
                  how long each step took. Pick one on the left to follow the mission.
                </div>
              </div>
            </div>
          )}
          <StatusBar detail={sessionDetail} />
        </main>

        <aside className="session-inspector">
          <InspectorTabs
            spans={spans}
            spanEvents={spanEvents}
            events={contextEvents}
            boundarySeq={events.data?.boundary_seq ?? 0}
          />
        </aside>
      </div>
    </div>
  );
}

function SessionHeader({
  session,
  spans,
}: {
  session: ReturnType<typeof useSession>['data'];
  spans: SpanRow[];
}) {
  if (!session) return null;
  const duration = spans.reduce(
    (sum, span) => sum + Math.max(0, (span.end_time_ns ?? span.start_time_ns) - span.start_time_ns),
    0,
  );
  const tone =
    session.wait_state === 'WaitingHuman'
      ? 'chip--write'
      : session.wait_state === 'WaitingTool'
        ? 'chip--running'
        : session.wait_state === 'Stopped'
          ? 'chip--err'
          : 'chip--ok';

  return (
    <div className="session-header">
      <span className={`chip ${tone}`}>{session.wait_state}</span>
      <span className="mono dim">{session.session_id}</span>
      <span className="dim">·</span>
      <span className="mono">{session.branch_id}</span>
      <span className="dim">·</span>
      <span className="mono dim">{session.active_context_id}</span>
      <span className="dim">·</span>
      <span className="mono dim">{spans.length} spans</span>
      <span className="dim">·</span>
      <span className="mono dim">{formatDuration(duration)}</span>
      {session.first_hlc ? (
        <>
          <span className="dim">·</span>
          <span className="mono dim">since {formatClock(session.first_hlc.wall_ms)}</span>
        </>
      ) : null}
    </div>
  );
}

function InspectorTabs({
  spans,
  spanEvents,
  events,
  boundarySeq,
}: {
  spans: SpanRow[];
  spanEvents: SpanEventRow[];
  events: ContextEvent[];
  boundarySeq: number;
}) {
  const [tab, setTab] = useState<'spans' | 'context' | 'diff'>('spans');
  return (
    <div className="panel">
      <div className="panel__head">
        <span className="codicon codicon-list-tree" aria-hidden />
        Inspector
        <div className="panel__head-actions">
          <div className="density-toggle" role="group" aria-label="Inspector tab">
            <button aria-pressed={tab === 'spans'} onClick={() => setTab('spans')}>
              spans
            </button>
            <button aria-pressed={tab === 'context'} onClick={() => setTab('context')}>
              context
            </button>
            <button aria-pressed={tab === 'diff'} onClick={() => setTab('diff')}>
              diff
            </button>
          </div>
        </div>
      </div>
      <div className="panel__body">
        {tab === 'spans' ? (
          <SpanTree spans={spans} events={spanEvents} />
        ) : tab === 'context' ? (
          <ContextProjectionPanel events={events} boundarySeq={boundarySeq} />
        ) : (
          <DiffSummaryPanel spans={spans} />
        )}
      </div>
      <div className="panel__footer mono" style={{ color: css.fgFaint }}>
        read-only projection · no SQLite handle on the client
      </div>
    </div>
  );
}
