import { DslError } from "./errors.mjs";
import { advance } from "./scanner_state.mjs";

export function readString(state, start) {
  let raw = advance(state);
  let closed = false;
  while (state.index < state.source.length) {
    const next = advance(state);
    raw += next;
    if (next === "\\") {
      if (state.index >= state.source.length) {
        break;
      }
      raw += advance(state);
    } else if (next === '"') {
      closed = true;
      break;
    }
  }
  if (!closed) {
    throw new DslError("unterminated string", start);
  }
  try {
    return JSON.parse(raw);
  } catch {
    throw new DslError("invalid string literal", start);
  }
}
