export function createState(source) {
  return { source, index: 0, line: 1, column: 1 };
}

export function advance(state) {
  const character = state.source[state.index++];
  if (character === "\n") {
    state.line += 1;
    state.column = 1;
  } else {
    state.column += 1;
  }
  return character;
}

export function position(state) {
  return { line: state.line, column: state.column };
}
