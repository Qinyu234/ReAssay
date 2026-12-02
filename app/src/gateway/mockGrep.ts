/**
 * `context.grep` and `fs.grep` projections (`api_contract.md` §1.3/§1.5).
 *
 * Separated because both compile a RE2-class pattern and walk canonical payloads;
 * a bad pattern is a boundary error (`ErrPathRejected`), not a crash.
 */

import type { FsGrepArgs } from './client';
import { GatewayError } from './errors';
import { MAX_PAGE_SIZE } from './pagination';
import type { ContextEvent } from './types';
import type { Tree } from './fixtures';

/** Matches per event block, so one noisy block cannot flood the result set. */
const MATCHES_PER_BLOCK = 8;

export interface GrepMatch {
  seq: number;
  block_index: number;
  start: number;
  end: number;
}

export function grepEvents(events: ContextEvent[], pattern: string): GrepMatch[] {
  const matcher = compilePattern(pattern);
  return events.flatMap((event) =>
    event.blocks.flatMap((block, blockIndex) => {
      const haystack =
        block.kind === 'text' ? block.text : block.kind === 'tool_call' ? block.args_json : '';
      if (!haystack) return [];
      return [...haystack.matchAll(matcher)].slice(0, MATCHES_PER_BLOCK).map((match) => ({
        seq: event.seq,
        block_index: blockIndex,
        start: match.index ?? 0,
        end: (match.index ?? 0) + match[0].length,
      }));
    }),
  );
}

export function grepTree(
  tree: Tree,
  args: FsGrepArgs,
): { path: string; line: number; text: string }[] {
  const matcher = compilePattern(args.pattern);
  const items: { path: string; line: number; text: string }[] = [];

  for (const [path, node] of [...tree].sort(([a], [b]) => a.localeCompare(b))) {
    if (args.path_prefix && !path.startsWith(args.path_prefix)) continue;
    if (items.length >= MAX_PAGE_SIZE) break;
    node.content.split('\n').forEach((line, index) => {
      matcher.lastIndex = 0;
      if (items.length < MAX_PAGE_SIZE && matcher.test(line)) {
        items.push({ path, line: index + 1, text: line });
      }
    });
  }
  return items;
}

function compilePattern(pattern: string): RegExp {
  try {
    return new RegExp(pattern, 'gi');
  } catch {
    throw new GatewayError('ErrPathRejected', { pattern });
  }
}
