/**
 * LogicalLineSpan ↔ VisualDOMBlock (`docs/workspace.md` §3, `frontend.md` §0).
 *
 * RPC / Source speak **logical lines** (`1..N` on `\n`, windowed via `fs_sed_r`).
 * Rendered HTML speaks **visual blocks**. Toggling Source ↔ Rendered (and
 * squeezing the read pane when Edit opens) must keep the same logical line in
 * view — never a raw scroll-pixel ratio across different layouts.
 */

/** 1-based inclusive span over `\n`-split source. */
export interface LogicalLineSpan {
  start: number;
  end: number;
}

/** One rendered DOM block mapped back to a logical span. */
export interface VisualDOMBlock {
  id: string;
  span: LogicalLineSpan;
}

export const LL_START_ATTR = 'data-ll-start';
export const LL_END_ATTR = 'data-ll-end';
export const VDB_ATTR = 'data-vdb';

/** Absolute logical line for a 1-based line inside a window starting at `windowStart`. */
export function absoluteLogicalLine(windowStart: number, localLine1: number): number {
  return windowStart + localLine1 - 1;
}

/** Local 1-based line inside a window for an absolute logical line. */
export function localLogicalLine(windowStart: number, absoluteLine: number): number {
  return absoluteLine - windowStart + 1;
}

export function wrapVisualBlock(
  htmlTagOpenClose: string,
  span: LogicalLineSpan,
  id: string,
): string {
  // htmlTagOpenClose is like `<p>...</p>` or `<h2>...</h2>`.
  const insert = ` ${LL_START_ATTR}="${span.start}" ${LL_END_ATTR}="${span.end}" ${VDB_ATTR}="${id}"`;
  return htmlTagOpenClose.replace(/^<([a-z0-9]+)\b/i, `<$1${insert}`);
}

/** Pick the VisualDOMBlock that contains `line` (absolute); nearest if none. */
export function blockForLogicalLine(
  blocks: VisualDOMBlock[],
  line: number,
): VisualDOMBlock | undefined {
  if (blocks.length === 0) return undefined;
  const hit = blocks.find((b) => line >= b.span.start && line <= b.span.end);
  if (hit) return hit;
  let best = blocks[0];
  let bestDist = Math.abs(line - best.span.start);
  for (const b of blocks) {
    const d = Math.min(Math.abs(line - b.span.start), Math.abs(line - b.span.end));
    if (d < bestDist) {
      best = b;
      bestDist = d;
    }
  }
  return best;
}
