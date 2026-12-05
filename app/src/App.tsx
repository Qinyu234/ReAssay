import { useEffect, useState } from 'react';
import { Navigate, Route, Routes, useLocation, useNavigate } from 'react-router-dom';
import { ActivityRail } from './shell/ActivityRail';
import { CommandPalette } from './shell/CommandPalette';
import { StatusBar } from './shell/StatusBar';
import { TimeScrubber } from './shell/TimeScrubber';
import { useGateway } from './state/gateway';
import { useCursor } from './state/cursor';
import { IdeReadRoute } from './routes/IdeReadRoute';
import { SessionRoute } from './routes/SessionRoute';
import { WorkflowRoute } from './routes/WorkflowRoute';
import { ExperimentRoute } from './routes/ExperimentRoute';
import { TreeRoute } from './routes/TreeRoute';
import { ApprovalsRoute } from './routes/ApprovalsRoute';

export function App() {
  const location = useLocation();
  const navigate = useNavigate();
  const gateway = useGateway();
  const [paletteOpen, setPaletteOpen] = useState(false);

  useEffect(() => {
    let cancelled = false;
    void (async () => {
      try {
        const ctx = await gateway.defaultContext();
        if (cancelled) return;
        const state = useCursor.getState();
        if (!state.wp_id) state.setWp(ctx.wp_id);
        state.follow(ctx.branch_id, ctx.snap_id, ctx.hlc);
      } catch {
        if (!cancelled) useCursor.getState().setWp('wp_demo');
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [gateway]);

  useEffect(() => {
    if (location.pathname === '/' || location.pathname === '/w' || location.pathname === '/s') {
      navigate(location.pathname === '/s' ? '/s/s_01' : '/w/files', { replace: true });
    }
  }, [location.pathname, navigate]);

  return (
    <div className="app-shell">
      <a className="skip-link" href="#app-main">
        Skip to main content
      </a>
      <ActivityRail onOpenPalette={() => setPaletteOpen(true)} />
      <div className="app-frame">
        <main className="app-main" id="app-main" tabIndex={-1}>
          <Routes>
            <Route path="/" element={<Navigate to="/w/files" replace />} />
            <Route path="/w/files" element={<IdeReadRoute />} />
            <Route path="/s/:id" element={<SessionRoute />} />
            <Route path="/workflow" element={<WorkflowRoute />} />
            <Route path="/experiment" element={<ExperimentRoute />} />
            <Route path="/tree" element={<TreeRoute />} />
            <Route path="/approvals" element={<ApprovalsRoute />} />
            <Route path="*" element={<Navigate to="/w/files" replace />} />
          </Routes>
        </main>
        <TimeScrubber />
        <StatusBar detail={location.pathname} />
      </div>
      <CommandPalette open={paletteOpen} onOpenChange={setPaletteOpen} />
    </div>
  );
}
