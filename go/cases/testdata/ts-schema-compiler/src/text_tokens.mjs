import { advance } from "./scanner_state.mjs";

export function readWord(state) {
  let value = "";
  while (/[A-Za-z0-9_]/.test(state.source[state.index] ?? "")) {
    value += advance(state);
  }
  return value;
}

export function readNumber(state) {
  let value = "";
  if (state.source[state.index] === "-") {
    value += advance(state);
  }
  while (/[0-9]/.test(state.source[state.index] ?? "")) {
    value += advance(state);
  }
  if (state.source[state.index] === ".") {
    value += advance(state);
    while (/[0-9]/.test(state.source[state.index] ?? "")) {
      value += advance(state);
    }
  }
  return Number(value);
}
