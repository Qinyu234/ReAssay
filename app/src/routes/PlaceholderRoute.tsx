/**
 * `/workflow` and `/experiment` — placeholder panels (`frontend.md` §3, §9).
 *
 * These routes exist so the disabled rail entries resolve to something honest
 * rather than a 404 or an empty shell. They state what is out of scope and why,
 * and they carry no controls, because a disabled feature with a toggle is a lie.
 */

import { StatusBar } from '../shell/StatusBar';
import { css } from '../theme/css';

const COPY: Record<'workflow' | 'experiment', { title: string; what: string; why: string[] }> = {
  workflow: {
    title: 'Workflow',
    what: 'Workflow authoring and state inspection are not part of frontend v1.',
    why: [
      'The Workflow concept owns its own state and its own compensation records (comp.restore_workflow_state).',
      'No DDL surface for it is exposed on the UI port yet, and inventing one here would put a second truth beside tx_log.',
      'When it lands it arrives as additional dockview panels, not as a sixth rail entry.',
    ],
  },
  experiment: {
    title: 'Experiment',
    what: 'Experiment authoring and model_patch export are not part of frontend v1.',
    why: [
      'eh.diff already serves the diff half of an experiment report; the record shape is still moving.',
      'A half-built experiment UI would train a habit the real one has to break.',
    ],
  },
};

export function PlaceholderRoute({ kind }: { kind: 'workflow' | 'experiment' }) {
  const copy = COPY[kind];
  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', minHeight: 0 }}>
      <div className="route-toolbar">
        <span className="codicon codicon-circle-slash" aria-hidden />
        {copy.title}
        <span className="chip" style={{ marginLeft: 'auto' }}>
          disabled in v1
        </span>
      </div>
      <div className="panel__body">
        <div className="placeholder-panel">
          <div className="placeholder-panel__title">{copy.title}</div>
          <p className="placeholder-panel__lede">{copy.what}</p>
          <ul className="placeholder-panel__list">
            {copy.why.map((line, i) => (
              <li key={i}>{line}</li>
            ))}
          </ul>
          <div className="placeholder-panel__hint mono" style={{ color: css.fgFaint }}>
            out of scope: docs/frontend.md §9
          </div>
        </div>
      </div>
      <StatusBar detail={`${copy.title.toLowerCase()} · placeholder panel · no RPC surface`} />
    </div>
  );
}
