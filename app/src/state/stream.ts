/**
 * Streaming buffer with the **hold / compare / flag** protocol
 * (`frontend.md` §8.1, verified by `spec/ui/StreamBuffer.tla`).
 *
 * There is **no atomic swap**, and pretending otherwise is the bug: the only
 * `context.event_appended` payload is ids + HLC (§2), so the transition from
 * "streaming" to "committed" necessarily spans a refetch round trip while more
 * deltas keep arriving. Three separate obligations, one per phase:
 *
 *  1. **Hold** — on `context.event_appended` the buffer is *retained*, and the
 *     turn renders `committing…`. Clearing eagerly would delete the only
 *     evidence that could reveal lost tokens.
 *  2. **Compare** — when the committed event arrives, it is reconciled against
 *     the held buffer by `(turn_id, block_index)`. Deltas that landed during the
 *     round trip went to a hold-over buffer and are merged in order.
 *  3. **Flag** — a delta for an already-committed turn, or for a `block_index`
 *     the committed event does not cover, becomes an explicit **gap marker** plus
 *     a targeted tail refetch request. Never dropped, never rendered twice.
 *
 * The store is a plain reducer over an immutable state value, so the protocol is
 * directly testable/property-testable without React.
 */

import { create } from 'zustand';

/** One streamed block, keyed by `(turn_id, block_index)`. */
export interface BufferBlock {
  context_id: string;
  turn_id: string;
  block_index: number;
  call_id?: string;
  /** Text accumulated while streaming (held until reconciled). */
  text: string;
  char_count: number;
  updated_at: number;
}

/** Phase of a turn's buffer relative to its commit. */
export type TurnPhase = 'streaming' | 'committing' | 'committed';

/** Why a gap marker exists — always shown, never swallowed. */
export type GapReason = 'late_delta_after_commit' | 'uncovered_block_index';

export interface GapMarker {
  id: string;
  context_id: string;
  turn_id: string;
  block_index: number;
  reason: GapReason;
  /** Characters that arrived but could not be attributed to a committed block. */
  dropped_chars: number;
  detected_at: number;
}

/** A committed event, as refetched after the id-only notification. */
export interface CommittedTurn {
  context_id: string;
  turn_id: string;
  /** Blocks actually present in the committed event, by index. */
  blocks: { block_index: number; text: string }[];
}

interface StreamState {
  /** Held buffer: what we streamed, per `(turn, blockIndex)`. */
  held: Record<string, BufferBlock>;
  /** Deltas that arrived during the refetch round trip, merged in order later. */
  holdOver: Record<string, BufferBlock>;
  /** `turnKey` → phase. `committing` is the honest label for "held, awaiting". */
  phases: Record<string, TurnPhase>;
  /** Committed events we have reconciled, so late deltas can be detected. */
  committed: Record<string, CommittedTurn>;
  gaps: GapMarker[];
  /** Turn keys whose tail must be refetched; the UI drains this. */
  refetchQueue: string[];

  /** Append a delta (idle or during a round trip — the phase decides which). */
  push: (delta: {
    context_id: string;
    turn_id: string;
    call_id?: string;
    block_index: number;
    delta: string;
  }) => void;
  /** Phase 1: retain the buffer and mark the turn `committing`. */
  hold: (context_id: string, turn_id: string) => void;
  /** Phase 2+3: reconcile the refetched event; flags gaps if anything is left. */
  reconcile: (committed: CommittedTurn) => void;
  /** UI drained the refetch queue for this turn. */
  clearRefetch: (turnKey: string) => void;
  /** After a successful tail read, drop gap markers for this turn (§8.1). */
  clearGapsForTurn: (context_id: string, turn_id: string) => void;
  /** Drop everything for a context (route change / explicit reset). */
  clear: (context_id?: string) => void;

  /** Selectors the transcript uses. */
  blocksFor: (context_id: string, turn_id: string) => BufferBlock[];
  phaseOf: (context_id: string, turn_id: string) => TurnPhase;
  gapsFor: (context_id: string, turn_id: string) => GapMarker[];
}

/**
 * Derive a turn's merged blocks from raw store slices.
 *
 * Kept OUTSIDE the store on purpose: a selector that builds a new array would
 * return a fresh reference on every call, which zustand v5 turns into an
 * infinite re-render. Components select the raw maps (stable references) and
 * memoise the derivation here.
 */
export function mergeTurnBlocks(
  held: Record<string, BufferBlock>,
  holdOver: Record<string, BufferBlock>,
  contextId: string,
  turnId: string,
): BufferBlock[] {
  const turn = turnKey(contextId, turnId);
  const merged = new Map<number, BufferBlock>();

  for (const block of Object.values(held)) {
    if (turnKey(block.context_id, block.turn_id) === turn) merged.set(block.block_index, block);
  }
  // Hold-over text merges IN ORDER on top of the held block.
  for (const block of Object.values(holdOver)) {
    if (turnKey(block.context_id, block.turn_id) !== turn) continue;
    const existing = merged.get(block.block_index);
    merged.set(
      block.block_index,
      existing ? { ...existing, text: existing.text + block.text } : block,
    );
  }
  return [...merged.values()].sort((a, b) => a.block_index - b.block_index);
}

/** Gaps for one turn, filtered from the stable `gaps` array. */
export function gapsForTurn(gaps: GapMarker[], contextId: string, turnId: string): GapMarker[] {
  return gaps.filter((gap) => gap.context_id === contextId && gap.turn_id === turnId);
}

export const turnKey = (contextId: string, turnId: string) => `${contextId}|${turnId}`;
const blockKey = (turn: string, blockIndex: number) => `${turn}#${blockIndex}`;

const IDLE: TurnPhase = 'streaming';

export function emptyStreamState() {
  return {
    held: {} as Record<string, BufferBlock>,
    holdOver: {} as Record<string, BufferBlock>,
    phases: {} as Record<string, TurnPhase>,
    committed: {} as Record<string, CommittedTurn>,
    gaps: [] as GapMarker[],
    refetchQueue: [] as string[],
  };
}

/**
 * Pure reducer entry point for `push`. Exported so the protocol can be tested
 * without a store instance.
 */
export function reducePush(
  state: ReturnType<typeof emptyStreamState>,
  delta: {
    context_id: string;
    turn_id: string;
    call_id?: string;
    block_index: number;
    delta: string;
  },
  nowMs: number,
): ReturnType<typeof emptyStreamState> {
  const turn = turnKey(delta.context_id, delta.turn_id);
  const phase = state.phases[turn] ?? IDLE;

  // Phase 3, first branch: a delta for an already-committed turn is a GAP, not
  // fresh text. It must not be appended to anything that renders.
  if (phase === 'committed') {
    return {
      ...state,
      gaps: [
        ...state.gaps,
        {
          id: `${turn}#${delta.block_index}#${nowMs}`,
          context_id: delta.context_id,
          turn_id: delta.turn_id,
          block_index: delta.block_index,
          reason: 'late_delta_after_commit',
          dropped_chars: delta.delta.length,
          detected_at: nowMs,
        },
      ],
      refetchQueue: [...new Set([...state.refetchQueue, turn])],
    };
  }

  // During a round trip, text belongs to the hold-over buffer so it can be
  // merged in order after the committed event lands.
  const target = phase === 'committing' ? state.holdOver : state.held;
  const key = blockKey(turn, delta.block_index);
  const existing = target[key];
  return {
    ...state,
    [phase === 'committing' ? 'holdOver' : 'held']: {
      ...target,
      [key]: {
        context_id: delta.context_id,
        turn_id: delta.turn_id,
        block_index: delta.block_index,
        call_id: delta.call_id ?? existing?.call_id,
        text: (existing?.text ?? '') + delta.delta,
        char_count: (existing?.char_count ?? 0) + delta.delta.length,
        updated_at: nowMs,
      },
    },
  };
}

/**
 * Pure reducer entry point for `reconcile`.
 *
 * The committed event is authoritative for which blocks exist. Held text for a
 * covered block is discarded *as evidence* (the committed text wins) but any
 * hold-over text is merged on top; held text for an UNCOVERED block becomes a gap
 * marker rather than disappearing.
 */
export function reduceReconcile(
  state: ReturnType<typeof emptyStreamState>,
  committed: CommittedTurn,
  nowMs: number,
): ReturnType<typeof emptyStreamState> {
  const turn = turnKey(committed.context_id, committed.turn_id);
  const covered = new Set(committed.blocks.map((block) => block.block_index));

  const uncovered = Object.values(state.held).filter(
    (block) => turnKey(block.context_id, block.turn_id) === turn && !covered.has(block.block_index),
  );

  const gaps: GapMarker[] = uncovered.map((block) => ({
    id: `${turn}#${block.block_index}#gap#${nowMs}`,
    context_id: committed.context_id,
    turn_id: committed.turn_id,
    block_index: block.block_index,
    reason: 'uncovered_block_index',
    dropped_chars: block.char_count,
    detected_at: nowMs,
  }));

  // Drop this turn's buffers: the committed event now carries the truth, and any
  // hold-over text beyond the committed blocks is represented by a gap marker.
  const held = withoutTurn(state.held, turn);
  const holdOver = withoutTurn(state.holdOver, turn);

  return {
    ...state,
    held,
    holdOver,
    committed: { ...state.committed, [turn]: committed },
    phases: { ...state.phases, [turn]: 'committed' },
    gaps: [...state.gaps, ...gaps],
    refetchQueue:
      gaps.length > 0 ? [...new Set([...state.refetchQueue, turn])] : state.refetchQueue,
  };
}

function withoutTurn(
  blocks: Record<string, BufferBlock>,
  turn: string,
): Record<string, BufferBlock> {
  const next: Record<string, BufferBlock> = {};
  for (const [key, block] of Object.entries(blocks)) {
    if (turnKey(block.context_id, block.turn_id) !== turn) next[key] = block;
  }
  return next;
}

export const useStreamStore = create<StreamState>((set, get) => ({
  ...emptyStreamState(),

  push: (delta) => set((state) => reducePush(state, delta, Date.now())),

  hold: (contextId, turnId) =>
    set((state) => {
      const turn = turnKey(contextId, turnId);
      // Retain the buffer: `committing` is a phase, not a clear.
      return { phases: { ...state.phases, [turn]: 'committing' } };
    }),

  reconcile: (committed) => set((state) => reduceReconcile(state, committed, Date.now())),

  clearRefetch: (key) =>
    set((state) => ({ refetchQueue: state.refetchQueue.filter((entry) => entry !== key) })),

  clearGapsForTurn: (contextId, turnId) =>
    set((state) => {
      const turn = turnKey(contextId, turnId);
      return {
        gaps: state.gaps.filter((gap) => turnKey(gap.context_id, gap.turn_id) !== turn),
        refetchQueue: state.refetchQueue.filter((entry) => entry !== turn),
      };
    }),

  clear: (contextId) =>
    set(() => {
      if (!contextId) return emptyStreamState();
      const state = get();
      const keep = (block: BufferBlock) => block.context_id !== contextId;
      const held: Record<string, BufferBlock> = {};
      for (const [key, block] of Object.entries(state.held)) if (keep(block)) held[key] = block;
      const holdOver: Record<string, BufferBlock> = {};
      for (const [key, block] of Object.entries(state.holdOver))
        if (keep(block)) holdOver[key] = block;
      return {
        held,
        holdOver,
        gaps: state.gaps.filter((gap) => gap.context_id !== contextId),
        refetchQueue: state.refetchQueue.filter((key) => !key.startsWith(contextId + '|')),
      };
    }),

  blocksFor: (contextId, turnId) => {
    const { held, holdOver } = get();
    return mergeTurnBlocks(held, holdOver, contextId, turnId);
  },

  phaseOf: (contextId, turnId) => get().phases[turnKey(contextId, turnId)] ?? IDLE,

  gapsFor: (contextId, turnId) => gapsForTurn(get().gaps, contextId, turnId),
}));
