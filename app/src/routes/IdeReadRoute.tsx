import { useEffect, useState } from 'react';
import { useCursor } from '../state/cursor';
import { useGateway } from '../state/gateway';
import { FileTree } from './FileTree';
import { SourceView } from './SourceView';
import { DiffInspector } from './ide/DiffInspector';
import type { ChangedPath } from '../gateway/types';

export function IdeReadRoute() {
  const gateway = useGateway();
  const wp = useCursor((s) => s.wp_id);
  const branch = useCursor((s) => s.branch_id);
  const snap = useCursor((s) => s.snap_id);
  const pinned = useCursor((s) => s.pinned);
  const follow = useCursor((s) => s.follow);
  const open_files = useCursor((s) => s.open_files);
  const active_file = useCursor((s) => s.active_file);
  const minimized_files = useCursor((s) => s.minimized_files);
  const scrub_scope = useCursor((s) => s.scrub_scope);
  const openFile = useCursor((s) => s.openFile);
  const closeFile = useCursor((s) => s.closeFile);
  const setActiveFile = useCursor((s) => s.setActiveFile);
  const setScrubScope = useCursor((s) => s.setScrubScope);
  const [changed, setChanged] = useState<ChangedPath[]>([]);
  const [roots, setRoots] = useState<string[]>([]);
  const [view, setView] = useState<'source' | 'rendered'>('source');

  const currentFile = active_file;
  const markdown = /\.(md|markdown|mdx)$/i.test(currentFile ?? '');

  useEffect(() => {
    if (!markdown && view === 'rendered') setView('source');
  }, [markdown, view]);

  useEffect(() => {
    // SAFETY: scrub scope follows selected file or workspace.
    setScrubScope(currentFile ? { kind: 'file', target: currentFile } : { kind: 'global' });
  }, [currentFile, setScrubScope]);

  useEffect(() => {
    if (!wp) return;
    let cancelled = false;
    gateway['workspace.list_roots']({ wp_id: wp })
      .then((res) => {
        if (!cancelled) setRoots(res.roots.map((r) => `${r.mount_path} -> ${r.host_path}`));
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [gateway, wp]);

  useEffect(() => {
    if (!snap) return;
    let cancelled = false;
    void (async () => {
      try {
        const info = await gateway['snapshot.get']({ snap_id: snap });
        if (cancelled) return;
        const parent = info.parent_snap_id;
        if (!parent) {
          setChanged([]);
          return;
        }
        const diff = await gateway['history.diff']({
          object: { kind: 'workspace', ref: snap },
          a: { snap_id: parent },
          b: { snap_id: snap },
        });
        if (!cancelled) setChanged(diff.changed_paths);
      } catch {
        if (!cancelled) setChanged([]);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [gateway, snap]);

  const observingTarget = pinned && scrub_scope.kind === 'file' ? currentFile : null;
  const collapsedFiles = currentFile
    ? Array.from(
        new Set([...minimized_files, ...open_files.filter((file) => file !== currentFile)]),
      ).filter((file) => open_files.includes(file) && file !== currentFile)
    : [];
  const scopeLabel =
    currentFile && scrub_scope.kind === 'file'
      ? `scope: file (${currentFile})`
      : 'scope: global workspace';

  const closeAllFiles = () => {
    open_files.forEach((file) => closeFile(file));
  };

  const restoreHead = () => {
    if (!wp || !branch) return;
    void gateway['history.query']({ wp_id: wp, branch_id: branch })
      .then((page) => {
        const head = page.items[page.items.length - 1];
        if (!head) return;
        follow(head.branch_id, head.new_snap_id, {
          wall_ms: head.hlc_wall_ms,
          counter: head.hlc_counter,
        });
      })
      .catch(() => undefined);
  };

  return (
    <section className="surface">
      <header className="toolbar surface-head">
        <div className="surface-title">
          <span className="surface-kicker mono">Surface 1</span>
          <strong>IDE / Read</strong>
        </div>
        <div className="crumbs" title={`${wp || '-'} / ${currentFile ?? 'no file open'}`}>
          <span className="mono">{wp || 'workspace'}</span>
          <span className="crumb-sep">/</span>
          <span className="mono">{currentFile ?? 'no file open'}</span>
        </div>
        <div className="segmented" role="group" aria-label="File view mode">
          <button
            type="button"
            className={view === 'source' ? 'active' : ''}
            onClick={() => setView('source')}
            aria-pressed={view === 'source'}
          >
            Source
          </button>
          <button
            type="button"
            className={view === 'rendered' ? 'active' : ''}
            onClick={() => setView('rendered')}
            disabled={!markdown}
            title={
              markdown
                ? 'Basic rendered preview; no HTML execution'
                : 'Rendered preview is only for markdown'
            }
            aria-pressed={view === 'rendered'}
          >
            Rendered
          </button>
        </div>
        <span className="toolbar-spacer" />
        <span className={`chip${pinned ? ' chip--pinned' : ' chip--live'}`}>
          {pinned ? 'pinned · read only' : 'follow head'}
        </span>
        <span className="mono muted small" title={snap}>
          snap {shortId(snap)}
        </span>
      </header>
      <div className="surface-3col">
        <aside className="panel panel--nav">
          <div className="panel-head">
            <span>Explorer</span>
            <span className="panel-head__meta mono">{changed.length} changed</span>
          </div>
          <div className="panel-body">
            <div className="panel-subhead">Files</div>
            <FileTree wpId={wp} snapId={snap} selected={currentFile ?? ''} onSelect={openFile} />
            <div className="panel-subhead">Changed at snap</div>
            {changed.length === 0 ? (
              <div className="empty compact">No changes vs parent.</div>
            ) : (
              <ul className="list changed-list">
                {changed.map((entry) => (
                  <li key={entry.path}>
                    <button
                      type="button"
                      className={`list-item changed-item${entry.path === currentFile ? ' active' : ''}`}
                      onClick={() => openFile(entry.path)}
                      title={entry.path}
                    >
                      <span className={`kind-dot kind-${entry.kind}`} aria-hidden="true" />
                      <span className="mono truncate">{entry.path}</span>
                      <span className={`kind-${entry.kind}`}>{entry.kind}</span>
                    </button>
                  </li>
                ))}
              </ul>
            )}
            <div className="panel-subhead">Mounts</div>
            <ul className="list mount-list">
              {roots.map((root) => (
                <li key={root} className="muted mono mount-row" title={root}>
                  {root}
                </li>
              ))}
            </ul>
          </div>
        </aside>
        <main
          className="center-stage center-stage--borderless"
          style={{ border: 'none', borderRadius: 0 }}
        >
          <div
            className="read-tabbar"
            role="tablist"
            aria-label="Open files"
            style={{
              display: 'flex',
              alignItems: 'center',
              gap: 8,
              padding: '6px 10px',
              minHeight: 38,
              borderBottom: '1px solid var(--border-subtle)',
              overflowX: 'auto',
            }}
          >
            {open_files.length > 0 ? (
              <>
                {observingTarget ? (
                  <>
                    <div
                      className="read-tab read-tab--active"
                      role="tab"
                      aria-selected="true"
                      style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}
                    >
                      <button
                        type="button"
                        className="btn btn--ghost btn--sm"
                        onClick={() => setActiveFile(observingTarget)}
                        title={observingTarget}
                      >
                        <span className="mono read-tab__label">{baseName(observingTarget)}</span>
                      </button>
                      <span className="chip chip--pinned">observing file time</span>
                      <button
                        type="button"
                        className="mini-btn read-tab__close"
                        aria-label={`Close ${observingTarget}`}
                        title={`Close ${observingTarget}`}
                        onClick={(event) => {
                          event.stopPropagation();
                          closeFile(observingTarget);
                        }}
                      >
                        ×
                      </button>
                    </div>
                    {collapsedFiles.length > 0 ? (
                      <button
                        type="button"
                        className="chip read-tabbar__minimized"
                        onClick={() => openFile(collapsedFiles[0])}
                        title={collapsedFiles.join(', ')}
                      >
                        +{collapsedFiles.length} minimized during scrub
                      </button>
                    ) : null}
                    {collapsedFiles.map((file) => (
                      <div
                        key={file}
                        className="read-tab read-tab--minimized"
                        style={{ display: 'inline-flex', alignItems: 'center', gap: 4 }}
                      >
                        <button
                          type="button"
                          className="btn btn--ghost btn--sm"
                          onClick={() => openFile(file)}
                          title={file}
                        >
                          <span className="mono read-tab__label">{baseName(file)}</span>
                        </button>
                        <button
                          type="button"
                          className="mini-btn read-tab__close"
                          aria-label={`Close ${file}`}
                          title={`Close ${file}`}
                          onClick={(event) => {
                            event.stopPropagation();
                            closeFile(file);
                          }}
                        >
                          ×
                        </button>
                      </div>
                    ))}
                  </>
                ) : (
                  open_files.map((file) => (
                    <div
                      key={file}
                      className={`read-tab${file === currentFile ? ' read-tab--active' : ''}`}
                      role="tab"
                      aria-selected={file === currentFile}
                      style={{ display: 'inline-flex', alignItems: 'center', gap: 4 }}
                    >
                      <button
                        type="button"
                        className={`btn btn--ghost btn--sm${file === currentFile ? ' active' : ''}`}
                        onClick={() => openFile(file)}
                        title={file}
                      >
                        <span className="mono read-tab__label">{baseName(file)}</span>
                      </button>
                      <button
                        type="button"
                        className="mini-btn read-tab__close"
                        aria-label={`Close ${file}`}
                        title={`Close ${file}`}
                        onClick={(event) => {
                          event.stopPropagation();
                          closeFile(file);
                        }}
                      >
                        ×
                      </button>
                    </div>
                  ))
                )}
                <span className="toolbar-spacer" />
                <span className="read-tabbar__scope mono muted small">{scopeLabel}</span>
                {pinned ? (
                  <button
                    type="button"
                    className="btn btn--ghost btn--sm"
                    onClick={restoreHead}
                    title="Return to live branch head and restore all minimized tabs"
                  >
                    Restore head
                  </button>
                ) : null}
                <button
                  type="button"
                  className="btn btn--ghost btn--sm"
                  onClick={closeAllFiles}
                  title="Close every open file"
                >
                  Close all
                </button>
              </>
            ) : (
              <>
                <span className="toolbar-spacer" />
                <span className="read-tabbar__scope mono muted small">{scopeLabel}</span>
              </>
            )}
          </div>
          {currentFile ? (
            <SourceView snapId={snap} path={currentFile} mode={view} />
          ) : (
            <div
              className="read-empty-canvas"
              style={{
                display: 'flex',
                flex: 1,
                flexDirection: 'column',
                alignItems: 'center',
                justifyContent: 'center',
                gap: 12,
                padding: '48px 24px',
                textAlign: 'center',
              }}
            >
              <div className="empty compact" style={{ padding: 0 }}>
                No file open. Time scrubber operates at Global Workspace scope.
              </div>
              <div
                className="read-empty-canvas__actions"
                style={{ display: 'flex', flexWrap: 'wrap', gap: 6, justifyContent: 'center' }}
              >
                <button type="button" className="btn" onClick={() => openFile('README.md')}>
                  README.md
                </button>
                <button type="button" className="btn" onClick={() => openFile('src/app.ts')}>
                  src/app.ts
                </button>
                <button type="button" className="btn" onClick={() => openFile('src/main.ts')}>
                  src/main.ts
                </button>
              </div>
              <div className="muted small">Or pick any file from Explorer on the left.</div>
            </div>
          )}
        </main>
        <DiffInspector changed={changed} selectedPath={currentFile ?? ''} onSelect={openFile} />
      </div>
    </section>
  );
}

function baseName(path: string): string {
  const parts = path.split('/');
  return parts[parts.length - 1] || path;
}

function shortId(id: string): string {
  return id ? (id.length > 16 ? `${id.slice(0, 13)}...` : id) : '-';
}
