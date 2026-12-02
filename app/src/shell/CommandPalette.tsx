/**
 * `⌘K` command palette (`frontend.md` §3).
 *
 * The palette indexes exactly what the spec says: files by mount path, sessions
 * by id/task, branches by id, tree nodes by `snap_id`/`hlc`. It is not a second
 * navigation surface — every row resolves to an existing route or panel action.
 * File rows are produced from a lazily-walked directory listing, so the index
 * never pulls a whole tree up front.
 */

import { Command } from 'cmdk';
import { useEffect, useMemo, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useBranches, useSessions, useDirectory } from '../state/queries';
import { useCursorStore } from '../state/stores';
import { useGateway } from '../state/gateway';

interface PaletteProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  /** Mount paths to index; the shell passes the workspace roots. */
  mounts: string[];
}

interface Row {
  id: string;
  label: string;
  hint: string;
  icon: string;
  group: string;
  run: () => void;
}

export function CommandPalette({ open, onOpenChange, mounts }: PaletteProps) {
  const navigate = useNavigate();
  const gateway = useGateway();
  const { wp_id, branch_id, snap_id, pinTo } = useCursorStore();
  const branches = useBranches(wp_id);
  const sessions = useSessions(wp_id);
  const [query, setQuery] = useState('');
  const [fileHits, setFileHits] = useState<{ path: string }[]>([]);

  const root = mounts[0];
  const rootListing = useDirectory(wp_id, snap_id, root ?? '', {
    enabled: Boolean(root && snap_id),
  });

  // Index one level of each mount (never the whole tree) plus the known paths.
  useEffect(() => {
    if (!open || !wp_id || !snap_id || mounts.length === 0) return;
    let cancelled = false;
    void (async () => {
      const hits: { path: string }[] = [];
      for (const mount of mounts.slice(0, 4)) {
        try {
          const page = await gateway['tree.list']({
            wp_id,
            base_snap_id: snap_id,
            dir_path: mount,
            limit: 200,
          });
          for (const item of page.items.slice(0, 120)) hits.push({ path: item.path });
        } catch {
          /* a mount may be unreadable at this pin; skip it */
        }
      }
      if (!cancelled) setFileHits(hits);
    })();
    return () => {
      cancelled = true;
    };
  }, [open, wp_id, snap_id, mounts, gateway]);

  const rows = useMemo<Row[]>(() => {
    const out: Row[] = [];

    for (const mount of mounts) {
      out.push({
        id: `mount:${mount}`,
        label: mount,
        hint: 'mount root',
        icon: 'codicon-root-folder',
        group: 'Files',
        run: () => navigate(`/w/files?path=${encodeURIComponent(mount)}`),
      });
    }

    for (const hit of fileHits) {
      const name = hit.path.split('/').pop() ?? hit.path;
      out.push({
        id: `file:${hit.path}`,
        label: name,
        hint: hit.path,
        icon: hit.path.includes('.') ? 'codicon-file-code' : 'codicon-folder',
        group: 'Files',
        run: () => navigate(`/w/files?path=${encodeURIComponent(hit.path)}`),
      });
    }

    for (const branch of branches.data?.branches ?? []) {
      out.push({
        id: `branch:${branch.branch_id}`,
        label: branch.branch_id,
        hint: `head ${branch.head_snap_id} · v${branch.version_seq}`,
        icon: 'codicon-git-branch',
        group: 'Branches',
        run: () => {
          if (branch.head_hlc) pinTo(branch.head_snap_id, branch.head_hlc, branch.branch_id);
          else useCursorStore.getState().setBranch(branch.branch_id);
          navigate(`/tree?branch=${encodeURIComponent(branch.branch_id)}`);
        },
      });
    }

    for (const session of sessions.data?.items ?? []) {
      out.push({
        id: `session:${session.session_id}`,
        label: session.session_id,
        hint: `${session.wait_state} · ${session.model_spec.model_id}`,
        icon: 'codicon-comment-discussion',
        group: 'Sessions',
        run: () => navigate(`/s/${session.session_id}`),
      });
    }

    if (branch_id && snap_id) {
      out.push({
        id: `snap:${snap_id}`,
        label: snap_id,
        hint: `${branch_id} · current pin`,
        icon: 'codicon-history',
        group: 'Nodes',
        run: () => navigate(`/w/files?at=${encodeURIComponent(snap_id)}`),
      });
    }

    return out;
  }, [mounts, fileHits, branches.data, sessions.data, branch_id, snap_id, navigate, pinTo]);

  // Reset the query each time the palette closes.
  useEffect(() => {
    if (!open) setQuery('');
  }, [open]);

  return (
    <Command.Dialog
      open={open}
      onOpenChange={onOpenChange}
      label="Command palette"
      shouldFilter
      loop
    >
      <Command.Input
        autoFocus
        value={query}
        onValueChange={setQuery}
        placeholder="Go to file, session, branch, or snapshot…"
      />
      <Command.List>
        <Command.Empty>
          No match. The palette indexes mounts, sessions, branches and pins.
        </Command.Empty>
        {['Files', 'Sessions', 'Branches', 'Nodes'].map((group) => {
          const groupRows = rows.filter((row) => row.group === group);
          if (groupRows.length === 0) return null;
          return (
            <Command.Group key={group} heading={group}>
              {groupRows.map((row) => (
                <Command.Item
                  key={row.id}
                  value={`${row.label} ${row.hint}`}
                  onSelect={() => {
                    row.run();
                    onOpenChange(false);
                  }}
                >
                  <span className={`codicon ${row.icon}`} aria-hidden />
                  <span className="mono">{row.label}</span>
                  <span className="dim truncate" style={{ marginLeft: 'auto', fontSize: 10.5 }}>
                    {row.hint}
                  </span>
                </Command.Item>
              ))}
            </Command.Group>
          );
        })}
      </Command.List>
      <div
        style={{
          borderTop: '1px solid var(--border)',
          padding: '6px 12px',
          fontSize: 10.5,
          color: 'var(--fg-dim)',
          display: 'flex',
          gap: 14,
        }}
      >
        <span>↑↓ navigate</span>
        <span>↵ open</span>
        <span>esc close</span>
        <span style={{ marginLeft: 'auto' }}>
          {rootListing.isLoading ? 'indexing one level…' : `${rows.length} indexed`}
        </span>
      </div>
    </Command.Dialog>
  );
}
