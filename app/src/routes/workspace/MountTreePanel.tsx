/**
 * `MountTreePanel` — `@pierre/trees`, lazily expanded (`frontend.md` §4.1, §1).
 *
 * The panel never fetches a whole tree. It walks one directory level per
 * expansion with `tree.list` (keyset, ≤200), caches each level at the snapshot
 * pin, and feeds the accumulated paths to `@pierre/trees`, whose model is
 * path-keyed so adding one file re-renders one node (§5.3).
 *
 * Copy mounts get a distinct badge so a forked copy is never mistaken for the
 * live mount it came from.
 */

import { FileTree as Pierretree, useFileTree } from '@pierre/trees/react';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useGateway, useSnapQuery } from '../../state/gateway';
import type { TreeEntryItem } from '../../gateway/client';
import { useWorkspace } from './context';

interface DirNode {
  path: string;
  kind: 'file' | 'dir';
  loaded: boolean;
  expanded: boolean;
}

export function MountTreePanel() {
  const { wp_id, snap_id, selectedPath, selectPath, density } = useWorkspace();
  const gateway = useGateway();
  const [nodes, setNodes] = useState<Map<string, DirNode>>(new Map());
  const [rootPaths, setRootPaths] = useState<string[]>([]);
  const loadingRef = useRef(new Set<string>());

  const { data: rootsData } = useSnapQuery('roots', snap_id, wp_id, () =>
    gateway['workspace.list_roots']({ wp_id }),
  );
  const mounts = useMemo(() => rootsData?.roots ?? [], [rootsData]);

  /** Load exactly one directory level. */
  const loadDir = useCallback(
    async (dirPath: string) => {
      if (!snap_id || loadingRef.current.has(dirPath)) return;
      loadingRef.current.add(dirPath);
      try {
        const page = await gateway['tree.list']({
          wp_id,
          base_snap_id: snap_id,
          dir_path: dirPath,
          limit: 200,
        });
        setNodes((prev) => {
          const next = new Map(prev);
          for (const item of page.items) {
            next.set(item.path, {
              path: item.path,
              kind: item.kind,
              loaded: item.kind === 'file',
              expanded: next.get(item.path)?.expanded ?? false,
            });
          }
          const self = next.get(dirPath) ?? {
            path: dirPath,
            kind: 'dir' as const,
            loaded: true,
            expanded: true,
          };
          next.set(dirPath, { ...self, loaded: true, expanded: true });
          return next;
        });
      } finally {
        loadingRef.current.delete(dirPath);
      }
    },
    [gateway, snap_id, wp_id],
  );

  // Mount roots appear as soon as the snapshot pin is known.
  useEffect(() => {
    if (!snap_id || mounts.length === 0) return;
    setRootPaths(mounts.map((m) => m.mount_path));
    setNodes((prev) => {
      const next = new Map(prev);
      for (const mount of mounts) {
        if (!next.has(mount.mount_path)) {
          next.set(mount.mount_path, {
            path: mount.mount_path,
            kind: 'dir',
            loaded: false,
            expanded: false,
          });
        }
      }
      return next;
    });
  }, [mounts, snap_id]);

  // Reset the walk when the pin changes — a different snapshot is a different tree.
  useEffect(() => {
    setNodes(new Map());
    setRootPaths([]);
  }, [snap_id]);

  // Path list for the pierre model: only loaded nodes, so the tree never shows
  // a directory it has not actually read.
  const paths = useMemo(() => {
    const list: string[] = [];
    for (const node of nodes.values()) {
      if (node.kind === 'dir' && !node.loaded && !rootPaths.includes(node.path)) continue;
      list.push(node.path);
    }
    return list.sort();
  }, [nodes, rootPaths]);

  const { model } = useFileTree({
    paths,
    initialExpansion: 'closed',
    initialExpandedPaths: rootPaths,
    flattenEmptyDirectories: true,
    search: true,
    density: density === 'compact' ? 'compact' : 'default',
    onSelectionChange: (selected) => {
      const first = selected[0];
      if (!first) return;
      const node = nodes.get(first);
      if (node?.kind === 'file') selectPath(first);
    },
    unsafeCSS: `
      :host {
        --trees-fg: var(--fg-secondary);
        --trees-fg-override: var(--fg-secondary);
        --trees-fg-muted: var(--fg-muted);
        --trees-selected-bg-override: color-mix(in srgb, var(--accent) 16%, transparent);
        --trees-border-color-override: transparent;
        --trees-font: var(--font-mono);
        --trees-font-size: var(--fs-12);
      }
      button[data-type='item'] { border-radius: 0; }
    `,
  });

  // `@pierre/trees` cannot lazily fetch on its own; we drive expansion from the
  // model's selection/toggle events and load the level it just revealed.
  useEffect(() => {
    if (!model) return;
    const unsubscribe = model.onMutation('*', () => {
      const focused = model.getFocusedPath();
      if (!focused) return;
      const node = nodes.get(focused);
      if (node?.kind === 'dir' && !node.loaded) void loadDir(focused);
    });
    return unsubscribe;
  }, [model, nodes, loadDir]);

  // Load the first level of each mount so the panel is never a blank box.
  useEffect(() => {
    if (!snap_id) return;
    for (const mount of mounts) void loadDir(mount.mount_path);
  }, [mounts, snap_id, loadDir]);

  const copyMounts = useMemo(() => mounts.filter((m) => m.copy_of_snap_id), [mounts]);

  return (
    <div className="panel">
      <div className="panel__head">
        <span className="codicon codicon-files" aria-hidden />
        Mounts
        <div className="panel__head-actions">
          <span className="chip">{mounts.length}</span>
        </div>
      </div>

      {copyMounts.length > 0 ? (
        <div
          style={{
            display: 'flex',
            flexWrap: 'wrap',
            gap: 'var(--sp-4)',
            padding: 'var(--sp-4) var(--sp-8)',
            borderBottom: '1px solid color-mix(in srgb, var(--fg-faint) 30%, transparent)',
          }}
        >
          {copyMounts.map((mount) => (
            <span
              key={mount.mount_path}
              className="chip chip--write"
              title={`copy of ${mount.copy_of_snap_id}`}
            >
              <span className="codicon codicon-copy" style={{ fontSize: 10 }} aria-hidden />
              {mount.mount_path.split('/').slice(-1)[0]}
            </span>
          ))}
        </div>
      ) : null}

      <div className="panel__body panel__body--flush" style={{ padding: 'var(--sp-4) 0' }}>
        {paths.length === 0 ? (
          <div className="ghost-region" style={{ margin: 'var(--sp-8)', height: 80 }}>
            loading one level…
          </div>
        ) : (
          <Pierretree
            model={model}
            style={{ height: '100%' }}
            renderContextMenu={(item) => (
              <div style={{ padding: 'var(--sp-6) var(--sp-8)', fontSize: 'var(--fs-11)' }}>
                <div className="mono">{item.path}</div>
                <div className="dim" style={{ marginTop: 2 }}>
                  {item.kind}
                  {mounts.find((m) => item.path.startsWith(m.mount_path))?.copy_of_snap_id
                    ? ' · copy mount'
                    : ''}
                </div>
              </div>
            )}
          />
        )}
      </div>

      <div className="panel__footer">
        {selectedPath ? <span className="truncate">{selectedPath}</span> : 'no file selected'}
      </div>
    </div>
  );
}

export type { TreeEntryItem };
