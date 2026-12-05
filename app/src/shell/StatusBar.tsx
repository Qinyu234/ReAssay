import { useState } from 'react';
import { useCursor } from '../state/cursor';
import { useGatewayMode } from '../state/gateway';
import { currentMode, toggleTheme, type ThemeMode } from '../theme/tokens';

const ROUTE_LABELS: Record<string, string> = {
  '/w/files': 'IDE / Read',
  '/workflow': 'Workflow',
  '/experiment': 'Experiment',
  '/tree': 'Time tree',
  '/approvals': 'Approvals',
};

export function StatusBar({ detail }: { detail?: string }) {
  const wp = useCursor((s) => s.wp_id);
  const branch = useCursor((s) => s.branch_id);
  const snap = useCursor((s) => s.snap_id);
  const hlc = useCursor((s) => s.hlc);
  const pinned = useCursor((s) => s.pinned);
  const mode = useGatewayMode();
  const [theme, setTheme] = useState<ThemeMode>(() => currentMode());

  const path = detail ?? '';
  const route = ROUTE_LABELS[path] ?? (path.startsWith('/s/') ? 'Agent / Session' : path || '-');

  return (
    <footer className="status-bar" aria-label="Global cursor and mode">
      <span className="status-item" title="workspace">
        <span className="status-key">wp</span>
        <span className="status-value">{wp || '-'}</span>
      </span>
      <span className="status-item" title="branch">
        <span className="status-key">br</span>
        <span className="status-value">{branch || '-'}</span>
      </span>
      <span className="status-item" title="snapshot">
        <span className="status-key">snap</span>
        <span className="status-value">{snap || '-'}</span>
      </span>
      <span className="status-item" title="hybrid logical clock">
        <span className="status-key">hlc</span>
        <span className="status-value">
          {hlc.wall_ms}.{hlc.counter}
        </span>
      </span>
      <span className={`status-item status-cursor ${pinned ? 'is-pinned' : ''}`}>
        <span className="status-dot" aria-hidden="true" />
        <span className="status-value">{pinned ? 'pinned · view only' : 'follow head'}</span>
      </span>
      <span className="status-item status-route" title="current route">
        {route}
      </span>
      <span className="status-spacer" />
      <button
        type="button"
        className="status-button"
        onClick={() => setTheme(toggleTheme())}
        title="Toggle light/dark theme"
        aria-label={`Switch to ${theme === 'light' ? 'dark' : 'light'} theme`}
      >
        {theme}
      </button>
      <span className={`status-mode${mode === 'mock' ? ' is-mock' : ''}`}>{mode}</span>
    </footer>
  );
}
