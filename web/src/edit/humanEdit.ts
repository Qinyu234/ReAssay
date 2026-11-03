/**
 * Human edit ops: selection delete/replace, caret-line insert.
 * Undo appends the inverse instruction (local apply + pending queue).
 */

import {
  buildDeleteLines,
  buildInsertLine,
  buildReplaceLines,
  buildWrite,
} from "./command.js";

export interface HumanOp {
  kind: "replace_lines" | "delete_lines" | "insert_line" | "write";
  path: string;
  command: string;
  inverse: string;
  apply(doc: string): string;
  revert(doc: string): string;
}

function splitLines(doc: string): string[] {
  if (doc === "") return [];
  return doc.split("\n");
}

function joinLines(lines: string[]): string {
  return lines.join("\n");
}

function applyReplace(
  doc: string,
  fromLine: number,
  toLine: number,
  newText: string,
): string {
  const lines = splitLines(doc);
  return joinLines([
    ...lines.slice(0, fromLine - 1),
    ...(newText === "" ? [] : splitLines(newText)),
    ...lines.slice(toLine),
  ]);
}

function applyInsert(doc: string, line: number, text: string): string {
  const lines = splitLines(doc);
  return joinLines([
    ...lines.slice(0, line - 1),
    text,
    ...lines.slice(line - 1),
  ]);
}

/**
 * Replace inclusive 1-based lines [fromLine, toLine] with newText
 * (empty = delete). The inverse restores oldText over the post-edit span.
 *
 * `fullDocBefore` is only needed for a multi-line deletion: a single `insert`
 * cannot restore a block, so the exact inverse is a `write` of the pre-edit
 * document. Callers that omit it accept the limited first-line insert.
 */
export function replaceLinesOp(
  path: string,
  fromLine: number,
  toLine: number,
  newText: string,
  oldText: string,
  fullDocBefore?: string,
): HumanOp {
  const newCount = newText === "" ? 0 : splitLines(newText).length;
  const command =
    newText === ""
      ? buildDeleteLines(path, fromLine, toLine)
      : buildReplaceLines(path, fromLine, toLine, newText);

  let inverse: string;
  if (newCount === 0) {
    // Deleted a span. Restore at fromLine.
    if (oldText === "") {
      inverse = buildInsertLine(path, fromLine, "");
    } else if (!oldText.includes("\n")) {
      inverse = buildInsertLine(path, fromLine, oldText);
    } else if (fullDocBefore !== undefined) {
      inverse = buildWrite(path, fullDocBefore);
    } else {
      inverse = buildInsertLine(path, fromLine, splitLines(oldText)[0]!);
    }
  } else {
    const end = fromLine + newCount - 1;
    inverse = buildReplaceLines(path, fromLine, end, oldText);
  }

  return {
    kind: newText === "" ? "delete_lines" : "replace_lines",
    path,
    command,
    inverse,
    apply: (doc) => applyReplace(doc, fromLine, toLine, newText),
    revert: (doc) => {
      if (newCount === 0) {
        const lines = splitLines(doc);
        const restore = oldText === "" ? [""] : splitLines(oldText);
        return joinLines([
          ...lines.slice(0, fromLine - 1),
          ...restore,
          ...lines.slice(fromLine - 1),
        ]);
      }
      return applyReplace(doc, fromLine, fromLine + newCount - 1, oldText);
    },
  };
}

export function insertLineOp(
  path: string,
  line: number,
  text: string,
): HumanOp {
  if (text.includes("\n")) {
    throw new Error("insertLineOp requires a single line");
  }
  return {
    kind: "insert_line",
    path,
    command: buildInsertLine(path, line, text),
    inverse: buildDeleteLines(path, line, line),
    apply: (doc) => applyInsert(doc, line, text),
    revert: (doc) => applyReplace(doc, line, line, ""),
  };
}

/** Contiguous line-span diff before → after as one HumanOp. */
export function opFromDocs(
  path: string,
  before: string,
  after: string,
): HumanOp | null {
  if (before === after) return null;
  const a = splitLines(before);
  const b = splitLines(after);
  let start = 0;
  while (start < a.length && start < b.length && a[start] === b[start]) {
    start += 1;
  }
  let endA = a.length - 1;
  let endB = b.length - 1;
  while (endA >= start && endB >= start && a[endA] === b[endB]) {
    endA -= 1;
    endB -= 1;
  }
  const fromLine = start + 1;
  const oldCount = endA >= start ? endA - start + 1 : 0;
  const newCount = endB >= start ? endB - start + 1 : 0;
  const oldText = endA >= start ? joinLines(a.slice(start, endA + 1)) : "";
  const newText = endB >= start ? joinLines(b.slice(start, endB + 1)) : "";

  // A bare newline: `insert` an empty line. Without this the only honest
  // description would be a whole-file write.
  if (oldCount === 0 && newCount === 1 && oldText === "" && newText === "") {
    return insertLineOp(path, fromLine, "");
  }
  if (oldText === "" && newText !== "" && !newText.includes("\n")) {
    return insertLineOp(path, fromLine, newText);
  }
  if (oldText === "" && newText !== "") {
    // Multi-line insert: there is no `insert` for a block, so fold it into the
    // nearest existing line. The inverse is then the replace that removes it.
    if (a.length === 0) {
      return {
        kind: "write",
        path,
        command: buildWrite(path, after),
        inverse: buildWrite(path, before),
        apply: () => after,
        revert: () => before,
      };
    }
    if (fromLine > a.length) {
      // Append multi-line at end: edit last line to last+new
      const last = a.length;
      const merged = `${a[last - 1]}\n${newText}`;
      return replaceLinesOp(path, last, last, merged, a[last - 1]!);
    }
    const shifted = `${newText}\n${a[fromLine - 1]}`;
    return replaceLinesOp(path, fromLine, fromLine, shifted, a[fromLine - 1]!);
  }
  if (oldText !== "") {
    const toLine = endA + 1;
    return replaceLinesOp(path, fromLine, toLine, newText, oldText, before);
  }
  return null;
}

export class EditSession {
  path: string;
  baseline: string;
  doc: string;
  pending: HumanOp[] = [];
  undoStack: HumanOp[] = [];
  redoStack: HumanOp[] = [];

  constructor(path: string, content: string) {
    this.path = path;
    this.baseline = content;
    this.doc = content;
  }

  noteChange(next: string): HumanOp | null {
    const before = this.doc;
    let op = opFromDocs(this.path, before, next);
    if (op === null && before !== next) {
      // Some document changes have no honest line-diff form (for example
      // deleting a line that was already empty). A whole-file `write` is a
      // real instruction with a real inverse, so nothing is left only in the
      // browser — the local buffer never becomes the authority.
      op = {
        kind: "write",
        path: this.path,
        command: buildWrite(this.path, next),
        inverse: buildWrite(this.path, before),
        apply: () => next,
        revert: () => before,
      };
    }
    this.doc = next;
    if (op === null) return null;
    this.undoStack.push(op);
    this.redoStack = [];
    this.pending.push(op);
    return op;
  }

  undo(): HumanOp | null {
    const op = this.undoStack.pop();
    if (op === undefined) return null;
    this.doc = op.revert(this.doc);
    this.redoStack.push(op);
    this.pending.push({
      kind: op.kind,
      path: op.path,
      command: op.inverse,
      inverse: op.command,
      apply: op.revert,
      revert: op.apply,
    });
    return op;
  }

  redo(): HumanOp | null {
    const op = this.redoStack.pop();
    if (op === undefined) return null;
    this.doc = op.apply(this.doc);
    this.undoStack.push(op);
    this.pending.push(op);
    return op;
  }

  takePending(): HumanOp[] {
    const batch = this.pending.slice();
    this.pending = [];
    return batch;
  }

  /**
   * Move the "synced" point. `doc` is the document the just-submitted batch
   * produced; passing it keeps edits typed while a sync was in flight marked
   * dirty instead of silently accepting them as synced.
   */
  markSynced(doc: string = this.doc): void {
    this.baseline = doc;
  }
}
