import { useEffect, useState } from 'react';
import type { Hlc } from '../../gateway/types';

export function formatDuration(ns: number): string {
  if (!Number.isFinite(ns) || ns < 0) return '—';
  const ms = ns / 1_000_000;
  if (ms < 1) return `${Math.round(ns / 1000)}µs`;
  if (ms < 1000) return `${ms < 10 ? ms.toFixed(1) : Math.round(ms)}ms`;
  const seconds = ms / 1000;
  if (seconds < 60) return `${seconds < 10 ? seconds.toFixed(1) : Math.round(seconds)}s`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m ${String(Math.round(seconds % 60)).padStart(2, '0')}s`;
  return `${Math.floor(minutes / 60)}h ${String(minutes % 60).padStart(2, '0')}m`;
}

export function useElapsedSince(mountedElapsedMs: number, active: boolean): number {
  const [extra, setExtra] = useState(0);

  useEffect(() => {
    if (!active) return;
    const started = performance.now();
    const id = window.setInterval(() => {
      setExtra(performance.now() - started);
    }, 500);
    return () => window.clearInterval(id);
  }, [active]);

  return active ? mountedElapsedMs + extra : mountedElapsedMs;
}

export function formatHlcShort(hlc: Hlc): string {
  return `${hlc.wall_ms.toString(16)}.${hlc.counter.toString(16)}`;
}

export function formatClock(wallMs: number): string {
  return new Date(wallMs).toLocaleTimeString('en-GB', { hour12: false });
}

export function mergeLabel(count: number): string {
  return `×${count}`;
}

export function formatArgs(value: unknown, indent = 0): string {
  const pad = '  '.repeat(indent);
  if (value === null) return 'null';
  if (typeof value === 'string') return JSON.stringify(value);
  if (typeof value === 'number' || typeof value === 'boolean') return String(value);
  if (Array.isArray(value)) {
    if (value.length === 0) return '[]';
    const primitive = value.every((v) => typeof v !== 'object' || v === null);
    if (primitive) return `[${value.map((v) => formatArgs(v, indent)).join(', ')}]`;
    return `[\n${value.map((v) => `${pad}  ${formatArgs(v, indent + 1)}`).join(',\n')}\n${pad}]`;
  }
  if (typeof value === 'object') {
    const entries = Object.entries(value as Record<string, unknown>);
    if (entries.length === 0) return '{}';
    return `{\n${entries
      .map(([k, v]) => `${pad}  ${k}: ${formatArgs(v, indent + 1)}`)
      .join(',\n')}\n${pad}}`;
  }
  return String(value);
}
