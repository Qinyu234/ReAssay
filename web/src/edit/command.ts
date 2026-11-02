/**
 * Build kernel instruction text for Edit-face human ops (06 §3).
 * Quote escaping matches command.py: \\n \\t \\\\ and \" inside doubles.
 */

export function quoteArg(value: string): string {
  let out = '"';
  for (const ch of value) {
    if (ch === "\\") out += "\\\\";
    else if (ch === '"') out += '\\"';
    else if (ch === "\n") out += "\\n";
    else if (ch === "\t") out += "\\t";
    else out += ch;
  }
  return out + '"';
}

/** Replace lines [fromLine, toLine] inclusive (1-based) with text (may be multi-line). Empty text deletes. */
export function buildReplaceLines(
  path: string,
  fromLine: number,
  toLine: number,
  text: string,
): string {
  return `edit ${path} ${fromLine} ${toLine} ${quoteArg(text)}`;
}

export function buildDeleteLines(
  path: string,
  fromLine: number,
  toLine: number,
): string {
  return buildReplaceLines(path, fromLine, toLine, "");
}

/** Insert a single line that becomes `line` (1-based). Multi-line text is rejected. */
export function buildInsertLine(
  path: string,
  line: number,
  text: string,
): string {
  if (text.includes("\n")) {
    throw new Error("insert allows a single line only; use replace-lines for multi-line.");
  }
  return `insert ${path} ${line} ${quoteArg(text)}`;
}

export function buildWrite(path: string, data: string): string {
  return `write ${path} ${quoteArg(data)}`;
}
