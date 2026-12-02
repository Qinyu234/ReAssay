/**
 * Tree primitives: the in-memory analogue of `file_trees` + `file_blobs`.
 *
 * A `Tree` is the flattened path → node map for one snapshot. `applyOps`
 * replays one `tx_log` row's `forward_ops_json`, which is exactly what the real
 * `eh.commit_batch` does, so derived snapshots agree with the log by
 * construction.
 */

export interface FileNode {
  path: string;
  content: string;
  exec: boolean;
  blob_sha256: string;
  size: number;
}

export type Tree = Map<string, FileNode>;

/** A content edit, applied to whatever the previous snapshot held. */
export type Edit = (prev: string) => string;

export type TreeOp =
  | { kind: 'write'; path: string; content: string | Edit; exec?: boolean }
  | { kind: 'rm'; path: string }
  | { kind: 'mv'; from: string; to: string };

const HEX = '0123456789abcdef';

/**
 * Deterministic display digest. Not SHA-256 — it exists so fixtures are stable
 * across reloads and two runs of the app never disagree about a `blob_sha256`.
 */
export function fakeSha(input: string, len = 64): string {
  let h1 = 0x811c9dc5;
  let h2 = 0x01000193;
  let h3 = 0x9e3779b9;
  let h4 = 0x85ebca6b;
  for (let i = 0; i < input.length; i++) {
    const c = input.charCodeAt(i);
    h1 = Math.imul(h1 ^ c, 0x01000193) >>> 0;
    h2 = Math.imul(h2 + c, 0x85ebca6b) >>> 0;
    h3 = Math.imul(h3 ^ (c + i), 0xc2b2ae35) >>> 0;
    h4 = (h4 + Math.imul(c, 0x27d4eb2f)) >>> 0;
  }
  let out = '';
  let x = h1;
  while (out.length < len) {
    x = Math.imul(x ^ h2 ^ h3 ^ h4, 0x9e3779b1) >>> 0;
    h2 = (h2 ^ x) >>> 0;
    h3 = (h3 + 0x6d2b79f5) >>> 0;
    out +=
      HEX[(x >>> 28) & 0xf] +
      HEX[(x >>> 24) & 0xf] +
      HEX[(x >>> 16) & 0xf] +
      HEX[(x >>> 8) & 0xf] +
      HEX[x & 0xf];
  }
  return out.slice(0, len);
}

export function sha256Of(text: string): string {
  return fakeSha('blob:' + text, 64);
}

export function makeNode(path: string, content: string, exec = false): FileNode {
  return {
    path,
    content,
    exec,
    blob_sha256: sha256Of(content),
    size: new TextEncoder().encode(content).length,
  };
}

/** Structural copy: callers may mutate the result freely. */
export function cloneTree(tree: Tree): Tree {
  const next: Tree = new Map();
  for (const [key, node] of tree) next.set(key, { ...node });
  return next;
}

/** Replay one transaction's forward ops onto a base tree. */
export function applyOps(tree: Tree, ops: TreeOp[]): Tree {
  const next = cloneTree(tree);
  for (const op of ops) {
    if (op.kind === 'write') {
      const prev = next.get(op.path)?.content ?? '';
      const content = typeof op.content === 'function' ? op.content(prev) : op.content;
      next.set(op.path, makeNode(op.path, content, op.exec ?? false));
    } else if (op.kind === 'rm') {
      next.delete(op.path);
    } else {
      const node = next.get(op.from);
      if (node) {
        next.delete(op.from);
        next.set(op.to, { ...node, path: op.to });
      }
    }
  }
  return next;
}

/** Merkle-ish digest of a whole tree (`snapshots.root_tree_sha256`). */
export function treeDigest(tree: Tree): string {
  const parts: string[] = [];
  for (const path of [...tree.keys()].sort()) {
    const node = tree.get(path)!;
    parts.push(`${path}\u0000${node.blob_sha256}\u0000${node.exec ? 1 : 0}`);
  }
  return fakeSha(parts.join('\n'), 64);
}

/** Digests of a subtree, for `file_trees` directory entries. */
export function subtreeDigest(tree: Tree, dirPath: string): string {
  const parts: string[] = [];
  for (const [path, node] of [...tree].sort(([a], [b]) => a.localeCompare(b))) {
    if (path.startsWith(dirPath + '/')) parts.push(`${path}\u0000${node.blob_sha256}`);
  }
  return sha256Of(parts.join('\n'));
}

/** Fork a tree into an isolated copy mount by rewriting its path prefix. */
export function copyMountTree(tree: Tree, fromPrefix: string, toPrefix: string): Tree {
  const next: Tree = new Map();
  for (const [path, node] of tree) {
    if (!path.startsWith(fromPrefix + '/')) continue;
    const moved = `${toPrefix}/${path.slice(fromPrefix.length + 1)}`;
    next.set(moved, { ...node, path: moved });
  }
  return next;
}

export function countLines(text: string): number {
  if (text.length === 0) return 0;
  let n = 1;
  for (let i = 0; i < text.length; i++) if (text.charCodeAt(i) === 10) n++;
  return text.endsWith('\n') ? n - 1 : n;
}
