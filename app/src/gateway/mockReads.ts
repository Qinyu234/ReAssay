/**
 * Read-side projections used by `MockGateway`.
 *
 * Pure functions over the fixture world: directory listing, file windows, tree
 * digest scoping. Keeping them out of the gateway class is what lets the class
 * stay under the file budget and keeps each function under the complexity budget.
 */

import type { Page } from './client';
import type { ChangedPath, EhDiffResult, Hunk, TreeEntry } from './types';
import { diffToHunks } from './fixtures/diff';
import { MAX_PAGE_SIZE, paginate } from './pagination';
import { countLines, subtreeDigest, type FileNode, type Tree, type World } from './fixtures';

/** One level of a Merkle tree, keyset by path. */
export function listDirectory(
  _world: World,
  tree: Tree,
  dirPath: string,
  limit: number | undefined,
  cursor: string | undefined,
): Page<TreeEntry> {
  const prefix = dirPath === '' ? '' : dirPath.replace(/\/+$/, '') + '/';
  const entries = new Map<string, TreeEntry>();

  for (const [path, node] of [...tree].sort(([a], [b]) => a.localeCompare(b))) {
    if (!prefix || !path.startsWith(prefix)) continue;
    const rest = path.slice(prefix.length);
    if (rest.length === 0) continue;
    const slash = rest.indexOf('/');
    const name = slash < 0 ? rest : rest.slice(0, slash);
    const childPath = prefix + name;
    if (entries.has(childPath)) continue;
    entries.set(
      childPath,
      slash >= 0
        ? { name, path: childPath, kind: 'dir', tree_sha256: subtreeDigest(tree, childPath) }
        : {
            name,
            path: childPath,
            kind: 'file',
            size: node.size,
            exec: node.exec,
            blob_sha256: node.blob_sha256,
          },
    );
  }

  const rows = [...entries.values()].sort((a, b) =>
    a.kind === b.kind ? a.name.localeCompare(b.name) : a.kind === 'dir' ? -1 : 1,
  );
  return paginate<TreeEntry>(rows, limit, cursor, (row) => ({ p: row.path }));
}

/** Resolve a path, allowing a unique suffix match for mount-relative refs. */
export function resolveFile(tree: Tree, path: string): FileNode | undefined {
  const direct = tree.get(path);
  if (direct) return direct;
  const matches = [...tree.values()].filter((node) => node.path.endsWith('/' + path));
  return matches.length === 1 ? matches[0] : undefined;
}

/** A 1-based inclusive line window, capped at 2000 lines (`fs_sed_r`). */
export function readWindow(node: FileNode, startLine: number, endLine: number) {
  const lines = node.content.split('\n');
  if (lines.length > 0 && lines[lines.length - 1] === '') lines.pop();
  const cappedEnd = Math.min(endLine, startLine + MAX_PAGE_SIZE * 10 - 1);
  return {
    lines: lines.slice(startLine - 1, cappedEnd),
    total_lines: lines.length,
  };
}

/** Whole-file hunk, used when a diff side is added or removed. */
function wholeFileHunk(content: string, removed = false): Hunk {
  const lines = content.split('\n');
  if (lines.length > 0 && lines[lines.length - 1] === '') lines.pop();
  return {
    old_start: removed ? 1 : 0,
    old_lines: removed ? lines.length : 0,
    new_start: removed ? 0 : 1,
    new_lines: removed ? 0 : lines.length,
    lines: lines.map((line) => (removed ? '-' : '+') + line),
  };
}

/** Hunks are attached only when the whole diff is ≤50 paths (pinned). */
export const HUNK_PATH_BUDGET = 50;

/**
 * `eh.diff` projection. `object.kind = 'path'` narrows to one file, which is how
 * DiffPanel loads hunks lazily per row.
 */
export function diffBetween(
  world: World,
  aSnap: string,
  bSnap: string,
  pathRef?: string,
): EhDiffResult {
  const treeA = world.trees.get(aSnap) ?? new Map();
  const treeB = world.trees.get(bSnap) ?? new Map();

  let paths = [...new Set([...treeA.keys(), ...treeB.keys()])].sort();
  if (pathRef) {
    const resolved = paths.includes(pathRef)
      ? pathRef
      : paths.find((path) => path.endsWith('/' + pathRef));
    paths = resolved ? [resolved] : [];
  }

  const changed: ChangedPath[] = paths.flatMap((path): ChangedPath[] => {
    const before = treeA.get(path);
    const after = treeB.get(path);
    if (!before && !after) return [];
    if (before && after && before.blob_sha256 === after.blob_sha256) return [];
    if (!before) return [{ path, kind: 'added', hunks: [wholeFileHunk(after!.content)] }];
    if (!after) return [{ path, kind: 'removed', hunks: [wholeFileHunk(before.content, true)] }];
    return [{ path, kind: 'modified', hunks: diffToHunks(before.content, after.content).hunks }];
  });

  if (changed.length > HUNK_PATH_BUDGET) {
    return { changed_paths: changed.map(({ path, kind }) => ({ path, kind })) };
  }
  return { changed_paths: changed };
}

/** Number of changed paths between two snapshots (counts only, no hunks shipped). */
export function changedPathCount(world: World, aSnap: string, bSnap: string): number {
  return diffBetween(world, aSnap, bSnap).changed_paths.length;
}

export { countLines };
