/**
 * Block + model-spec constructors for session fixtures.
 *
 * Kept tiny on purpose: every session file builds its transcript from these, so
 * the provider-neutral block shape (`api_contract.md` §1.3) is written once.
 */

import type { Block, ModelSpec } from '../types';

/** The one model every fixture session runs. */
export const MODEL_SPEC: ModelSpec = {
  provider: 'deepseek',
  endpoint_id: 'deepseek-official',
  model_id: 'deepseek-v4.1-prover',
  reasoning_config: { effort: 'high' },
};

export function text(value: string): Block {
  return { kind: 'text', text: value };
}

export function call(callId: string, name: string, args: Record<string, unknown>): Block {
  return { kind: 'tool_call', call_id: callId, name, args_json: JSON.stringify(args) };
}

export function result(callId: string, outputRef: string, truncated = false): Block {
  return { kind: 'tool_result', call_id: callId, output_ref: outputRef, truncated };
}

export function opaque(tag: string, byteLen: number): Block {
  return { kind: 'opaque', opaque_origin_tag: tag, byte_len: byteLen };
}
