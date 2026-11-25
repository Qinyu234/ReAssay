import { DslError } from "./errors.mjs";
import { advance, createState, position } from "./scanner_state.mjs";
import { readNumber, readWord } from "./text_tokens.mjs";
import { readString } from "./string_token.mjs";

export function tokenize(source) {
  const state = createState(source);
  const tokens = [];
  while (state.index < source.length) {
    const character = source[state.index];
    if (/\s/.test(character)) {
      advance(state);
      continue;
    }
    const start = position(state);
    if (/[A-Za-z_]/.test(character)) {
      tokens.push({ kind: "identifier", value: readWord(state), ...start });
    } else if (
      /[0-9]/.test(character) ||
      startsNegativeNumber(source, state.index)
    ) {
      tokens.push({ kind: "number", value: readNumber(state), ...start });
    } else if (character === '"') {
      tokens.push({
        kind: "string",
        value: readString(state, start),
        ...start,
      });
    } else if ("{}?=<>,".includes(character)) {
      tokens.push({ kind: "symbol", value: advance(state), ...start });
    } else {
      throw new DslError(
        `unexpected character ${JSON.stringify(character)}`,
        start,
      );
    }
  }
  tokens.push({ kind: "eof", value: "", ...position(state) });
  return tokens;
}

function startsNegativeNumber(source, index) {
  return source[index] === "-" && /[0-9]/.test(source[index + 1] ?? "");
}
