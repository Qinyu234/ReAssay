import { StatusBar } from '../shell/StatusBar';
import { TimeScrubberBar } from '../shell/TimeScrubberBar';
import { RailIcon } from '../shell/RailIcons';
import { useCursorStore } from '../state/stores';

export function WorkflowExperimentRoute({ kind }: { kind: 'workflow' | 'experiment' }) {
  const wpId = useCursorStore((s) => s.wp_id);
  const branchId = useCursorStore((s) => s.branch_id);
  const snapId = useCursorStore((s) => s.snap_id);
  const title = kind === 'workflow' ? 'Workflow' : 'Experiment';
  const left = kind === 'workflow' ? 'Workflows' : 'Experiments';
  const center = kind === 'workflow' ? 'Run view' : 'Run view';
  const right = kind === 'workflow' ? 'Node config' : 'Params · knobs';

  return (
    <div className="surface-3col">
      <div className="route-toolbar">
        <RailIcon name={kind} size={16} />
        {title}
        <span className="dim">·</span>
        <span className="mono dim">{wpId}</span>
      </div>

      <div className="surface-3col__body">
        <aside className="surface-3col__left panel">
          <div className="panel__head">{left}</div>
          <div className="panel__body">
            <div className="kv-row">
              <span>workspace</span>
              <span className="mono">{wpId}</span>
            </div>
            <div className="kv-row">
              <span>branch</span>
              <span className="mono">{branchId}</span>
            </div>
            <div className="kv-row">
              <span>snapshot</span>
              <span className="mono">{snapId}</span>
            </div>
          </div>
        </aside>
        <main className="surface-3col__center panel">
          <div className="panel__head">{center}</div>
          <div className="panel__body">
            <div className="kv-row">
              <span>workspace</span>
              <span className="mono">{wpId}</span>
            </div>
            <div className="kv-row">
              <span>branch</span>
              <span className="mono">{branchId}</span>
            </div>
            <div className="kv-row">
              <span>snapshot</span>
              <span className="mono">{snapId}</span>
            </div>
          </div>
        </main>
        <aside className="surface-3col__right panel">
          <div className="panel__head">{right}</div>
          <div className="panel__body">
            <div className="kv-row">
              <span>workspace</span>
              <span className="mono">{wpId}</span>
            </div>
            <div className="kv-row">
              <span>branch</span>
              <span className="mono">{branchId}</span>
            </div>
            <div className="kv-row">
              <span>snapshot</span>
              <span className="mono">{snapId}</span>
            </div>
          </div>
        </aside>
      </div>

      <TimeScrubberBar label="Time" />
      <StatusBar detail={`${title.toLowerCase()} · ${wpId}`} />
    </div>
  );
}
