import { useEffect, useState } from 'react';
import { useLocation } from 'react-router-dom';
import { useGateway } from '../state/gateway';
import { useCursor } from '../state/cursor';
import { getAdminToken } from '../state/adminToken';
import type { TxLogRow } from '../gateway/types';
import { GatewayError } from '../gateway/errors';

type SurfaceKind = 'files' | 'session' | 'flow' | 'other';

export function TimeScrubber() {
  const gateway = useGateway();
  const location = useLocation();
  const wp = useCursor((s) => s.wp_id);
  const branch = useCursor((s) => s.branch_id);
  const snap = useCursor((s) => s.snap_id);
  const pinned = useCursor((s) => s.pinned);
  const pin = useCursor((s) => s.pin);
  const follow = useCursor((s) => s.follow);
  const open_files = useCursor((s) => s.open_files);
  const active_file = useCursor((s) => s.active_file);
  const active_session_id = useCursor((s) => s.active_session_id);
  const scrub_scope = useCursor((s) => s.scrub_scope);
  const setScrubScope = useCursor((s) => s.setScrubScope);
  const setActiveSession = useCursor((s) => s.setActiveSession);
  const [tx, setTx] = useState<TxLogRow[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [confirming, setConfirming] = useState(false);
  const [typed, setTyped] = useState('');
  const [busy, setBusy] = useState(false);

  const sessionMatch = location.pathname.match(/^\/s\/([^/]+)/);
  const routeSessionId =
    sessionMatch && sessionMatch[1] ? decodeURIComponent(sessionMatch[1]) : null;
  const isSessionSurface = location.pathname === '/s' || location.pathname.startsWith('/s/');
  const isFilesSurface = location.pathname === '/w/files';
  const isFlowSurface = location.pathname === '/workflow' || location.pathname === '/experiment';
  const surface: SurfaceKind = isFilesSurface
    ? 'files'
    : isSessionSurface
      ? 'session'
      : isFlowSurface
        ? 'flow'
        : 'other';
  const selectedSessionId = routeSessionId ?? (isSessionSurface ? active_session_id : null);

  useEffect(() => {
    if (!isFilesSurface) return;
    // SAFETY: surface 1 scrub scope follows file or workspace.
    setScrubScope(active_file ? { kind: 'file', target: active_file } : { kind: 'global' });
  }, [isFilesSurface, active_file, setScrubScope]);

  useEffect(() => {
    if (!isSessionSurface || !selectedSessionId) return;
    // SAFETY: surface 2 scrub scope follows selected conversation.
    setActiveSession(selectedSessionId);
    setScrubScope({ kind: 'session', target: selectedSessionId });
  }, [isSessionSurface, selectedSessionId, setActiveSession, setScrubScope]);

  useEffect(() => {
    if (!wp || !branch) return;
    let cancelled = false;
    gateway['history.query']({ wp_id: wp, branch_id: branch })
      .then((page) => {
        if (!cancelled) setTx(page.items);
      })
      .catch((err: unknown) => {
        if (!cancelled) setError(messageOf(err));
      });
    return () => {
      cancelled = true;
    };
  }, [gateway, wp, branch]);

  const head = tx.length ? tx[tx.length - 1] : undefined;
  const max = Math.max(0, tx.length - 1);
  const found = tx.findIndex((row) => row.new_snap_id === snap);
  const index = found >= 0 ? found : max;
  const current = tx[index];
  const crossed = tx.slice(index + 1).filter((row) => row.is_reversible === 0);
  const atHead = tx.length === 0 || index >= max;

  const fileScopeActive =
    surface === 'files' && scrub_scope.kind === 'file' && active_file !== null;
  const sessionScopeActive =
    surface === 'session' && scrub_scope.kind === 'session' && selectedSessionId !== null;
  const canToggleScope =
    (surface === 'files' && active_file !== null) ||
    (surface === 'session' && selectedSessionId !== null);
  const targetScopeKind =
    fileScopeActive || sessionScopeActive ? 'global' : surface === 'files' ? 'file' : 'session';
  const showMinimizedBadge =
    surface === 'files' && pinned && fileScopeActive && open_files.length > 1;

  let scopeText = 'scope: global workspace';
  if (surface === 'files') {
    if (fileScopeActive && active_file) {
      scopeText = `scope: file · ${active_file}`;
    } else if (!active_file) {
      scopeText = 'scope: global (no file open)';
    } else {
      scopeText = 'scope: global workspace';
    }
  } else if (surface === 'session') {
    if (sessionScopeActive && selectedSessionId) {
      scopeText = `scope: session · ${selectedSessionId}`;
    } else if (!selectedSessionId) {
      scopeText = 'scope: global (no session active)';
    } else {
      scopeText = 'scope: global';
    }
  } else if (surface === 'flow') {
    scopeText = 'scope: branch (flow time deferred)';
  }

  const toggleScope = () => {
    if (surface === 'files' && active_file) {
      setScrubScope(fileScopeActive ? { kind: 'global' } : { kind: 'file', target: active_file });
      return;
    }
    if (surface === 'session' && selectedSessionId) {
      setScrubScope(
        sessionScopeActive ? { kind: 'global' } : { kind: 'session', target: selectedSessionId },
      );
    }
  };

  const onScrub = (value: number) => {
    const row = tx[value];
    if (!row) return;
    pin(row.new_snap_id, { wall_ms: row.hlc_wall_ms, counter: row.hlc_counter });
  };

  const onFollowHead = () => {
    if (head) {
      follow(head.branch_id, head.new_snap_id, {
        wall_ms: head.hlc_wall_ms,
        counter: head.hlc_counter,
      });
    }
  };

  const onFork = async () => {
    if (!snap || busy) return;
    setBusy(true);
    setError(null);
    try {
      const result = await gateway['history.fork']({
        snap_id: snap,
        target_mount_path: `/fork-${Date.now()}`,
        principal_token: getAdminToken() ?? 'mock',
      });
      const next = await gateway['branch.head']({ branch_id: result.branch_id });
      follow(next.branch_id, next.head_snap_id, next.hlc);
    } catch (err) {
      setError(messageOf(err));
    } finally {
      setBusy(false);
    }
  };

  const requestRewind = () => {
    if (!branch || atHead) return;
    setConfirming(true);
    setTyped('');
    setError(null);
  };

  const onRewind = async () => {
    if (!branch || atHead || busy) return;
    if (crossed.length > 0 && typed.trim().toLowerCase() !== 'rewind') return;
    setBusy(true);
    setError(null);
    try {
      const rollbackObject =
        surface === 'session' && sessionScopeActive && selectedSessionId
          ? { kind: 'conversation' as const, ref: selectedSessionId }
          : { kind: 'workspace' as const, ref: branch };
      await gateway['history.rollback_to']({
        object: rollbackObject,
        target: { tx_seq: index + 1 },
        principal_token: getAdminToken() ?? 'mock',
      });
      const next = await gateway['branch.head']({ branch_id: branch });
      follow(next.branch_id, next.head_snap_id, next.hlc);
      setConfirming(false);
      setTyped('');
    } catch (err) {
      setError(messageOf(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="scrubber-wrap">
      <div className="scrubber" role="group" aria-label="Shared time scrubber">
        <span className="scrubber-count mono" title="cursor position / committed steps">
          {tx.length ? `${index + 1}/${tx.length}` : '0/0'}
        </span>
        <div className="scrubber-track">
          <input
            type="range"
            min={0}
            max={max}
            value={index}
            disabled={max === 0}
            aria-label="Scrub snapshot time"
            aria-valuetext={
              current ? `step ${current.tx_seq}, snapshot ${current.new_snap_id}` : 'no steps'
            }
            onChange={(event) => onScrub(Number(event.target.value))}
          />
          <div className="scrubber-ticks" aria-hidden="true">
            {tx.map((row, tickIndex) => (
              <button
                key={row.tx_seq}
                type="button"
                tabIndex={-1}
                className={`scrub-tick${tickIndex === index ? ' active' : ''}${
                  row.is_reversible === 0 ? ' irreversible' : ''
                }${tickIndex === max ? ' head' : ''}`}
                title={`#${row.tx_seq} ${row.new_snap_id}${row.is_reversible === 0 ? ' · irreversible' : ''}`}
                onClick={() => onScrub(tickIndex)}
              />
            ))}
          </div>
        </div>
        <span className="scrubber-snap mono" title={snap || 'no snapshot'}>
          {current ? `#${current.tx_seq} ${shortId(current.new_snap_id)}` : snap || '-'}
        </span>
        <span
          className={`scope-pill chip${fileScopeActive || sessionScopeActive ? ' chip--live' : ''}`}
          title="Time observation scope"
        >
          {scopeText}
        </span>
        {canToggleScope ? (
          <button
            type="button"
            className="btn btn--ghost btn--sm scope-toggle"
            onClick={toggleScope}
            aria-label={`Switch to ${targetScopeKind} scope`}
            title={`Switch to ${targetScopeKind} scope`}
          >
            {targetScopeKind}
          </button>
        ) : null}
        {showMinimizedBadge ? (
          <span
            className="chip scope-minimized"
            title="Other open file tabs stay minimized until Head"
          >
            other tabs minimized until Head
          </span>
        ) : null}
        <span className={`chip${pinned ? ' chip--pinned' : ' chip--live'}`}>
          {pinned ? 'pinned · view only' : 'follow'}
        </span>
        <div className="scrubber-actions">
          <button className="btn btn--ghost" type="button" onClick={onFollowHead} disabled={!head}>
            Head
          </button>
          <button
            className="btn btn--ghost"
            type="button"
            onClick={() => void onFork()}
            disabled={!snap || busy}
          >
            Fork
          </button>
          <button
            className="btn btn--ghost"
            type="button"
            onClick={requestRewind}
            disabled={atHead || busy}
            title={atHead ? 'Already at the branch head' : 'Forward-compensating rewind'}
          >
            Rewind
          </button>
        </div>
      </div>
      {confirming ? (
        <div className="scrubber-confirm" role="alertdialog" aria-label="Confirm rewind">
          <span>
            Rewind to step #{index + 1}? This is forward-compensating, not an undo.
            {crossed.length > 0
              ? ` It crosses ${crossed.length} irreversible step${crossed.length === 1 ? '' : 's'}. Type REWIND to confirm.`
              : ''}
          </span>
          {crossed.length > 0 ? (
            <input
              className="input mono"
              value={typed}
              onChange={(event) => setTyped(event.target.value)}
              placeholder="REWIND"
              aria-label="Type REWIND to confirm"
              spellCheck={false}
            />
          ) : null}
          <button
            className="btn"
            type="button"
            disabled={busy || (crossed.length > 0 && typed.trim().toLowerCase() !== 'rewind')}
            onClick={() => void onRewind()}
          >
            {busy ? 'Rewinding...' : 'Confirm rewind'}
          </button>
          <button
            className="btn btn--ghost"
            type="button"
            onClick={() => setConfirming(false)}
            disabled={busy}
          >
            Cancel
          </button>
        </div>
      ) : null}
      {error ? <div className="scrubber-error error-text">{error}</div> : null}
    </div>
  );
}

function shortId(id: string): string {
  return id.length > 18 ? `${id.slice(0, 15)}...` : id;
}

function messageOf(err: unknown): string {
  if (err instanceof GatewayError) return err.humanMessage;
  if (err instanceof Error) return err.message;
  return 'unknown error';
}
