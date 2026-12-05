import type { ContextEvent, Hlc, SessionRow, SpanRow } from './types';
import { MAIN_BRANCH, WP_ID } from './mockWorld';

export interface SessionData {
  row: SessionRow;
  events: ContextEvent[];
}

const MODEL = { provider: 'local', endpoint_id: 'ep_local', model_id: 'reassay-demo' };

export function buildSessions(nowMs: number): SessionData[] {
  return [
    session('s_01', 'Ready', false, nowMs - 5000, [
      user(1, 'Read src/app.ts and summarize.', 't_1', nowMs - 4900),
      assistant(2, 'src/app.ts renders a root element with a heading.', 't_1', nowMs - 4800),
      toolCall(3, 'c_1', 'fs_cat', '{"path":"src/app.ts"}', 't_1', nowMs - 4750),
      toolResult(4, 'c_1', 'o_c_1', 't_1', nowMs - 4700),
    ]),
    session('s_02', 'WaitingHuman', false, nowMs - 4000, [
      user(1, 'Add a note file under docs.', 't_1', nowMs - 3900),
      toolCall(2, 'c_1', 'fs_tee', '{"path":"docs/notes.md"}', 't_1', nowMs - 3800),
    ]),
    session('s_03', 'WaitingTool', false, nowMs - 3000, [
      user(1, 'Run the test suite.', 't_1', nowMs - 2900),
      toolCall(2, 'c_1', 'command', '{"cmd":"npm test"}', 't_1', nowMs - 2800),
    ]),
    session('s_04', 'Stopped', true, nowMs - 2000, [
      user(1, 'Push to remote.', 't_1', nowMs - 1900),
      toolCall(2, 'c_1', 'command', '{"cmd":"git push origin main"}', 't_1', nowMs - 1800),
    ]),
  ];
}

export function buildSpans(sessions: SessionData[], nowMs: number): SpanRow[] {
  const spans: SpanRow[] = [];
  let id = 0;
  for (const s of sessions) {
    const session_id = s.row.session_id;
    const baseNs = nowMs * 1_000_000;
    spans.push({
      trace_id: `tr_${session_id}`,
      span_id: `sp_${session_id}_root`,
      name: 'session.run',
      kind: 'SERVER',
      start_time_ns: baseNs,
      end_time_ns: baseNs + 1_000_000,
      hlc_wall_ms: nowMs,
      hlc_counter: id++,
      session_id,
      branch_id: s.row.branch_id,
      tainted_private: s.row.tainted_private,
      status_code: s.row.wait_state === 'Stopped' ? 'ERROR' : 'OK',
    });
    spans.push({
      trace_id: `tr_${session_id}`,
      span_id: `sp_${session_id}_tool`,
      parent_span_id: `sp_${session_id}_root`,
      name: 'tool.call',
      kind: 'CLIENT',
      start_time_ns: baseNs + 100_000,
      end_time_ns: baseNs + 500_000,
      hlc_wall_ms: nowMs,
      hlc_counter: id++,
      session_id,
      branch_id: s.row.branch_id,
      context_seq: 2,
      tainted_private: s.row.tainted_private,
      status_code: 'OK',
    });
  }
  return spans;
}

function session(
  id: string,
  wait_state: SessionRow['wait_state'],
  tainted: boolean,
  firstMs: number,
  events: ContextEvent[],
): SessionData {
  const hlc: Hlc = { wall_ms: firstMs, counter: 0 };
  return {
    row: {
      session_id: id,
      wp_id: WP_ID,
      branch_id: MAIN_BRANCH,
      active_context_id: `ctx_${id}`,
      wait_state,
      tainted_private: tainted ? 1 : 0,
      model_spec: MODEL,
      first_hlc: hlc,
      active_turn_id: 't_1',
    },
    events,
  };
}

function user(seq: number, text: string, turn_id: string, wall_ms: number): ContextEvent {
  return {
    seq,
    role: 'user',
    blocks: [{ kind: 'text', text }],
    turn_id,
    hlc: { wall_ms, counter: 0 },
  };
}

function assistant(seq: number, text: string, turn_id: string, wall_ms: number): ContextEvent {
  return {
    seq,
    role: 'assistant',
    blocks: [{ kind: 'text', text }],
    turn_id,
    hlc: { wall_ms, counter: 0 },
  };
}

function toolCall(
  seq: number,
  call_id: string,
  name: string,
  args_json: string,
  turn_id: string,
  wall_ms: number,
): ContextEvent {
  return {
    seq,
    role: 'assistant',
    blocks: [{ kind: 'tool_call', call_id, name, args_json }],
    turn_id,
    hlc: { wall_ms, counter: 0 },
  };
}

function toolResult(
  seq: number,
  call_id: string,
  output_ref: string,
  turn_id: string,
  wall_ms: number,
): ContextEvent {
  return {
    seq,
    role: 'tool',
    blocks: [{ kind: 'tool_result', call_id, output_ref, truncated: false }],
    turn_id,
    hlc: { wall_ms, counter: 0 },
  };
}
