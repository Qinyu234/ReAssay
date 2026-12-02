import { create } from 'zustand';

export interface BufferBlock {
  context_id: string;
  turn_id: string;
  block_index: number;
  call_id?: string;
  text: string;
  char_count: number;
  updated_at: number;
}

export type TurnPhase = 'streaming' | 'committing' | 'committed';

export type GapReason = 'late_delta_after_commit' | 'uncovered_block_index';

export interface GapMarker {
  id: string;
  context_id: string;
  turn_id: string;
  block_index: number;
  reason: GapReason;
  dropped_chars: number;
  detected_at: number;
}

export interface CommittedTurn {
  context_id: string;
  turn_id: string;
  blocks: { block_index: number; text: string }[];
}

interface StreamState {
  held: Record<string, BufferBlock>;
  holdOver: Record<string, BufferBlock>;
  phases: Record<string, TurnPhase>;
  committed: Record<string, CommittedTurn>;
  gaps: GapMarker[];
  refetchQueue: string[];

  push: (delta: {
    context_id: string;
    turn_id: string;
    call_id?: string;
    block_index: number;
    delta: string;
  }) => void;
  hold: (context_id: string, turn_id: string) => void;
  reconcile: (committed: CommittedTurn) => void;
  clearRefetch: (turnKey: string) => void;
  clearGapsForTurn: (context_id: string, turn_id: string) => void;
  clear: (context_id?: string) => void;

  blocksFor: (context_id: string, turn_id: string) => BufferBlock[];
  phaseOf: (context_id: string, turn_id: string) => TurnPhase;
  gapsFor: (context_id: string, turn_id: string) => GapMarker[];
}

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
