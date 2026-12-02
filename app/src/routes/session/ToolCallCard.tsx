/**
 * `ToolCallCard` (`frontend.md` §0, §4.2, §8.2; `docs/ui_design.md` §4).
 *
 * Information design, in priority order:
 *  1. status dot · mono tool name · **duration, right-aligned, tabular, always**
 *  2. the FULL input as a mono block with muted punctuation
 *  3. output truncated at 12 lines behind a *real* expander that says how many
 *     lines are hidden
 *  4. consecutive identical calls merge into `×N`, and expanding reveals each
 *     occurrence with its own duration
 *
 * Lifecycle comes from spans, never timers: `running` means the span has no
 * `end_time_ns`. Open-span durations read the injected clock, so a wall-clock
 * jump cannot fabricate progress.
 */

import { useMemo, useState } from 'react';
import type { SpanRow } from '../../gateway/types';
import { useElapsedMs } from '../../state/clock';
import { css } from '../../theme/css';
import { formatArgs, formatDuration } from './format';
import { displayToolName } from './toolDisplay';

export interface ToolOccurrence {
  callId: string;
  name: string;
  args: Record<string, unknown>;
  span: SpanRow | null;
  seq: number;
}

/** Output lines shown before the expander appears (§4 ToolCallCard). */
const OUTPUT_HEAD_LINES = 12;
/** Retained tail lines for an errored call, so head+tail both survive. */
const ERROR_TAIL_LINES = 3;

export function ToolCallCard({
  occurrences,
  onOpenSnap,
}: {
  occurrences: ToolOccurrence[];
  onOpenSnap?: (snapId: string, path?: string) => void;
}) {
  const [expanded, setExpanded] = useState(false);
  const [outputOpen, setOutputOpen] = useState(false);
  const merged = occurrences.length > 1;
  const primary = occurrences[0];
  const span = primary.span;

  const open = Boolean(span && span.end_time_ns === undefined);
  const status = deriveStatus(span, open);
  const durationNs =
    span && span.end_time_ns !== undefined ? span.end_time_ns - span.start_time_ns : 0;
  const liveElapsedMs = useElapsedMs(durationNs / 1_000_000, open);
  const durationLabel = open
    ? formatDuration(liveElapsedMs * 1_000_000)
    : formatDuration(durationNs);

  const statusColor =
    status === 'error' ? css.statusErr : status === 'running' ? css.statusRunning : css.statusOk;
  const output = String((span?.attributes as Record<string, unknown> | undefined)?.stdout ?? '');
  const toolLabel = displayToolName(primary.name);

  return (
    <div
      className="tool-card"
      style={{
        borderLeft: `2px solid ${
          status === 'error'
            ? css.statusErr
            : 'color-mix(in srgb, var(--fg-faint) 45%, transparent)'
        }`,
      }}
    >
      <div className="tool-card__head" onClick={() => merged && setExpanded((value) => !value)}>
        {merged ? (
          <span
            className={`codicon ${expanded ? 'codicon-chevron-down' : 'codicon-chevron-right'}`}
            aria-hidden
          />
        ) : (
          <span className="tool-card__dot" style={{ background: statusColor }} aria-hidden />
        )}
        <span
          className="tool-card__name"
          title={toolLabel.raw !== toolLabel.label ? toolLabel.raw : undefined}
        >
          {toolLabel.label}
        </span>
        {merged ? (
          <span className="chip" title={`${occurrences.length} consecutive identical calls merged`}>
            ×{occurrences.length}
          </span>
        ) : null}
        {status === 'running' ? <span className="chip chip--running">running</span> : null}
        {status === 'error' ? <span className="chip chip--err">error</span> : null}
        <span
          className="tool-card__duration"
          title={open ? 'span still open' : 'span.end_time_ns − span.start_time_ns'}
        >
          {durationLabel}
        </span>
      </div>

      {merged && expanded ? (
        <div className="tool-card__occurrences">
          {occurrences.map((occurrence) => {
            const occurrenceOpen = Boolean(
              occurrence.span && occurrence.span.end_time_ns === undefined,
            );
            const occurrenceNs =
              occurrence.span && occurrence.span.end_time_ns !== undefined
                ? occurrence.span.end_time_ns - occurrence.span.start_time_ns
                : 0;
            return (
              <div key={occurrence.callId} className="tool-card__occurrence">
                <span className="mono dim">seq {occurrence.seq}</span>
                <span className="mono">{occurrence.callId}</span>
                <span className="mono" style={{ marginLeft: 'auto', color: css.fgMuted }}>
                  {occurrenceOpen ? 'running' : formatDuration(occurrenceNs)}
                </span>
              </div>
            );
          })}
        </div>
      ) : null}

      <div className="tool-card__section-label">input</div>
      <pre className="tool-card__input">{formatArgs(primary.args)}</pre>

      {output ? (
        <OutputBlock
          output={output}
          open={outputOpen}
          onToggle={() => setOutputOpen((value) => !value)}
          isError={status === 'error'}
        />
      ) : null}

      {status === 'error' ? (
        <div className="tool-card__error mono">
          {String(
            (primary.span?.attributes as Record<string, unknown> | undefined)?.status_message ??
              'span closed with status_code = ERROR',
          )}
        </div>
      ) : null}

      <div className="tool-card__footer">
        {span?.input_snap_id ? (
          <button
            className="btn btn--sm btn--ghost"
            onClick={() => onOpenSnap?.(span.input_snap_id!, String(primary.args.path ?? ''))}
            title="Open in Workspace at this call's input snapshot"
          >
            Open in Workspace
          </button>
        ) : null}
        {span?.output_snap_id ? (
          <button
            className="btn btn--sm btn--ghost"
            onClick={() => onOpenSnap?.(span.output_snap_id!, String(primary.args.path ?? ''))}
            title="Open in Workspace at this call's output snapshot"
          >
            Open diff
          </button>
        ) : null}
        <span className="mono dim" style={{ marginLeft: 'auto' }} title={toolLabel.raw}>
          {span ? `${toolLabel.label} · ${span.kind.toLowerCase()}` : 'no span'}
        </span>
      </div>
    </div>
  );
}

function OutputBlock({
  output,
  open,
  onToggle,
  isError,
}: {
  output: string;
  open: boolean;
  onToggle: () => void;
  isError: boolean;
}) {
  const lines = useMemo(() => output.split('\n'), [output]);
  const hidden = Math.max(0, lines.length - OUTPUT_HEAD_LINES);

  const visible = useMemo(() => {
    if (open || !isError) return lines.slice(0, open ? lines.length : OUTPUT_HEAD_LINES);
    return [
      ...lines.slice(0, OUTPUT_HEAD_LINES),
      `… ${Math.max(0, hidden - ERROR_TAIL_LINES)} lines elided …`,
      ...lines.slice(-ERROR_TAIL_LINES),
    ];
  }, [lines, open, isError, hidden]);

  return (
    <>
      <div className="tool-card__section-label">
        output
        <span className="dim">{lines.length} lines</span>
      </div>
      <pre className="tool-card__output">{visible.join('\n')}</pre>
      {hidden > 0 || open ? (
        <button className="tool-card__expander" onClick={onToggle}>
          {open ? 'collapse output' : `show all ${lines.length} lines (${hidden} hidden)`}
        </button>
      ) : null}
    </>
  );
}

function deriveStatus(span: SpanRow | null, open: boolean): 'running' | 'ok' | 'error' | 'issued' {
  if (!span) return 'issued';
  if (open) return 'running';
  return span.status_code === 'ERROR' ? 'error' : 'ok';
}

/**
 * Merge rule (§4.2): consecutive identical calls — same `(name, args_sha256)` —
 * collapse into one card. A different call ends the run.
 */
export function mergeOccurrences(items: ToolOccurrence[]): ToolOccurrence[][] {
  const out: ToolOccurrence[][] = [];
  for (const item of items) {
    const last = out[out.length - 1];
    const lastPrimary = last?.[0];
    if (
      lastPrimary &&
      lastPrimary.name === item.name &&
      argsKey(lastPrimary.args) === argsKey(item.args)
    ) {
      last.push(item);
    } else {
      out.push([item]);
    }
  }
  return out;
}

function argsKey(args: Record<string, unknown>): string {
  try {
    return JSON.stringify(args, Object.keys(args).sort());
  } catch {
    return String(args);
  }
}
