/**
 * Time Tree node components (`docs/ui_design.md` §4 "Global Time Tree").
 *
 * Every node is a **glyph on a transparent body** — no cards on canvas. The shape
 * carries the semantics:
 *   circle       = reversible `tx_log` row
 *   hard square  = irreversible (`is_reversible = 0`) — the lane's non-rewindable cap
 *   diamond      = fork gate (`workspace_copy_mounts` point)
 *   band         = lane background with a 1px lane-colour spine
 *
 * These are extracted from the route so the canvas file stays within the file
 * budget and the glyph rendering can be read on its own.
 */

import { Handle, Position, type NodeProps } from '@xyflow/react';
import { css } from '../../theme/css';
import { tokens } from '../../theme/tokens';
import { NODE_GLYPH } from './layout';

export interface GlyphData extends Record<string, unknown> {
  /** `tx_seq`, shown in the tooltip. */
  label: string;
  laneColor: string;
  irreversible: boolean;
  isHead: boolean;
  /** 0 = A (accent ring), 1 = B (white ring), -1 = unselected. */
  selectionIndex: -1 | 0 | 1;
  txSeq: number;
}

export interface LaneBandData extends Record<string, unknown> {
  label: string;
  color: string;
  count: number;
  hasIrreversible: boolean;
  width: number;
}

export interface RibbonData extends Record<string, unknown> {
  color: string;
  width: number;
  opacity: number;
  irreversible: boolean;
  label: string;
}

export interface SessionBandData extends Record<string, unknown> {
  label: string;
  color: string;
  width: number;
  height: number;
  waitState: string;
}

export interface ApprovalMarkData extends Record<string, unknown> {
  label: string;
  color: string;
}

const SELECTION_RING: Record<0 | 1, string> = {
  0: css.accent,
  1: css.fgPrimary,
};

export function TxGlyphNode({ data }: NodeProps) {
  const glyph = data as GlyphData;
  const ring =
    glyph.selectionIndex === 0
      ? SELECTION_RING[0]
      : glyph.selectionIndex === 1
        ? SELECTION_RING[1]
        : null;

  return (
    <div className="tree-glyph" title={`tx #${glyph.label}`}>
      {ring ? (
        <span
          className="tree-glyph__ring"
          style={{
            borderColor: ring,
            width: NODE_GLYPH + 9,
            height: NODE_GLYPH + 9,
          }}
        />
      ) : null}
      {glyph.irreversible ? (
        <span
          className="tree-glyph__square"
          style={{ background: css.tierDestructive, width: NODE_GLYPH, height: NODE_GLYPH }}
        />
      ) : (
        <span
          className="tree-glyph__circle"
          style={{
            width: NODE_GLYPH,
            height: NODE_GLYPH,
            borderColor: glyph.laneColor,
            background: glyph.isHead ? glyph.laneColor : css.bgBase,
          }}
        />
      )}
      {glyph.isHead ? (
        <span className="tree-glyph__head" style={{ color: css.accent }}>
          HEAD
        </span>
      ) : null}
      <Handle
        type="target"
        position={Position.Left}
        className="tree-glyph__handle"
        isConnectable={false}
      />
      <Handle
        type="source"
        position={Position.Right}
        className="tree-glyph__handle"
        isConnectable={false}
      />
    </div>
  );
}

export function ForkGateNode({ data }: NodeProps) {
  const glyph = data as GlyphData;
  return (
    <div className="tree-forkgate" title={`fork point → ${glyph.label}`}>
      <span style={{ borderColor: glyph.laneColor }} />
      <Handle
        type="target"
        position={Position.Left}
        className="tree-glyph__handle"
        isConnectable={false}
      />
      <Handle
        type="source"
        position={Position.Right}
        className="tree-glyph__handle"
        isConnectable={false}
      />
    </div>
  );
}

export function LaneBandNode({ data }: NodeProps) {
  const band = data as LaneBandData;
  return (
    <div className="tree-laneband" style={{ width: band.width, height: tokens.tree.laneBand }}>
      <span className="tree-laneband__spine" style={{ background: band.color }} />
      <span className="tree-laneband__label mono">{band.label}</span>
      <span className="tree-laneband__meta mono">
        {band.count} tx
        {band.hasIrreversible ? <span style={{ color: css.tierDestructive }}> · irrev</span> : null}
      </span>
    </div>
  );
}

export function RibbonNode({ data }: NodeProps) {
  const ribbon = data as RibbonData;
  return (
    <div
      className="tree-ribbon"
      title={ribbon.label}
      style={{
        width: ribbon.width,
        background: ribbon.irreversible ? css.tierDestructive : ribbon.color,
        opacity: ribbon.opacity,
      }}
    />
  );
}

export function SessionBandNode({ data }: NodeProps) {
  const band = data as SessionBandData;
  return (
    <div
      className="tree-sessionband"
      title={band.label}
      style={{
        width: band.width,
        height: band.height,
        borderColor: band.color,
        background: `color-mix(in srgb, ${band.color} 22%, transparent)`,
      }}
    >
      <span className="tree-sessionband__label mono">{band.label}</span>
    </div>
  );
}

export function ApprovalMarkNode({ data }: NodeProps) {
  const mark = data as ApprovalMarkData;
  return (
    <div className="tree-approvalmark" title={mark.label}>
      <span style={{ borderColor: mark.color, background: css.tierDestructive }} />
    </div>
  );
}

export const TREE_NODE_TYPES = {
  tx: TxGlyphNode,
  fork: ForkGateNode,
  lane: LaneBandNode,
  ribbon: RibbonNode,
  session: SessionBandNode,
  approval: ApprovalMarkNode,
};
