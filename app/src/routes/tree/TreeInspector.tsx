/**
 * Time Tree inspector panel (`frontend.md` §6.4).
 *
 * Two jobs: show the selected node's `eh.query` detail, and — when B is set —
 * show the A/B changed-path preview. The verbs offered are only the honest ones:
 * inspect, fork, rewind. Rollback is disabled with its reason when the node is
 * not on the current head lane.
 */

import type { TxLogRow } from '../../gateway/types';
import { css } from '../../theme/css';

export function TreeInspector({
  anchor,
  compare,
  preview,
  headLaneLabel,
  rollbackAllowed,
  onFork,
  onRollback,
  onOpenWorkspace,
  onClearSelection,
}: {
  anchor?: TxLogRow;
  compare?: TxLogRow;
  preview: { path: string; kind: 'added' | 'removed' | 'modified' }[];
  headLaneLabel?: string;
  rollbackAllowed: boolean;
  onFork: () => void;
  onRollback: () => void;
  onOpenWorkspace: () => void;
  onClearSelection: () => void;
}) {
  return (
    <aside className="tree-inspector">
      <div className="panel__head">
        <span className="codicon codicon-inspect" aria-hidden />
        Inspector
        <div className="panel__head-actions">
          {anchor ? <span className="chip">{anchor.new_snap_id}</span> : null}
        </div>
      </div>

      <div className="panel__body" style={{ padding: 'var(--sp-8)' }}>
        {anchor ? (
          <NodeDetail
            anchor={anchor}
            compare={compare}
            preview={preview}
            onFork={onFork}
            onRollback={onRollback}
            onOpenWorkspace={onOpenWorkspace}
            rollbackAllowed={rollbackAllowed}
          />
        ) : (
          <Legend onClearSelection={onClearSelection} />
        )}
      </div>

      <div className="panel__footer mono">
        {headLaneLabel ? `head lane: ${headLaneLabel}` : 'no head lane'}
      </div>
    </aside>
  );
}

function Legend({ onClearSelection }: { onClearSelection: () => void }) {
  return (
    <div className="muted" style={{ fontSize: 'var(--fs-12)', lineHeight: 1.7 }}>
      Click a node to inspect it. <kbd>Shift</kbd>+click a second to compare — the shared ancestor
      path is traced in accent.
      <div style={{ marginTop: 'var(--sp-12)' }} className="mono dim">
        <div>F — fork from this node</div>
        <div>R — rollback (head lane only)</div>
        <div>
          <button className="btn btn--sm btn--ghost" onClick={onClearSelection}>
            Esc — clear selection
          </button>
        </div>
      </div>
      <div style={{ marginTop: 'var(--sp-12)' }} className="mono dim">
        <div>
          <span className="legend-dot" /> circle = reversible
        </div>
        <div>
          <span className="legend-square" /> square = irreversible
        </div>
      </div>
    </div>
  );
}

function NodeDetail({
  anchor,
  compare,
  preview,
  onFork,
  onRollback,
  onOpenWorkspace,
  rollbackAllowed,
}: {
  anchor: TxLogRow;
  compare?: TxLogRow;
  preview: { path: string; kind: 'added' | 'removed' | 'modified' }[];
  onFork: () => void;
  onRollback: () => void;
  onOpenWorkspace: () => void;
  rollbackAllowed: boolean;
}) {
  return (
    <div className="node-inspector">
      <div className="node-inspector__title mono">tx #{anchor.tx_seq}</div>

      <div className="node-inspector__grid mono">
        <div>
          <span className="dim">branch</span> {anchor.branch_id}
        </div>
        <div>
          <span className="dim">writer</span> {anchor.writer_principal}
        </div>
        <div>
          <span className="dim">snap</span> {anchor.new_snap_id}
        </div>
        <div>
          <span className="dim">base</span> {anchor.base_snap_id}
        </div>
        <div>
          <span className="dim">hlc</span> {anchor.hlc_wall_ms.toString(16)}.
          {anchor.hlc_counter.toString(16)}
        </div>
        <div>
          <span className="dim">paths</span> {anchor.changed_path_count}
        </div>
        <div>
          <span className="dim">reversible</span>{' '}
          {anchor.is_reversible === 1 ? (
            <span style={{ color: css.statusOk }}>1</span>
          ) : (
            <span style={{ color: css.statusErr }}>0 — irreversible</span>
          )}
        </div>
      </div>

      {anchor.descriptor_json ? (
        <pre className="approval-card__raw" style={{ marginTop: 'var(--sp-8)' }}>
          {anchor.descriptor_json}
        </pre>
      ) : null}

      <div className="node-inspector__actions">
        <button
          className="btn btn--sm"
          onClick={onFork}
          title="eh.fork — Run-Plane copy mount only"
        >
          Fork <kbd>F</kbd>
        </button>
        <button
          className="btn btn--sm"
          onClick={onRollback}
          disabled={!rollbackAllowed}
          title={
            rollbackAllowed
              ? 'eh.rollback_to — renders as a forward compensating commit'
              : 'Only the current branch head lane can be rewound. Fork instead.'
          }
        >
          Rollback <kbd>R</kbd>
        </button>
      </div>

      <button
        className="btn btn--sm btn--ghost"
        onClick={onOpenWorkspace}
        style={{ marginTop: 'var(--sp-6)' }}
      >
        open in workspace @ {anchor.new_snap_id}
      </button>

      {compare ? (
        <div className="node-inspector__compare">
          <div className="mono dim">
            A {anchor.new_snap_id} → B {compare.new_snap_id}
          </div>
          {preview.length === 0 ? (
            <div className="muted">no changed paths between these two nodes</div>
          ) : (
            preview.map((entry) => (
              <div key={entry.path} className="node-inspector__diffrow mono">
                <span className="truncate">{entry.path}</span>
                <span className="chip">{entry.kind}</span>
              </div>
            ))
          )}
        </div>
      ) : null}
    </div>
  );
}
