/**
 * App shell (`frontend.md` §3 IA + §1 dockview).
 *
 * Owns the chrome that must never unmount: the activity rail, the palette, the
 * notification bridge, and the corruption boundary. Routes render inside
 * `.app-main` and are cross-faded, so navigation never shows a blank or light
 * frame (`docs/ui_design.md` §5.2).
 */

import { useCallback, useEffect, useMemo, useState } from 'react';
import { Route, Routes, useLocation, useNavigate } from 'react-router-dom';
import { ActivityBar } from './shell/ActivityBar';
import { CommandPalette } from './shell/CommandPalette';
import { CorruptionScreen } from './shell/CorruptionScreen';
import { CrossFade } from './shell/CrossFade';
import { useGateway, useNotificationBridge } from './state/gateway';
import { useCursorStore } from './state/stores';
import { useMounts } from './state/queries';
import { WorkspaceRoute } from './routes/workspace/WorkspaceRoute';
import { SessionRoute } from './routes/session/SessionRoute';
import { ApprovalsRoute } from './routes/approvals/ApprovalsRoute';
import { TimeTreeRoute } from './routes/tree/TimeTreeRoute';
import { PlaceholderRoute } from './routes/PlaceholderRoute';
import { SettingsRoute } from './routes/settings/SettingsRoute';
import { currentMode, toggleTheme } from './theme/tokens';

export function App() {
  const location = useLocation();
  const navigate = useNavigate();
  const gateway = useGateway();
  const [paletteOpen, setPaletteOpen] = useState(false);
  const wpId = useCursorStore((s) => s.wp_id);
  const { mounts } = useMounts(wpId);
  const [themeMode, setThemeMode] = useState(() => currentMode());

  useNotificationBridge();

  // §3: `⌘K` indexes files, sessions, branches and tree nodes.
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault();
        setPaletteOpen((open) => !open);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  // Cold start: resolve the workspace + default cursor once for the whole app.
  useEffect(() => {
    let cancelled = false;
    void (async () => {
      const context = await gateway.defaultContext();
      if (cancelled) return;
      const state = useCursorStore.getState();
      if (!state.wp_id) {
        state.setWp(context.wp_id);
        state.follow(context.branch_id, context.snap_id, context.hlc);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [gateway]);

  // Bare routes land on their default view.
  useEffect(() => {
    if (location.pathname === '/' || location.pathname === '/w') {
      navigate('/w/files', { replace: true });
    }
    if (location.pathname === '/s') navigate('/s/s_01', { replace: true });
  }, [location.pathname, navigate]);

  const mountPaths = useMemo(() => mounts.map((mount) => mount.mount_path), [mounts]);
  const onToggleTheme = useCallback(() => setThemeMode(toggleTheme()), []);

  return (
    <div className="app-shell">
      <ActivityBar onOpenPalette={() => setPaletteOpen(true)} />

      <div className="app-main">
        <CrossFade token={location.pathname}>
          <Routes>
            <Route path="/w/files" element={<WorkspaceRoute />} />
            <Route path="/s/:sessionId" element={<SessionRoute />} />
            <Route path="/s/:sessionId/turn/:turnId" element={<SessionRoute />} />
            <Route path="/tree" element={<TimeTreeRoute />} />
            <Route path="/approvals" element={<ApprovalsRoute />} />
            <Route path="/settings" element={<SettingsRoute />} />
            <Route path="/workflow" element={<PlaceholderRoute kind="workflow" />} />
            <Route path="/experiment" element={<PlaceholderRoute kind="experiment" />} />
            <Route path="*" element={<WorkspaceRoute />} />
          </Routes>
        </CrossFade>
      </div>

      <CommandPalette open={paletteOpen} onOpenChange={setPaletteOpen} mounts={mountPaths} />

      <button
        className="theme-toggle"
        onClick={onToggleTheme}
        title={`Theme: ${themeMode} — 200ms token cross-fade`}
        aria-label="Toggle theme"
      >
        <span
          className={`codicon ${themeMode === 'dark' ? 'codicon-moon' : 'codicon-sun'}`}
          aria-hidden
        />
      </button>

      {/* Hard error boundary for a snapshot-cache coherence violation (§5.1). */}
      <CorruptionScreen />
    </div>
  );
}
