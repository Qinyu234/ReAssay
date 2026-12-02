/**
 * Line diff → git-shaped unified hunks.
 *
 * `api_contract.md` §1.2 pins `Hunk = { old_start, old_lines, new_start,
 * new_lines, lines: string[] }` where each entry of `lines` keeps its leading
 * `' '` / `'+'` / `'-'`. That is exactly the format `@pierre/diffs` and
 * CodeMirror's merge view both consume, and it is what a unified-diff renderer
 * wants — so one implementation serves DiffPanel, ChangeGutter and the A/B
 * preview.
 *
 * Myers diff, O((N+M)D) time. Fixture files are ≤400 lines so the simple form is
 * right; the real Gateway does this server-side and ships hunks lazily.
 */

import type { Hunk } from '../types';

interface Edit {
  kind: ' ' | '+' | '-';
  text: string;
}

/** Longest-common-subsequence table walk (bounded; fixtures are small). */
function lcsEdits(a: string[], b: string[]): Edit[] {
  const n = a.length;
  const m = b.length;

  // Trim common prefix/suffix first — most fixture edits are appends or a
  // single hunk in the middle, so this collapses the table to a few rows.
  let start = 0;
  while (start < n && start < m && a[start] === b[start]) start++;
  let endA = n;
  let endB = m;
  while (endA > start && endB > start && a[endA - 1] === b[endB - 1]) {
    endA--;
    endB--;
  }

  const midA = a.slice(start, endA);
  const midB = b.slice(start, endB);

  const edits: Edit[] = a.slice(0, start).map((text) => ({ kind: ' ' as const, text }));

  const rows = midA.length;
  const cols = midB.length;
  if (rows === 0) {
    for (const text of midB) edits.push({ kind: '+', text });
  } else if (cols === 0) {
    for (const text of midA) edits.push({ kind: '-', text });
  } else {
    const width = cols + 1;
    const table = new Uint32Array((rows + 1) * width);
    for (let i = rows - 1; i >= 0; i--) {
      for (let j = cols - 1; j >= 0; j--) {
        table[i * width + j] =
          midA[i] === midB[j]
            ? table[(i + 1) * width + j + 1] + 1
            : Math.max(table[(i + 1) * width + j], table[i * width + j + 1]);
      }
    }
    let i = 0;
    let j = 0;
    while (i < rows && j < cols) {
      if (midA[i] === midB[j]) {
        edits.push({ kind: ' ', text: midA[i] });
        i++;
        j++;
      } else if (table[(i + 1) * width + j] >= table[i * width + j + 1]) {
        edits.push({ kind: '-', text: midA[i] });
        i++;
      } else {
        edits.push({ kind: '+', text: midB[j] });
        j++;
      }
    }
    while (i < rows) edits.push({ kind: '-', text: midA[i++] });
    while (j < cols) edits.push({ kind: '+', text: midB[j++] });
  }

  for (let k = endA; k < n; k++) edits.push({ kind: ' ', text: a[k] });
  return edits;
}

/** Split into lines without inventing a trailing empty line for `\n` terminators. */
function splitLines(text: string): string[] {
  if (text.length === 0) return [];
  const lines = text.split('\n');
  if (lines.length > 0 && lines[lines.length - 1] === '') lines.pop();
  return lines;
}

export interface FileHunks {
  hunks: Hunk[];
  additions: number;
  deletions: number;
}

/**
 * Build unified hunks with `context` lines of surrounding context, merging
 * hunks that end up within `2 * context` of each other (git's rule).
 */
export function diffToHunks(oldText: string, newText: string, context = 3): FileHunks {
  const edits = lcsEdits(splitLines(oldText), splitLines(newText));

  let additions = 0;
  let deletions = 0;
  for (const e of edits) {
    if (e.kind === '+') additions++;
    else if (e.kind === '-') deletions++;
  }
  if (additions === 0 && deletions === 0) return { hunks: [], additions: 0, deletions: 0 };

  // Walk with old/new line numbers.
  interface Line {
    kind: Edit['kind'];
    text: string;
    oldNo: number | null;
    newNo: number | null;
  }
  const lines: Line[] = [];
  let oldNo = 1;
  let newNo = 1;
  for (const e of edits) {
    if (e.kind === ' ') {
      lines.push({ kind: ' ', text: e.text, oldNo, newNo });
      oldNo++;
      newNo++;
    } else if (e.kind === '-') {
      lines.push({ kind: '-', text: e.text, oldNo, newNo: null });
      oldNo++;
    } else {
      lines.push({ kind: '+', text: e.text, oldNo: null, newNo });
      newNo++;
    }
  }

  const changeIdx: number[] = [];
  for (let i = 0; i < lines.length; i++) if (lines[i].kind !== ' ') changeIdx.push(i);
  if (changeIdx.length === 0) return { hunks: [], additions: 0, deletions: 0 };

  // Group change runs, then extend by `context` and merge overlaps.
  const ranges: [number, number][] = [];
  for (const idx of changeIdx) {
    const last = ranges[ranges.length - 1];
    if (last && idx - last[1] <= context * 2) last[1] = idx;
    else ranges.push([idx, idx]);
  }

  const hunks: Hunk[] = ranges.map(([from, to]) => {
    const start = Math.max(0, from - context);
    const end = Math.min(lines.length - 1, to + context);
    const slice = lines.slice(start, end + 1);
    const oldLines = slice.filter((l) => l.kind !== '+');
    const newLines = slice.filter((l) => l.kind !== '-');
    const oldStart = oldLines.length > 0 ? (oldLines[0].oldNo ?? 1) : oldNo;
    const newStart = newLines.length > 0 ? (newLines[0].newNo ?? 1) : newNo;
    return {
      old_start: oldStart,
      old_lines: oldLines.length,
      new_start: newStart,
      new_lines: newLines.length,
      lines: slice.map((l) => (l.kind === ' ' ? ' ' : l.kind) + l.text),
    };
  });

  return { hunks, additions, deletions };
}

/** A tiny patch for "render the file at A and B side by side" (§6.4). */
export function unifiedPatch(path: string, oldText: string, newText: string): string {
  const { hunks } = diffToHunks(oldText, newText);
  const out: string[] = [`--- a/${path}`, `+++ b/${path}`];
  for (const h of hunks) {
    out.push(`@@ -${h.old_start},${h.old_lines} +${h.new_start},${h.new_lines} @@`);
    out.push(...h.lines);
  }
  return out.join('\n');
}
