export interface LogicalLineSpan {
  start: number;
  end: number;
}

export interface VisualDOMBlock {
  id: string;
  span: LogicalLineSpan;
}

export const LL_START_ATTR = 'data-ll-start';
export const LL_END_ATTR = 'data-ll-end';
export const VDB_ATTR = 'data-vdb';

export function absoluteLogicalLine(windowStart: number, localLine1: number): number {
  return windowStart + localLine1 - 1;
}

export function localLogicalLine(windowStart: number, absoluteLine: number): number {
  return absoluteLine - windowStart + 1;
}

export function wrapVisualBlock(
  htmlTagOpenClose: string,
  span: LogicalLineSpan,
  id: string,
): string {
  const insert = ` ${LL_START_ATTR}="${span.start}" ${LL_END_ATTR}="${span.end}" ${VDB_ATTR}="${id}"`;
  return htmlTagOpenClose.replace(/^<([a-z0-9]+)\b/i, `<$1${insert}`);
}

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
