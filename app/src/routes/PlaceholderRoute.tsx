/**
 * `/workflow` and `/experiment` — shell placeholders (`frontend.md` §3, §9).
 *
 * Owner IA: L list · M view · R config · bottom time scrubber. Controls stay
 * inert until the surface is in scope — a disabled feature with live toggles
 * would train the wrong habit.
 */

import { StatusBar } from '../shell/StatusBar';
import { TimeScrubberBar } from '../shell/TimeScrubberBar';
import { css } from '../theme/css';

const COPY: Record<
  'workflow' | 'experiment',
  { title: string; left: string; center: string; right: string; what: string }
> = {
  workflow: {
    title: 'Workflow',
    left: 'Workflows',
    center: 'Graph / run view',
    right: 'Node config',
    what: 'Authoring and compensation are out of scope for v1 — shell only.',
  },
  experiment: {
    title: 'Experiment',
    left: 'Experiments',
    center: 'Run view',
    right: 'Params · knobs',
    what: 'Experiment records and model_patch export are out of scope for v1 — shell only.',
  },
};

export function PlaceholderRoute({ kind }: { kind: 'workflow' | 'experiment' }) {
  const copy = COPY[kind];
  return (
    <div className="surface-3col">
      <div className="route-toolbar">
        <span className="codicon codicon-circle-slash" aria-hidden />
        {copy.title}
        <span className="dim">·</span>
        <span className="mono dim">{copy.what}</span>
        <span className="chip" style={{ marginLeft: 'auto' }}>
          disabled in v1
        </span>
      </div>

      <div className="surface-3col__body">
        <aside className="surface-3col__left panel">
          <div className="panel__head">{copy.left}</div>
          <div className="panel__body">
            <div className="muted" style={{ padding: 'var(--sp-12)' }}>
              List of {copy.title.toLowerCase()}s lands here.
            </div>
          </div>
        </aside>
        <main className="surface-3col__center panel">
          <div className="panel__head">{copy.center}</div>
          <div className="panel__body">
            <div className="empty-state">
              <div>
                <div className="empty-state__title">{copy.title} view</div>
                <div className="muted">{copy.what}</div>
              </div>
            </div>
          </div>
        </main>
        <aside className="surface-3col__right panel">
          <div className="panel__head">{copy.right}</div>
          <div className="panel__body">
            <div className="muted" style={{ padding: 'var(--sp-12)' }}>
              Click a node to edit config icons, params, and experiment knobs.
            </div>
            <div
              className="surface-3col__config-icons"
              aria-hidden
              style={{ color: css.fgFaint }}
            >
              <span className="codicon codicon-settings-gear" />
              <span className="codicon codicon-symbol-numeric" />
              <span className="codicon codicon-beaker" />
              <span className="codicon codicon-pulse" />
            </div>
          </div>
        </aside>
      </div>

      <TimeScrubberBar label="Time" />
      <StatusBar detail={`${copy.title.toLowerCase()} · placeholder · no RPC surface`} />
    </div>
  );
}
