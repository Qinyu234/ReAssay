/**
 * `MentalFlowList` (`frontend.md` §4.2, §8.1).
 *
 * A windowed, virtualized list over `context_events` (`@tanstack/react-virtual`),
 * rendered as dense metadata rows — the OpenCode/Pi row grammar, not chat
 * bubbles.
 *
 * Streaming follows the hold / compare / flag protocol:
 *  - the live block is last and height-reserved, so the handoff cannot shift
 *    layout, and there is no per-token transition at all;
 *  - while the committed event is in flight the turn shows `committing…` and the
 *    text stays on screen (evidence is never deleted early);
 *  - a gap marker renders inline with a targeted tail-refetch affordance.
 *
 * Follow-live detaches on scroll and shows a jump chip; token growth never yanks
 * the viewport.
 */

import { useVirtualizer } from '@tanstack/react-virtual';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { ContextEvent, SpanRow } from '../../gateway/types';
import { css } from '../../theme/css';
import { useViewStore } from '../../state/stores';
import {
  gapsForTurn,
  mergeTurnBlocks,
  turnKey,
  useStreamStore,
  type GapMarker,
} from '../../state/stream';
import { mergeOccurrences, ToolCallCard, type ToolOccurrence } from './ToolCallCard';
import { formatClock, formatHlcShort } from './format';

export interface FlowItem {
  kind: 'event';
  seq: number;
  event: ContextEvent;
  spans: SpanRow[];
}

export interface FlowDivider {
  kind: 'divider';
  id: string;
  label: string;
  detail: string;
}

export type FlowRow = FlowItem | FlowDivider;

export function MentalFlowList({
  rows,
  contextId,
  onOpenSnap,
  onReconcile,
  onRefetchTurnTail,
}: {
  rows: FlowRow[];
  contextId: string;
  onOpenSnap?: (snapId: string, path?: string) => void;
  /** Called when a committed event lands, so the caller can reconcile the buffer. */
  onReconcile?: (turnId: string, event: ContextEvent) => void;
  /** Targeted `context.read` tail window for a turn (§8.1). */
  onRefetchTurnTail?: (turnId: string) => Promise<void>;
}) {
  const parentRef = useRef<HTMLDivElement | null>(null);
  const followLive = useViewStore((s) => s.followLive);
  const setFollowLive = useViewStore((s) => s.setFollowLive);
  const held = useStreamStore((s) => s.held);
  const holdOver = useStreamStore((s) => s.holdOver);
  const [atBottom, setAtBottom] = useState(true);

  /** Live turns still open (streaming or committing), newest last. */
  const liveTurns = useMemo(() => {
    const turnIds = new Set<string>();
    for (const block of [...Object.values(held), ...Object.values(holdOver)]) {
      if (block.context_id === contextId) turnIds.add(block.turn_id);
    }
    return [...turnIds].sort().map((turnId) => {
      const blocks = mergeTurnBlocks(held, holdOver, contextId, turnId);
      return {
        turnId,
        text: blocks.map((block) => block.text).join(''),
        chars: blocks.reduce((sum, block) => sum + block.char_count, 0),
      };
    });
  }, [held, holdOver, contextId]);

  const liveCharCount = liveTurns.reduce((sum, turn) => sum + turn.chars, 0);
  const total = rows.length + liveTurns.length;

  const virtualizer = useVirtualizer({
    count: total,
    getScrollElement: () => parentRef.current,
    estimateSize: (index) => (rows[index]?.kind === 'divider' ? 44 : 96),
    overscan: 8,
    measureElement:
      typeof window !== 'undefined' ? (el) => el.getBoundingClientRect().height : undefined,
  });

  const onScroll = useCallback(() => {
    const el = parentRef.current;
    if (!el) return;
    const bottom = el.scrollHeight - el.scrollTop - el.clientHeight < 48;
    setAtBottom(bottom);
    if (bottom !== followLive) setFollowLive(bottom);
  }, [followLive, setFollowLive]);

  // Follow live: pin to the last row only while already at the bottom.
  useEffect(() => {
    if (!followLive || !atBottom) return;
    const el = parentRef.current;
    if (el) el.scrollTop = el.scrollHeight;
  }, [followLive, atBottom, rows.length, liveTurns.length]);

  // Phase 2: when a committed event for a held turn appears, ask the owner to
  // reconcile it against the buffer (the store decides whether a gap exists).
  const phases = useStreamStore((s) => s.phases);
  const reconciled = useRef<Set<string>>(new Set());
  useEffect(() => {
    reconciled.current.clear();
  }, [contextId]);
  useEffect(() => {
    if (!onReconcile) return;
    for (const row of rows) {
      if (row.kind !== 'event' || row.event.role !== 'assistant') continue;
      const key = turnKey(contextId, row.event.turn_id);
      // A refetch can land before `context.event_appended` (hold). Skipping early
      // must not pin the turn as reconciled — wait until phase leaves `streaming`.
      const phase = phases[key] ?? 'streaming';
      if (phase === 'streaming') continue;
      if (reconciled.current.has(key)) continue;
      reconciled.current.add(key);
      onReconcile(row.event.turn_id, row.event);
    }
  }, [rows, contextId, onReconcile, phases]);

  const jumpToLatest = () => {
    const el = parentRef.current;
    if (!el) return;
    el.scrollTo({ top: el.scrollHeight, behavior: 'auto' });
    setFollowLive(true);
    setAtBottom(true);
  };

  return (
    <div style={{ position: 'relative', height: '100%', minHeight: 0 }}>
      <div
        ref={parentRef}
        className="flow-scroll"
        onScroll={onScroll}
        style={{ height: '100%', overflowY: 'auto', overflowAnchor: 'auto' }}
      >
        <div style={{ height: virtualizer.getTotalSize(), position: 'relative', width: '100%' }}>
          {virtualizer.getVirtualItems().map((virtualRow) => {
            const index = virtualRow.index;
            const liveIndex = index - rows.length;
            const row = rows[index];
            return (
              <div
                key={virtualRow.key}
                data-index={index}
                ref={virtualizer.measureElement}
                style={{
                  position: 'absolute',
                  top: 0,
                  left: 0,
                  width: '100%',
                  transform: `translateY(${virtualRow.start}px)`,
                }}
              >
                {liveIndex >= 0 ? (
                  <LiveTurn contextId={contextId} turn={liveTurns[liveIndex]} />
                ) : row ? (
                  <FlowRowView
                    row={row}
                    contextId={contextId}
                    onOpenSnap={onOpenSnap}
                    onRefetchTurnTail={onRefetchTurnTail}
                  />
                ) : null}
              </div>
            );
          })}
        </div>
        <div className="stream-anchor" />
      </div>

      {!followLive && total > 0 ? (
        <button className="jump-to-live" onClick={jumpToLatest}>
          <span className="codicon codicon-arrow-down" aria-hidden />
          {liveCharCount > 0 ? `${liveCharCount} new chars` : 'jump to latest'}
        </button>
      ) : null}
    </div>
  );
}

function FlowRowView({
  row,
  contextId,
  onOpenSnap,
  onRefetchTurnTail,
}: {
  row: FlowRow;
  contextId: string;
  onOpenSnap?: (snapId: string, path?: string) => void;
  onRefetchTurnTail?: (turnId: string) => Promise<void>;
}) {
  if (row.kind === 'divider') {
    return (
      <div className="compaction-divider" role="separator" aria-label={row.label}>
        <div className="compaction-divider__rule" />
        <div className="compaction-divider__label">
          <span className="codicon codicon-fold" aria-hidden />
          {row.label}
          <span className="dim">{row.detail}</span>
        </div>
        <div className="compaction-divider__rule" />
      </div>
    );
  }
  return (
    <EventRow
      item={row}
      contextId={contextId}
      onOpenSnap={onOpenSnap}
      onRefetchTurnTail={onRefetchTurnTail}
    />
  );
}

function EventRow({
  item,
  contextId,
  onOpenSnap,
  onRefetchTurnTail,
}: {
  item: FlowItem;
  contextId: string;
  onOpenSnap?: (snapId: string, path?: string) => void;
  onRefetchTurnTail?: (turnId: string) => Promise<void>;
}) {
  const { event, spans } = item;
  const folded = useViewStore((s) => s.folded.has(event.seq));
  const toggleFolded = useViewStore((s) => s.toggleFolded);
  const gapsMap = useStreamStore((s) => s.gaps);
  const gaps = useMemo(
    () => gapsForTurn(gapsMap, contextId, event.turn_id),
    [gapsMap, contextId, event.turn_id],
  );

  if (event.role === 'assistant') {
    return (
      <AssistantRow
        event={event}
        spans={spans}
        folded={folded}
        gaps={gaps}
        onToggleFold={() => toggleFolded(event.seq)}
        onOpenSnap={onOpenSnap}
        onRefetchTurnTail={onRefetchTurnTail}
      />
    );
  }

  if (event.role === 'user') {
    return (
      <div className="flow-block flow-block--user">
        <Gutter label="user" meta={`${event.turn_id} · seq ${event.seq}`} />
        <div className="flow-block__body">
          {event.blocks.map((block, index) =>
            block.kind === 'text' ? (
              <p key={index} className="prose prose--user">
                {block.text}
              </p>
            ) : null,
          )}
        </div>
      </div>
    );
  }

  if (event.role === 'tool') {
    const results = event.blocks.filter(
      (block): block is Extract<typeof block, { kind: 'tool_result' }> =>
        block.kind === 'tool_result',
    );
    return (
      <div className="flow-block flow-block--tool">
        <Gutter label="tool" meta={`seq ${event.seq} · ${results.length} result(s)`} />
        <div className="flow-block__body">
          {results.map((block, index) => (
            <div key={index} className="tool-result mono">
              <span className="dim">{block.output_ref}</span>
              {block.truncated ? <span className="chip chip--warn">truncated</span> : null}
            </div>
          ))}
        </div>
      </div>
    );
  }

  return (
    <div className="flow-block flow-block--summary">
      <Gutter label="summary" meta={`${event.turn_id} · seq ${event.seq}`} />
      <div className="flow-block__body">
        {event.blocks.map((block, index) =>
          block.kind === 'text' ? (
            <p key={index} className="prose">
              {block.text}
            </p>
          ) : null,
        )}
      </div>
    </div>
  );
}

function AssistantRow({
  event,
  spans,
  folded,
  gaps,
  onToggleFold,
  onOpenSnap,
  onRefetchTurnTail,
}: {
  event: ContextEvent;
  spans: SpanRow[];
  folded: boolean;
  gaps: GapMarker[];
  onToggleFold: () => void;
  onOpenSnap?: (snapId: string, path?: string) => void;
  onRefetchTurnTail?: (turnId: string) => Promise<void>;
}) {
  const prose = event.blocks.filter(
    (block): block is Extract<typeof block, { kind: 'text' }> => block.kind === 'text',
  );
  const opaqueBlocks = event.blocks.filter(
    (block): block is Extract<typeof block, { kind: 'opaque' }> => block.kind === 'opaque',
  );
  const calls: ToolOccurrence[] = event.blocks
    .filter(
      (block): block is Extract<typeof block, { kind: 'tool_call' }> => block.kind === 'tool_call',
    )
    .map((block) => ({
      callId: block.call_id,
      name: block.name,
      args: safeParse(block.args_json),
      span:
        spans.find(
          (span) =>
            (span.attributes as Record<string, unknown> | undefined)?.call_id === block.call_id,
        ) ?? null,
      seq: event.seq,
    }));
  const merged = mergeOccurrences(calls);
  const foldable = prose.length > 0 || merged.length > 0;

  return (
    <div className="flow-block flow-block--assistant">
      <Gutter
        label="assistant"
        meta={`${event.turn_id} · seq ${event.seq} · ${event.hlc ? formatClock(event.hlc.wall_ms) : ''}`}
        foldable={foldable}
        folded={folded}
        onToggle={onToggleFold}
      />
      <div className="flow-block__body">
        {folded ? (
          <div className="flow-folded mono">
            {prose.length} prose · {calls.length} calls · {event.output_snap_id ?? 'no output snap'}
          </div>
        ) : (
          <>
            {prose.map((block, index) => (
              <p key={index} className="prose">
                {block.text}
              </p>
            ))}
            {opaqueBlocks.map((block, index) => (
              <div
                key={`opaque-${index}`}
                className="opaque-chip"
                title={`origin ${block.opaque_origin_tag}`}
              >
                <span className="codicon codicon-eye-closed" aria-hidden />
                reasoning hidden · {block.byte_len} bytes · origin{' '}
                <span className="mono">{block.opaque_origin_tag}</span>
              </div>
            ))}
            {merged.map((occurrences) => (
              <ToolCallCard
                key={occurrences.map((occurrence) => occurrence.callId).join(',')}
                occurrences={occurrences}
                onOpenSnap={onOpenSnap}
              />
            ))}
            {gaps.map((gap) => (
              <GapMarkerRow key={gap.id} gap={gap} onRefetchTurnTail={onRefetchTurnTail} />
            ))}
            <div className="flow-block__footer mono">
              {event.input_snap_id ? <span>in {event.input_snap_id}</span> : null}
              {event.output_snap_id ? <span>out {event.output_snap_id}</span> : null}
              {event.hlc ? <span>hlc {formatHlcShort(event.hlc)}</span> : null}
            </div>
          </>
        )}
      </div>
    </div>
  );
}

/**
 * Phase 3 of the protocol, made visible: the streamed bytes exist but the
 * committed event does not carry them. Shown, never dropped, with the targeted
 * tail refetch the spec requires.
 */
function GapMarkerRow({
  gap,
  onRefetchTurnTail,
}: {
  gap: GapMarker;
  onRefetchTurnTail?: (turnId: string) => Promise<void>;
}) {
  const [busy, setBusy] = useState(false);
  const label =
    gap.reason === 'late_delta_after_commit'
      ? 'late delta for a committed turn'
      : 'block index not covered by the committed event';

  return (
    <div className="gap-marker" role="note">
      <span className="codicon codicon-warning" aria-hidden style={{ color: css.statusWarn }} />
      <span className="gap-marker__title">{label}</span>
      <span className="mono dim">
        turn {gap.turn_id} · block {gap.block_index} · {gap.dropped_chars} chars unattributed
      </span>
      <button
        className="btn btn--sm btn--ghost"
        style={{ marginLeft: 'auto' }}
        disabled={busy || !onRefetchTurnTail}
        onClick={async () => {
          if (!onRefetchTurnTail) return;
          setBusy(true);
          try {
            await onRefetchTurnTail(gap.turn_id);
          } finally {
            setBusy(false);
          }
        }}
        title="Re-read this turn's tail via context.read; clears when the block is present"
      >
        {busy ? 'refetching…' : 'refetch tail'}
      </button>
    </div>
  );
}

function Gutter({
  label,
  meta,
  foldable = false,
  folded = false,
  onToggle,
}: {
  label: string;
  meta: string;
  foldable?: boolean;
  folded?: boolean;
  onToggle?: () => void;
}) {
  return (
    <div className="flow-block__gutter">
      {foldable && onToggle ? (
        <button
          className="icon-btn"
          onClick={onToggle}
          title={folded ? 'unfold' : 'fold this turn'}
        >
          <span
            className={`codicon ${folded ? 'codicon-chevron-right' : 'codicon-chevron-down'}`}
            aria-hidden
          />
        </button>
      ) : (
        <span style={{ width: 20 }} />
      )}
      <span className={`flow-role flow-role--${label}`}>{label}</span>
      <span className="flow-meta mono">{meta}</span>
    </div>
  );
}

/**
 * A live turn: `streaming` shows the text with a caret; `committing` keeps the
 * text AND says so, because the commit has not been verified yet.
 */
function LiveTurn({
  contextId,
  turn,
}: {
  contextId: string;
  turn?: { turnId: string; text: string; chars: number };
}) {
  const phases = useStreamStore((s) => s.phases);
  const phase = phases[turnKey(contextId, turn?.turnId ?? '')] ?? 'streaming';
  if (!turn) return null;

  return (
    <div className="flow-block flow-block--assistant flow-block--live">
      <Gutter
        label="assistant"
        meta={`${phase === 'committing' ? 'committing…' : 'live'} · ${turn.chars} chars`}
      />
      <div className="flow-block__body">
        <p className="prose live-block">{turn.text}</p>
        {phase === 'committing' ? (
          <span className="committing-chip mono">
            <span className="codicon codicon-loading codicon-modifier-spin" aria-hidden />
            committing — held until the refetched event is compared
          </span>
        ) : (
          <span className="caret" style={{ background: css.accent }} />
        )}
      </div>
    </div>
  );
}

function safeParse(json: string): Record<string, unknown> {
  try {
    const parsed = JSON.parse(json);
    return typeof parsed === 'object' && parsed !== null
      ? (parsed as Record<string, unknown>)
      : { value: parsed };
  } catch {
    return { _raw: json };
  }
}
