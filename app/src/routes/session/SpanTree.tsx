/**
 * `SpanTree` — Langfuse-style indented waterfall (`frontend.md` §0, §4.2).
 *
 * Scoped deliberately to the inspector: a waterfall cannot express forks, so it
 * never becomes the global layout. Row grammar is the OpenCode/Pi one — dense
 * mono metadata, `└` nesting, one line per step — with a duration bar whose
 * width is proportional to the parent span.
 */

import { useMemo, useState } from 'react';
import type { SpanEventRow, SpanRow } from '../../gateway/types';
import { css } from '../../theme/css';
import { formatDuration } from './format';

interface TreeNode {
  span: SpanRow;
  children: TreeNode[];
  depth: number;
  durationNs: number;
  /** Offset from the trace start, for the bar's left inset. */
  offsetNs: number;
}

export function SpanTree({ spans, events }: { spans: SpanRow[]; events: SpanEventRow[] }) {
  const [collapsed, setCollapsed] = useState<Set<string>>(new Set());
  const [selected, setSelected] = useState<string | null>(null);

  const toggleCollapsed = (id: string) =>
    setCollapsed((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });

  const { roots, total } = useMemo(() => buildForest(spans), [spans]);

  if (spans.length === 0) {
    return (
      <div className="empty-state">
        <div>
          <div className="empty-state__title">No spans for this session</div>
          <div className="muted">
            Spans are append-only: a replayed session renders identically to a live one.
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="span-tree">
      <div className="span-tree__head mono">
        <span>{spans.length} spans</span>
        <span className="dim">·</span>
        <span>{formatDuration(total)} wall</span>
      </div>
      <div className="span-tree__rows">
        {roots.map((node) => (
          <SpanRowView
            key={node.span.span_id}
            node={node}
            totalNs={total}
            collapsed={collapsed}
            onToggleCollapsed={toggleCollapsed}
            selected={selected}
            onSelect={setSelected}
            events={events}
          />
        ))}
      </div>
    </div>
  );
}

function SpanRowView({
  node,
  totalNs,
  collapsed,
  onToggleCollapsed,
  selected,
  onSelect,
  events,
}: {
  node: TreeNode;
  totalNs: number;
  collapsed: Set<string>;
  onToggleCollapsed: (id: string) => void;
  selected: string | null;
  onSelect: (id: string | null) => void;
  events: SpanEventRow[];
}) {
  const isCollapsed = collapsed.has(node.span.span_id);
  const spanEvents = events.filter((e) => e.span_id === node.span.span_id);
  const open = node.span.end_time_ns === undefined;
  const status = open ? 'running' : node.span.status_code === 'ERROR' ? 'error' : 'ok';

  return (
    <>
      <div
        className={`span-row${selected === node.span.span_id ? ' span-row--selected' : ''}`}
        style={{ paddingLeft: `calc(var(--sp-4) + ${node.depth} * 12px)` }}
        onClick={() => onSelect(selected === node.span.span_id ? null : node.span.span_id)}
      >
        {node.children.length > 0 ? (
          <button
            className="icon-btn"
            style={{ width: 14, height: 14 }}
            onClick={(e) => {
              e.stopPropagation();
              onToggleCollapsed(node.span.span_id);
            }}
          >
            <span
              className={`codicon ${isCollapsed ? 'codicon-chevron-right' : 'codicon-chevron-down'}`}
              aria-hidden
              style={{ fontSize: 10 }}
            />
          </button>
        ) : (
          <span style={{ width: 14 }} />
        )}

        <span
          className="span-dot"
          style={{
            background:
              status === 'error'
                ? css.statusErr
                : status === 'running'
                  ? css.statusRunning
                  : css.statusOk,
          }}
          aria-hidden
        />

        <span className="span-name mono truncate">{node.span.name}</span>

        {/* Waterfall bar: inset by start offset, width ∝ duration. */}
        <span className="span-bar-track" aria-hidden>
          <span
            className="span-bar"
            style={{
              left: `${totalNs > 0 ? (node.offsetNs / totalNs) * 100 : 0}%`,
              width: `${totalNs > 0 ? Math.max(0.6, (node.durationNs / totalNs) * 100) : 0}%`,
              background:
                status === 'error'
                  ? css.statusErr
                  : status === 'running'
                    ? css.statusRunning
                    : css.tierWrite,
              opacity: node.depth === 0 ? 0.85 : 0.6,
            }}
          />
        </span>

        <span className="span-duration mono">
          {open ? 'running' : formatDuration(node.durationNs)}
        </span>
      </div>

      {!isCollapsed
        ? node.children.map((child) => (
            <SpanRowView
              key={child.span.span_id}
              node={child}
              totalNs={totalNs}
              collapsed={collapsed}
              onToggleCollapsed={onToggleCollapsed}
              selected={selected}
              onSelect={onSelect}
              events={events}
            />
          ))
        : null}

      {/* Milestone span events render as a one-line annotation under their span. */}
      {!isCollapsed
        ? spanEvents.map((event) => (
            <div
              key={event.event_id}
              className="span-event mono"
              style={{ paddingLeft: `calc(var(--sp-24) + ${node.depth} * 12px)` }}
              title={JSON.stringify(event.attributes ?? {}, null, 2)}
            >
              <span className="codicon codicon-primitive-dot" aria-hidden />
              {event.name}
              <span className="dim">{formatEventAttrs(event)}</span>
            </div>
          ))
        : null}
    </>
  );
}

function formatEventAttrs(event: SpanEventRow): string {
  const attrs = event.attributes ?? {};
  const entries = Object.entries(attrs).slice(0, 2);
  if (entries.length === 0) return '';
  return entries
    .map(([k, v]) => `${k}=${typeof v === 'object' ? JSON.stringify(v) : String(v)}`)
    .join(' ');
}

function buildForest(spans: SpanRow[]): { roots: TreeNode[]; total: number } {
  const byId = new Map<string, SpanRow>();
  for (const span of spans) byId.set(span.span_id, span);

  const start = Math.min(...spans.map((s) => s.start_time_ns));
  const end = Math.max(...spans.map((s) => s.end_time_ns ?? s.start_time_ns + 1));
  const total = Math.max(1, end - start);

  const nodes = new Map<string, TreeNode>();
  for (const span of spans) {
    nodes.set(span.span_id, {
      span,
      children: [],
      depth: 0,
      durationNs: (span.end_time_ns ?? span.start_time_ns) - span.start_time_ns,
      offsetNs: span.start_time_ns - start,
    });
  }

  const roots: TreeNode[] = [];
  for (const span of spans) {
    const node = nodes.get(span.span_id)!;
    const parent = span.parent_span_id ? nodes.get(span.parent_span_id) : undefined;
    if (parent) parent.children.push(node);
    else roots.push(node);
  }

  // Depth-first so children inherit depth.
  const assign = (node: TreeNode, depth: number) => {
    node.depth = depth;
    node.children.sort((a, b) => a.span.start_time_ns - b.span.start_time_ns);
    for (const child of node.children) assign(child, depth + 1);
  };
  roots.sort((a, b) => a.span.start_time_ns - b.span.start_time_ns);
  for (const root of roots) assign(root, 0);

  return { roots, total };
}
