import type { Hlc, TxLogRow, WorkspaceRoot } from './types';

export const WP_ID = 'wp_demo';
export const MAIN_BRANCH = 'br_main';

export interface Snapshot {
  snap_id: string;
  parent_snap_id?: string;
  hlc: Hlc;
  files: Record<string, string>;
}

export interface MockWorld {
  wp_id: string;
  branch_id: string;
  snapshots: Snapshot[];
  tx: TxLogRow[];
  roots: WorkspaceRoot[];
  head_snap_id: string;
  clock_wall: number;
  clock_counter: number;
}

const README = `# Demo Workspace

Concrete readable project used by the ReAssay mock gateway.

- src/main.ts boots the app
- src/app.ts wires routes
- src/util.ts holds helpers
`;

const MAIN_TS = `import { renderApp } from './app';

export function main(): void {
  renderApp(document.getElementById('root'));
}

main();
`;

const APP_TS_V1 = `export function renderApp(root: HTMLElement | null): void {
  if (!root) throw new Error('missing root');
  root.textContent = 'ReAssay demo';
}
`;

const APP_TS_V2 = `export function renderApp(root: HTMLElement | null): void {
  if (!root) throw new Error('missing root');
  root.innerHTML = '<h1>ReAssay demo</h1>';
}
`;

const UTIL_TS = `export function clamp(value: number, min: number, max: number): number {
  return Math.max(min, Math.min(max, value));
}

export function noop(): void {}
`;

const NOTES_MD = `# Notes

Scrub the shared timeline to read any snapshot.
`;

const MAIN_TS_V2 = `import { renderApp } from './app';

export function main(): void {
  renderApp(document.getElementById('root'));
}

if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', main);
} else {
  main();
}
`;

const PKG_JSON = '{\n  "name": "demo",\n  "private": true,\n  "type": "module"\n}\n';

function baseFiles(): Record<string, string> {
  return {
    'README.md': README,
    'package.json': PKG_JSON,
    'src/main.ts': MAIN_TS,
    'src/app.ts': APP_TS_V1,
    'src/util.ts': UTIL_TS,
  };
}

export function buildWorld(nowMs: number): MockWorld {
  const f1 = baseFiles();
  const f2 = { ...f1, 'src/app.ts': APP_TS_V2 };
  const f3 = { ...f2, 'docs/notes.md': NOTES_MD };
  const f4 = { ...f3, 'src/main.ts': MAIN_TS_V2 };

  const raw: Array<{ id: string; files: Record<string, string>; parent?: string; wall: number }> = [
    { id: 'snap_0001', files: f1, wall: nowMs - 4000 },
    { id: 'snap_0002', files: f2, wall: nowMs - 3000, parent: 'snap_0001' },
    { id: 'snap_0003', files: f3, wall: nowMs - 2000, parent: 'snap_0002' },
    { id: 'snap_0004', files: f4, wall: nowMs - 1000, parent: 'snap_0003' },
  ];

  let counter = 0;
  const snapshots: Snapshot[] = raw.map((s) => ({
    snap_id: s.id,
    parent_snap_id: s.parent,
    hlc: { wall_ms: s.wall, counter: counter++ },
    files: s.files,
  }));

  const tx: TxLogRow[] = [
    row(1, 'snap_0001', 'snap_0001', nowMs - 4000, 0, 'writer.agent', 0, 0, []),
    row(2, 'snap_0001', 'snap_0002', nowMs - 3000, 1, 'writer.agent', 1, 1, ['fs_sed']),
    row(3, 'snap_0002', 'snap_0003', nowMs - 2000, 2, 'writer.human', 1, 1, ['fs_tee']),
    row(4, 'snap_0003', 'snap_0004', nowMs - 1000, 3, 'writer.agent', 1, 1, ['fs_sed']),
  ];

  return {
    wp_id: WP_ID,
    branch_id: MAIN_BRANCH,
    snapshots,
    tx,
    roots: [
      {
        mount_path: '/workspace',
        host_path: 'C:/Users/Public/WorkPlace/ReAssay',
        is_private: 0,
        live: true,
      },
      {
        mount_path: '/scratch',
        host_path: 'C:/Users/Public/WorkPlace/ReAssay/.tmp',
        is_private: 1,
        live: false,
      },
    ],
    head_snap_id: 'snap_0004',
    clock_wall: nowMs,
    clock_counter: counter,
  };
}

function row(
  tx_seq: number,
  base_snap_id: string,
  new_snap_id: string,
  hlc_wall_ms: number,
  hlc_counter: number,
  writer_principal: string,
  is_reversible: 0 | 1,
  changed_path_count: number,
  invocation_ids: string[],
): TxLogRow {
  return {
    tx_seq,
    branch_id: MAIN_BRANCH,
    hlc_wall_ms,
    hlc_counter,
    base_snap_id,
    new_snap_id,
    writer_principal,
    is_reversible,
    changed_path_count,
    invocation_ids,
  };
}
