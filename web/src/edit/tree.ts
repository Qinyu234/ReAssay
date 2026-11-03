/**
 * File tree for the Edit sidebar's Files panel.
 *
 * The kernel gives us a flat list of paths for the current snapshot; folders
 * only exist as prefixes. This module turns that list into a sorted tree and
 * flattens it for one-dimensional row rendering + keyboard navigation — the
 * same shape VS Code's explorer presents (focus row, collapse state, Enter to
 * open). It is deliberately DOM-free so it can be checked without a browser.
 */

export interface TreeNode {
  /** Last path segment, shown in the row. */
  name: string;
  /** Full workspace path (folders included). */
  path: string;
  kind: "dir" | "file";
  children: TreeNode[];
}

export interface FlatRow {
  node: TreeNode;
  depth: number;
  /** Whether this row is a folder that is currently open. */
  expanded: boolean;
}

function compare(a: TreeNode, b: TreeNode): number {
  if (a.kind !== b.kind) return a.kind === "dir" ? -1 : 1;
  return a.name.localeCompare(b.name);
}

function sortTree(nodes: TreeNode[]): void {
  nodes.sort(compare);
  for (const node of nodes) {
    if (node.children.length > 0) sortTree(node.children);
  }
}

/** Build a folder tree from flat paths. Folders come from path prefixes. */
export function buildFileTree(paths: readonly string[]): TreeNode[] {
  const roots: TreeNode[] = [];
  const dirs = new Map<string, TreeNode>();

  for (const full of paths) {
    const segments = full.split("/").filter((segment) => segment !== "");
    if (segments.length === 0) continue;

    let siblings = roots;
    let prefix = "";
    for (let index = 0; index < segments.length; index += 1) {
      const name = segments[index]!;
      const path = prefix === "" ? name : `${prefix}/${name}`;
      const isFile = index === segments.length - 1;

      if (isFile) {
        // Real workspaces cannot have a file and a folder at the same path.
        // If the input somehow does, the folder wins so its children stay
        // reachable; a duplicate leaf is not drawn twice.
        if (dirs.has(path)) continue;
        if (siblings.some((item) => item.name === name)) continue;
        siblings.push({ name, path, kind: "file", children: [] });
      } else {
        let node = dirs.get(path);
        if (node === undefined) {
          const clash = siblings.find((item) => item.name === name);
          if (clash !== undefined && clash.kind === "file") {
            // Path order can put the file first; promote the row to a folder.
            clash.kind = "dir";
            node = clash;
          } else {
            node = { name, path, kind: "dir", children: [] };
            siblings.push(node);
          }
          dirs.set(path, node);
        }
        siblings = node.children;
      }
      prefix = path;
    }
  }

  sortTree(roots);
  return roots;
}

/**
 * Flatten the tree into visible rows. `collapsed` holds folder paths that are
 * closed; everything else is open (new folders appear open by default).
 */
export function flattenTree(
  roots: readonly TreeNode[],
  collapsed: ReadonlySet<string>,
): FlatRow[] {
  const rows: FlatRow[] = [];
  const walk = (nodes: readonly TreeNode[], depth: number): void => {
    for (const node of nodes) {
      const isOpen = node.kind === "dir" && !collapsed.has(node.path);
      rows.push({ node, depth, expanded: isOpen });
      if (isOpen) walk(node.children, depth + 1);
    }
  };
  walk(roots, 0);
  return rows;
}

/** Parent folder path, or `null` at the root. */
export function parentPath(path: string): string | null {
  const cut = path.lastIndexOf("/");
  return cut <= 0 ? null : path.slice(0, cut);
}
