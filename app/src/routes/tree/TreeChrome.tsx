import { Background, BackgroundVariant, Controls } from '@xyflow/react';
import { css } from '../../theme/css';

export function TreeToolbar({
  visibleTx,
  laneCount,
  ribbon,
  irreversibleOnly,
  sessionBands,
  onFocusNodes,
  onFocusRibbon,
  onToggleIrreversible,
  onToggleSessionBands,
  onReset,
}: {
  visibleTx: number;
  laneCount: number;
  ribbon: boolean;
  irreversibleOnly: boolean;
  sessionBands: boolean;
  onFocusNodes: () => void;
  onFocusRibbon: () => void;
  onToggleIrreversible: () => void;
  onToggleSessionBands: () => void;
  onReset: () => void;
}) {
  return (
    <div className="route-toolbar">
      <span className="codicon codicon-type-hierarchy-sub" aria-hidden />
      History
      <span className="dim">·</span>
      <span className="mono">
        {visibleTx} tx / {laneCount} lanes
      </span>
      <span className="dim">·</span>
      <span className="mono dim">fork · rollback · branches</span>
      <div className="density-toggle" style={{ marginLeft: 'auto' }} role="group" aria-label="Zoom">
        <button aria-pressed={!ribbon} onClick={onFocusNodes} title="Individual glyphs">
          nodes
        </button>
        <button
          aria-pressed={ribbon}
          onClick={onFocusRibbon}
          title="Below 0.35 zoom, individual tx become a density ribbon"
        >
          ribbon
        </button>
      </div>
      <button
        className={`btn btn--sm ${irreversibleOnly ? '' : 'btn--ghost'}`}
        aria-pressed={irreversibleOnly}
        onClick={onToggleIrreversible}
        title="Show only is_reversible = 0 rows"
      >
        irreversible only
      </button>
      <button
        className={`btn btn--sm ${sessionBands ? '' : 'btn--ghost'}`}
        aria-pressed={sessionBands}
        onClick={onToggleSessionBands}
        title="Toggle SessionBand + ApprovalMark overlays (§6.1)"
      >
        session bands
      </button>
      <button className="btn btn--sm btn--ghost" onClick={onReset}>
        fit
      </button>
    </div>
  );
}

export function TreeCanvasChrome() {
  return (
    <>
      <Background variant={BackgroundVariant.Dots} gap={24} size={1} color={css.fgFaint} />
      <Controls showInteractive={false} position="bottom-left" />
    </>
  );
}
