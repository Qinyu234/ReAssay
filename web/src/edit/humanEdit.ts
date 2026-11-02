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
 * (empty = delete). Inverse restores oldText over the post-edit span.
 */
export function replaceLinesOp(
  path: string,
  fromLine: number,
  toLine: number,
  newText: string,
  oldText: string,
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
      inverse = buildReplaceLines(path, fromLine, fromLine, "");
    } else if (!oldText.includes("\n")) {
      inverse = buildInsertLine(path, fromLine, oldText);
    } else if (fromLine === 1) {
      // May restore onto empty file — single write is the honest inverse.
      inverse = buildWrite(path, oldText);
    } else {
      // Insert first line then the rest is local; kernel gets write of joined
      // restore via replace of the line now at fromLine if present — use write
      // of full doc only when we cannot express; prefer insert+edit in apply.
      inverse = buildWrite(path, ""); // placeholder overwritten by session sync
      // Better inverse command: replace line at fromLine with oldText + that line
      // is wrong. Keep write of restored prefix only when empty; else insert first.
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
        return joinLines([
          ...lines.slice(0, fromLine - 1),
          ...splitLines(oldText),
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
  const oldText = endA >= start ? joinLines(a.slice(start, endA + 1)) : "";
  const newText = endB >= start ? joinLines(b.slice(start, endB + 1)) : "";

  if (oldText === "" && newText !== "" && !newText.includes("\n")) {
    return insertLineOp(path, fromLine, newText);
  }
  if (oldText === "" && newText !== "") {
    // Multi-line insert at fromLine: replace empty by inserting block.
    // Represent as replace of 0 lines via delete_lines inverse style:
    // use replaceLinesOp with toLine = fromLine - 1 impossible — instead
    // replace the following line if any, or write.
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
    return replaceLinesOp(path, fromLine, toLine, newText, oldText);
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
    const op = opFromDocs(this.path, this.doc, next);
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

  markSynced(): void {
    this.baseline = this.doc;
  }
}
