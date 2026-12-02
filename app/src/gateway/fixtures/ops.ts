/**
 * Content-edit combinators for fixtures.
 *
 * Edits are `(prev) => next` closures, which is why a transaction authored once
 * still applies correctly years later in the log: it composes with whatever the
 * previous commit produced rather than assuming a snapshot.
 *
 * `append` and `replace` are the only two shapes the fixture transcript needs;
 * `replace` is no-false-negative because a missing anchor returns the input
 * unchanged and the resulting tree digest simply does not move.
 */

import type { Edit } from './tree';

/** Append a block, keeping exactly one trailing newline boundary. */
export const append =
  (addition: string): Edit =>
  (prev) =>
    prev.length === 0 ? addition : prev.endsWith('\n') ? prev + addition : prev + '\n' + addition;

/** Replace the first exact occurrence of `from` with `to`. */
export const replace =
  (from: string, to: string): Edit =>
  (prev) => {
    const index = prev.indexOf(from);
    return index < 0 ? prev : prev.slice(0, index) + to + prev.slice(index + from.length);
  };
