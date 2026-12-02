/**
 * Status bar = the global cursor (`frontend.md` §3, §4).
 *
 * `wp_id · branch_id · snap_id · hlc(wall,counter) · tainted_private`, with the
 * pin/follow lock icon so "what am I looking at" is never ambiguous: a closed
 * padlock means a historical address (`?at=`), an open one means this view is
 * following the branch head and will move when a snapshot commits.
 *
 * Theme toggle lives here (IDE habit: chrome corner / settings), not a floating FAB.
 */

import { useCallback, useEffect, useState } from 'react';
import { useCursorStore, formatHlc } from '../state/stores';
import { useBranchHead } from '../state/queries';
import { useGatewayMode } from '../state/gateway';
import { currentMode, toggleTheme, type ThemeMode } from '../theme/tokens';
import { RailIcon } from './RailIcons';

interface StatusBarProps {
  /** Shown at the right edge; each route passes its own one-line state. */
  detail?: string;
  /** Overrides for the lock chip when a panel is not snapshot-addressed. */
  onTogglePin?: () => void;
}

export function StatusBar({ detail, onTogglePin }: StatusBarProps) {
  const { wp_id, branch_id, snap_id, hlc, mode, follow } = useCursorStore();
  const head = useBranchHead(branch_id || undefined);
  const gatewayMode = useGatewayMode();
  const [themeMode, setThemeMode] = useState<ThemeMode>(() => currentMode());

  useEffect(() => {
    const sync = () => setThemeMode(currentMode());
    const obs = new MutationObserver(sync);
    obs.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
    return () => obs.disconnect();
  }, []);

  const onToggleTheme = useCallback(() => {
    setThemeMode(toggleTheme());
  }, []);

  const pinned = mode === 'pinned';
  const headMoved = pinned && head.data && head.data.head_snap_id !== snap_id;

  return (
    <footer className="status-bar" role="contentinfo">
      <button
        className={[
          'status-bar__seg',
          'status-bar__seg--clickable',
          'status-bar__pin',
          pinned ? 'status-bar__pin--pinned' : 'status-bar__pin--following',
        ].join(' ')}
        onClick={onTogglePin}
        title={
          pinned
            ? 'Pinned to a snapshot. Reads are immutable and cached forever.'
            : 'Following the branch head. Advances on snapshot.committed.'
        }
      >
        <RailIcon name={pinned ? 'lock' : 'unlock'} size={12} />
        <span>{pinned ? 'pinned' : 'following'}</span>
      </button>

      <div className="status-bar__seg" title="meta_workspaces.wp_id">
        <span className="status-bar__label">wp</span>
        <span className="status-bar__value status-bar__mono-strong">{wp_id.slice(0, 8)}</span>
      </div>

      <div className="status-bar__seg" title="branches.branch_id">
        <span className="status-bar__label">branch</span>
        <span className="status-bar__value">{branch_id || '—'}</span>
      </div>

      <div className="status-bar__seg" title="snapshots.snap_id — the pin every read uses">
        <span className="status-bar__label">snap</span>
        <span className="status-bar__value">{snap_id || '—'}</span>
      </div>

      <div
        className="status-bar__seg"
        title={`hlc_wall_ms=${hlc.wall_ms} hlc_counter=${hlc.counter}`}
      >
        <span className="status-bar__label">hlc</span>
        <span className="status-bar__value">{formatHlc(hlc)}</span>
        <span className="dim">
          ({hlc.wall_ms},{hlc.counter})
        </span>
      </div>

      <div className="status-bar__seg" title="sessions.tainted_private is monotonic: 0 → 1 only">
        <span className="status-bar__taint">
          <RailIcon name="lock" size={11} />
          tainted_private
        </span>
      </div>

      {headMoved ? (
        <button
          className="status-bar__seg status-bar__seg--clickable"
          onClick={() => head.data && follow(branch_id, head.data.head_snap_id, head.data.hlc)}
          title="The branch head advanced past this pin. Click to follow again."
        >
          <RailIcon name="follow-head" size={12} />
          <span>head → {head.data?.head_snap_id}</span>
        </button>
      ) : null}

      <div className="status-bar__spacer" />

      {detail ? (
        <div className="status-bar__seg" title={detail}>
          <span className="truncate" style={{ maxWidth: 460 }}>
            {detail}
          </span>
        </div>
      ) : null}

      <div
        className="status-bar__seg"
        title="Transport: JSON-RPC 2.0 over loopback + SSE notifications"
      >
        <span className="status-bar__mock">{gatewayMode}</span>
      </div>

      <div
        className="status-bar__seg"
        title="Per-boot admin token is held in memory for this tab only"
      >
        <RailIcon name="key" size={12} />
        <span>admin</span>
      </div>

      <button
        type="button"
        className="status-bar__seg status-bar__seg--clickable status-bar__theme"
        onClick={onToggleTheme}
        title={`Theme: ${themeMode} — click to toggle (200ms cross-fade)`}
        aria-label={`Switch to ${themeMode === 'dark' ? 'light' : 'dark'} theme`}
      >
        <RailIcon name={themeMode === 'dark' ? 'moon' : 'sun'} size={12} />
        <span>{themeMode}</span>
      </button>
    </footer>
  );
}
