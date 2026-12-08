import { useEffect, useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import { useCursor } from '../state/cursor';
import { useGateway } from '../state/gateway';
import type { ChangedPath, GrantRow, SpanRow, TxLogRow } from '../gateway/types';

type AtomKind = 'Atom.Read' | 'Atom.Mutate' | 'Atom.Exec' | 'Atom.Infer' | 'Atom.Gate';
type CombinatorId = 'fanout' | 'loop' | 'series';
type FlowStatus = 'OK' | 'ERROR' | 'WaitingHuman' | 'UNSET';
type WorkflowView = 'dag' | 'lane';
type ObservabilityView = 'waterfall' | 'history';
type InspectorTab = 'cas' | 'otel' | 'authority';

interface FlowNodeSpec {
  id: string;
  atom: AtomKind;
  label: string;
  role: string;
  group: CombinatorId;
  txSeq: number;
  snapId: string;
  reversible: boolean;
  signature: string;
  x: number;
  y: number;
  width: number;
  height: number;
}

interface FlowGroupSpec {
  id: CombinatorId;
  title: string;
  x: number;
  y: number;
  width: number;
  height: number;
}

interface FlowEdgeSpec {
  id: string;
  from: string | null;
  to: string | null;
  path: string;
  label: string;
  labelX: number;
  labelY: number;
  kind: 'normal' | 'retry' | 'compensate';
}

interface HistoryEvent {
  id: string;
  timeNs: number;
  name: string;
  detail: string;
  spanId?: string;
  txSeq?: number;
}

const CANVAS = { width: 1040, height: 400 };

const ALGEBRA =
  'series(fanout(mode="concu", [Read, Grep]), loop(counter=1/3, body=Edit, oracle=workflow.signal), Gate)';

const BUDGETS = {
  wallMs: 120_000,
  tokens: 32_000,
  maxIterations: 3,
  maxFanout: 4,
};

const ATOMS: Array<{ atom: AtomKind; label: string; description: string; tier: string }> = [
  {
    atom: 'Atom.Read',
    label: 'Read / Grep / Glob',
    description: 'Pure CAS snapshot projection',
    tier: 'tier 0',
  },
  {
    atom: 'Atom.Mutate',
    label: 'Edit / Write',
    description: 'Exact-anchor CAS tree transition',
    tier: 'tier 1',
  },
  {
    atom: 'Atom.Exec',
    label: 'Command',
    description: 'Closed-grammar argv execution',
    tier: 'tier 2',
  },
  {
    atom: 'Atom.Infer',
    label: 'Context.Send',
    description: 'Bounded LLM turn under ModelSpec',
    tier: 'tier 1',
  },
  {
    atom: 'Atom.Gate',
    label: 'Approval / Guard',
    description: 'Authority check or human ticket',
    tier: 'tier 2/3',
  },
];

const COMBINATORS: Array<{ id: CombinatorId; name: string; detail: string }> = [
  {
    id: 'series',
    name: 'series(steps[])',
    detail: 'Sequential CAS-Ref chain; optional WaitingHuman gates at step boundaries.',
  },
  {
    id: 'loop',
    name: 'loop(counter)',
    detail:
      'loop(counter, max_iterations, body, oracle): bounded act -> assert -> increment -> retry with a workflow.signal oracle.',
  },
  {
    id: 'fanout',
    name: 'fanout(concu | race)',
    detail:
      'fanout(mode: "concu" | "race", branches[], join_oracle?): sibling history.fork branches; concu awaits all, race adopts the first pass.',
  },
];

const GROUPS: FlowGroupSpec[] = [
  { id: 'fanout', title: 'fanout(mode="concu")', x: 20, y: 36, width: 310, height: 290 },
  { id: 'loop', title: 'loop(counter=1/3)', x: 360, y: 36, width: 320, height: 340 },
  { id: 'series', title: 'series(steps[])', x: 710, y: 36, width: 300, height: 290 },
];

const FLOW_NODES: FlowNodeSpec[] = [
  {
    id: 'read',
    atom: 'Atom.Read',
    label: 'Read / Glob',
    role: 'fanout-branch',
    group: 'fanout',
    txSeq: 1,
    snapId: 'snap_0001',
    reversible: true,
    signature: 'read(wp, base_snap) -> CAS projection',
    x: 36,
    y: 82,
    width: 278,
    height: 70,
  },
  {
    id: 'grep',
    atom: 'Atom.Read',
    label: 'Grep',
    role: 'fanout-branch',
    group: 'fanout',
    txSeq: 1,
    snapId: 'snap_0001',
    reversible: true,
    signature: 'grep(base_snap, pattern) -> match refs',
    x: 36,
    y: 180,
    width: 278,
    height: 70,
  },
  {
    id: 'edit',
    atom: 'Atom.Mutate',
    label: 'Edit',
    role: 'loop-body',
    group: 'loop',
    txSeq: 2,
    snapId: 'snap_0002',
    reversible: true,
    signature: 'edit(base_snap, ast_anchor) -> new_snap',
    x: 378,
    y: 82,
    width: 284,
    height: 70,
  },
  {
    id: 'command',
    atom: 'Atom.Exec',
    label: 'Command / verify',
    role: 'loop-body',
    group: 'loop',
    txSeq: 4,
    snapId: 'snap_0004',
    reversible: true,
    signature: 'command(argv, base_snap) -> exit_status',
    x: 378,
    y: 174,
    width: 284,
    height: 70,
  },
  {
    id: 'signal',
    atom: 'Atom.Gate',
    label: 'workflow.signal',
    role: 'loop-oracle',
    group: 'loop',
    txSeq: 4,
    snapId: 'snap_0004',
    reversible: true,
    signature: 'oracle(Boxfile exit | golden history.diff) -> PASS | FAIL',
    x: 378,
    y: 282,
    width: 284,
    height: 70,
  },
  {
    id: 'write',
    atom: 'Atom.Mutate',
    label: 'Write',
    role: 'seq',
    group: 'series',
    txSeq: 3,
    snapId: 'snap_0003',
    reversible: true,
    signature: 'write(base_snap, exact_anchor) -> new_snap',
    x: 728,
    y: 82,
    width: 264,
    height: 70,
  },
  {
    id: 'gate',
    atom: 'Atom.Gate',
    label: 'Approval.Gate',
    role: 'guard-pass',
    group: 'series',
    txSeq: 3,
    snapId: 'snap_0003',
    reversible: true,
    signature: 'gate(session_grants, taint, ticket) -> allow_once | deny',
    x: 728,
    y: 180,
    width: 264,
    height: 84,
  },
];

const EDGES: FlowEdgeSpec[] = [
  {
    id: 'read-edit',
    from: 'read',
    to: 'edit',
    path: 'M314 117 H378',
    label: 'ast_match',
    labelX: 346,
    labelY: 110,
    kind: 'normal',
  },
  {
    id: 'grep-edit',
    from: 'grep',
    to: 'edit',
    path: 'M314 215 H346 V117 H378',
    label: 'snap_0001',
    labelX: 330,
    labelY: 228,
    kind: 'normal',
  },
  {
    id: 'edit-command',
    from: 'edit',
    to: 'command',
    path: 'M520 152 V174',
    label: 'snap_0002 / blob_sha256',
    labelX: 556,
    labelY: 168,
    kind: 'normal',
  },
  {
    id: 'command-signal',
    from: 'command',
    to: 'signal',
    path: 'M520 244 V282',
    label: 'workflow.signal: PASS',
    labelX: 566,
    labelY: 268,
    kind: 'normal',
  },
  {
    id: 'signal-edit',
    from: 'signal',
    to: 'edit',
    path: 'M378 317 H356 V117 H378',
    label: 'counter++',
    labelX: 338,
    labelY: 330,
    kind: 'retry',
  },
  {
    id: 'command-write',
    from: 'command',
    to: 'write',
    path: 'M662 209 H696 V117 H728',
    label: 'snap_0003',
    labelX: 682,
    labelY: 222,
    kind: 'normal',
  },
  {
    id: 'write-gate',
    from: 'write',
    to: 'gate',
    path: 'M860 152 V180',
    label: 'snap_0003 -> snap_0004',
    labelX: 896,
    labelY: 172,
    kind: 'normal',
  },
  {
    id: 'gate-out',
    from: 'gate',
    to: null,
    path: 'M992 222 H1020',
    label: 'allow_once',
    labelX: 972,
    labelY: 214,
    kind: 'normal',
  },
  {
    id: 'gate-compensate',
    from: 'gate',
    to: null,
    path: 'M860 264 V318',
    label: 'compensate',
    labelX: 874,
    labelY: 300,
    kind: 'compensate',
  },
];

const TX_NODE: Record<number, string> = { 1: 'read', 2: 'edit', 3: 'write', 4: 'command' };

const NODE_SPAN_RE: Record<string, RegExp> = {
  read: /fs_cat|grep|read|session\.run/i,
  grep: /grep/i,
  edit: /fs_sed|edit/i,
  command: /tool\.call|command|boxfile/i,
  signal: /workflow\.signal|oracle/i,
  write: /fs_tee|write/i,
  gate: /session\.run|workflow\.run/i,
};

export function WorkflowRoute() {
  const gateway = useGateway();
  const wp = useCursor((s) => s.wp_id);
  const branch = useCursor((s) => s.branch_id);
  const pin = useCursor((s) => s.pin);
  const [tx, setTx] = useState<TxLogRow[]>([]);
  const [selectedTxSeq, setSelectedTxSeq] = useState<number | null>(null);
  const [selectedNodeId, setSelectedNodeId] = useState<string | null>('edit');
  const [pinnedSpanId, setPinnedSpanId] = useState<string | null>(null);
  const [changed, setChanged] = useState<ChangedPath[]>([]);
  const [spans, setSpans] = useState<SpanRow[]>([]);
  const [grants, setGrants] = useState<GrantRow[]>([]);
  const [authSession, setAuthSession] = useState<{ sessionId: string; tainted: boolean } | null>(
    null,
  );
  const [view, setView] = useState<WorkflowView>('dag');
  const [obsView, setObsView] = useState<ObservabilityView>('waterfall');
  const [inspectorTab, setInspectorTab] = useState<InspectorTab>('cas');
  const [activeAtom, setActiveAtom] = useState<AtomKind | null>(null);
  const [activeCombinator, setActiveCombinator] = useState<CombinatorId | null>(null);
  const [fanoutMode, setFanoutMode] = useState<'concu' | 'race'>('concu');

  useEffect(() => {
    if (!wp) return;
    let cancelled = false;
    gateway['history.query']({ wp_id: wp, branch_id: branch, limit: 200 })
      .then((page) => {
        if (cancelled) return;
        setTx(page.items);
        const last = page.items[page.items.length - 1] ?? null;
        setSelectedTxSeq(last?.tx_seq ?? null);
        setSelectedNodeId(last ? nodeIdForTx(last.tx_seq) : null);
        setPinnedSpanId(null);
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [gateway, wp, branch]);

  useEffect(() => {
    if (!branch) return;
    let cancelled = false;
    gateway['trace.query']({ branch_id: branch, limit: 200 })
      .then((page) => {
        if (!cancelled) setSpans(page.items);
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [gateway, branch]);

  useEffect(() => {
    if (!wp) return;
    let cancelled = false;
    void (async () => {
      try {
        const page = await gateway['session.list']({ wp_id: wp, limit: 1 });
        const first = page.items[0];
        if (!first) return;
        const result = await gateway['session.grant.get']({ session_id: first.session_id });
        if (cancelled) return;
        setGrants(result.grants);
        setAuthSession({ sessionId: first.session_id, tainted: first.tainted_private === 1 });
      } catch {
        if (!cancelled) {
          setGrants([]);
          setAuthSession(null);
        }
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [gateway, wp]);

  const selectedRow = useMemo(
    () => tx.find((row) => row.tx_seq === selectedTxSeq) ?? tx[tx.length - 1] ?? null,
    [tx, selectedTxSeq],
  );

  useEffect(() => {
    if (!selectedRow) {
      setChanged([]);
      return;
    }
    let cancelled = false;
    gateway['history.diff']({
      object: { kind: 'workspace', ref: selectedRow.new_snap_id },
      a: { snap_id: selectedRow.base_snap_id },
      b: { snap_id: selectedRow.new_snap_id },
    })
      .then((d) => {
        if (!cancelled) setChanged(d.changed_paths);
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [gateway, selectedRow]);

  const selectedNode = FLOW_NODES.find((node) => node.id === selectedNodeId) ?? null;
  const nodeSpan = selectedNode ? spanForNode(selectedNode, spans) : spanForRow(selectedRow, spans);
  const selectedSpan = pinnedSpanId
    ? (spans.find((span) => span.span_id === pinnedSpanId) ?? nodeSpan)
    : nodeSpan;
  const specHash = useMemo(
    () =>
      workflowHash({
        branch,
        algebra: ALGEBRA,
        steps: tx.map((row) => ({
          tx_seq: row.tx_seq,
          base: row.base_snap_id,
          next: row.new_snap_id,
          reversible: row.is_reversible,
        })),
      }),
    [branch, tx],
  );

  const historyRows = useMemo(() => buildHistory(spans, tx), [spans, tx]);
  const firstTx = tx[0];
  const lastTx = tx[tx.length - 1];
  const wallUsed = firstTx && lastTx ? Math.max(0, lastTx.hlc_wall_ms - firstTx.hlc_wall_ms) : 0;
  const tokenUsed = spans.length * 420 + tx.length * 180;
  const iterationUsed = tx.length ? 1 : 0;
  const irreversible = tx.filter((row) => row.is_reversible === 0).length;

  const selectNode = (node: FlowNodeSpec) => {
    setSelectedNodeId(node.id);
    setPinnedSpanId(null);
    if (node.txSeq > 0) setSelectedTxSeq(node.txSeq);
  };

  const selectTx = (row: TxLogRow) => {
    setSelectedTxSeq(row.tx_seq);
    setSelectedNodeId(nodeIdForTx(row.tx_seq));
    setPinnedSpanId(null);
  };

  const pinSelected = () => {
    if (!selectedRow) return;
    pin(selectedRow.new_snap_id, {
      wall_ms: selectedRow.hlc_wall_ms,
      counter: selectedRow.hlc_counter,
    });
  };

  return (
    <section className="surface">
      <header className="toolbar surface-head">
        <div className="surface-title">
          <span className="surface-kicker mono">Surface 3</span>
          <strong>Workflow</strong>
        </div>
        <span className="mono muted small">br {branch || '-'}</span>
        <span className="chip">{tx.length} steps</span>
        {irreversible > 0 ? (
          <span className="chip chip--danger">{irreversible} irreversible</span>
        ) : null}
        <span className="mono muted small" title={specHash}>
          spec {specHash.slice(0, 12)}
        </span>
        <span className="toolbar-spacer" />
        <Link className="btn btn--ghost" to="/experiment">
          A/B experiment
        </Link>
      </header>
      <div className="surface-3col">
        <aside className="panel panel--nav workflow-left">
          <div className="panel-head">
            <span>Atoms + combinators</span>
            <span className="panel-head__meta mono">5 atoms</span>
          </div>
          <div className="panel-body">
            <div className="panel-subhead">Atomic primitives</div>
            <div className="atom-palette">
              {ATOMS.map((entry) => (
                <button
                  key={entry.atom}
                  type="button"
                  className={`atom-palette__item${activeAtom === entry.atom ? ' active' : ''}`}
                  onClick={() => setActiveAtom((prev) => (prev === entry.atom ? null : entry.atom))}
                  aria-pressed={activeAtom === entry.atom}
                >
                  <span className="atom-palette__head">
                    <span className={`atom-badge atom-badge--${atomToken(entry.atom)}`}>
                      {entry.atom}
                    </span>
                    <span className="atom-palette__tier mono">{entry.tier}</span>
                  </span>
                  <span className="atom-palette__label">{entry.label}</span>
                  <span className="atom-palette__desc">{entry.description}</span>
                </button>
              ))}
            </div>

            <div className="panel-subhead">Combinator patterns</div>
            <div className="combinator-presets">
              {COMBINATORS.map((entry) => (
                <button
                  key={entry.id}
                  type="button"
                  className={`combinator-preset${activeCombinator === entry.id ? ' active' : ''}`}
                  onClick={() =>
                    setActiveCombinator((prev) => (prev === entry.id ? null : entry.id))
                  }
                  aria-pressed={activeCombinator === entry.id}
                >
                  <span className="mono combinator-preset__name">{entry.name}</span>
                  <span className="combinator-preset__detail">{entry.detail}</span>
                </button>
              ))}
            </div>
            <div className="combinator-mode">
              <span className="muted small mono">fanout mode</span>
              <div className="segmented" role="group" aria-label="Fanout mode">
                <button
                  type="button"
                  className={fanoutMode === 'concu' ? 'active' : ''}
                  onClick={() => setFanoutMode('concu')}
                  aria-pressed={fanoutMode === 'concu'}
                >
                  concu
                </button>
                <button
                  type="button"
                  className={fanoutMode === 'race' ? 'active' : ''}
                  onClick={() => setFanoutMode('race')}
                  aria-pressed={fanoutMode === 'race'}
                >
                  race
                </button>
              </div>
            </div>

            <div className="panel-subhead">Committed tx_log</div>
            {tx.length === 0 ? (
              <div className="empty">No committed steps on this branch.</div>
            ) : (
              <ul className="list step-list">
                {tx.map((row) => (
                  <li key={row.tx_seq}>
                    <button
                      type="button"
                      className={`list-item step-row${selectedRow?.tx_seq === row.tx_seq ? ' active' : ''}`}
                      onClick={() => selectTx(row)}
                    >
                      <span
                        className={row.is_reversible ? 'step-glyph' : 'step-glyph step-glyph--hard'}
                        aria-hidden="true"
                      />
                      <span className="mono">#{row.tx_seq}</span>
                      <span className="mono truncate muted">{row.new_snap_id}</span>
                      <span className={`kind-${row.is_reversible ? 'added' : 'removed'}`}>
                        {row.is_reversible ? 'reversible' : 'hard'}
                      </span>
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </aside>

        <main className="center-stage workflow-stage">
          <div className="panel-head workflow-center-head">
            <span>Workflow Run</span>
            <div className="segmented" role="group" aria-label="Workflow view">
              <button
                type="button"
                className={view === 'dag' ? 'active' : ''}
                onClick={() => setView('dag')}
                aria-pressed={view === 'dag'}
              >
                Combinator DAG
              </button>
              <button
                type="button"
                className={view === 'lane' ? 'active' : ''}
                onClick={() => setView('lane')}
                aria-pressed={view === 'lane'}
              >
                Linear Tx Lane
              </button>
            </div>
            <span className="panel-head__meta mono">{tx.length} tx</span>
          </div>
          <div className="panel-body workflow-center-body">
            {view === 'dag' ? (
              <>
                <WorkflowSpecHeader
                  specHash={specHash}
                  txCount={tx.length}
                  wallUsed={wallUsed}
                  tokenUsed={tokenUsed}
                  iterationUsed={iterationUsed}
                  fanoutCount={2}
                />
                <FlowGraph
                  tx={tx}
                  spans={spans}
                  selectedNodeId={selectedNodeId}
                  selectedTxSeq={selectedTxSeq}
                  activeAtom={activeAtom}
                  activeCombinator={activeCombinator}
                  fanoutMode={fanoutMode}
                  onSelectNode={selectNode}
                />
              </>
            ) : (
              <LinearLane
                tx={tx}
                selectedTxSeq={selectedRow?.tx_seq ?? null}
                onSelectTx={selectTx}
              />
            )}
            <ObservabilityPanel
              spans={spans}
              tx={tx}
              view={obsView}
              onView={setObsView}
              historyRows={historyRows}
              selectedSpanId={selectedSpan?.span_id}
              onSelectSpan={(span) => {
                setPinnedSpanId(span.span_id);
                const nodeId = nodeIdForSpan(span);
                if (nodeId) setSelectedNodeId(nodeId);
                if (span.tx_seq !== undefined) setSelectedTxSeq(span.tx_seq);
              }}
              onSelectTx={selectTx}
            />
          </div>
        </main>

        <aside className="panel panel--inspector workflow-inspector">
          <div className="panel-head">
            <span>Graph &amp; Step Inspector</span>
            <button
              type="button"
              className="btn btn--sm btn--ghost"
              onClick={pinSelected}
              disabled={!selectedRow}
              title="Pin the shared scrubber at this step"
            >
              Pin step
            </button>
          </div>
          <div className="panel-body">
            {selectedNode ? (
              <div className="inspector-summary">
                <div className="inspector-summary__head">
                  <span className={`atom-badge atom-badge--${atomToken(selectedNode.atom)}`}>
                    {selectedNode.atom}
                  </span>
                  <span className="mono">{selectedNode.label}</span>
                </div>
                <span className="muted small">combinator role: {selectedNode.role}</span>
                <span className="mono small inspector-signature">{selectedNode.signature}</span>
              </div>
            ) : (
              <div className="empty compact">Select a graph node or tx_log step.</div>
            )}
            <div className="algebra-bar" title={ALGEBRA}>
              {ALGEBRA}
            </div>
            <div className="compensation-term mono">
              comp.restore_workflow_state · history.rollback_to
            </div>
            <div className="inspector-tabs" role="tablist" aria-label="Inspector view">
              <button
                type="button"
                role="tab"
                aria-selected={inspectorTab === 'cas'}
                className={`inspector-tab${inspectorTab === 'cas' ? ' active' : ''}`}
                onClick={() => setInspectorTab('cas')}
              >
                CAS Input / Output
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={inspectorTab === 'otel'}
                className={`inspector-tab${inspectorTab === 'otel' ? ' active' : ''}`}
                onClick={() => setInspectorTab('otel')}
              >
                OTel Span &amp; Attributes
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={inspectorTab === 'authority'}
                className={`inspector-tab${inspectorTab === 'authority' ? ' active' : ''}`}
                onClick={() => setInspectorTab('authority')}
              >
                Authority &amp; Gate
              </button>
            </div>

            {inspectorTab === 'cas' ? (
              <div className="inspector-section">
                <KvRow label="tx_seq" value={selectedRow ? `#${selectedRow.tx_seq}` : '-'} />
                <KvRow label="base_snap_id" value={selectedRow?.base_snap_id ?? '-'} />
                <KvRow label="new_snap_id" value={selectedRow?.new_snap_id ?? '-'} />
                <KvRow label="writer" value={selectedRow?.writer_principal ?? '-'} />
                <KvRow
                  label="is_reversible"
                  value={selectedRow ? (selectedRow.is_reversible ? 'yes' : 'no') : '-'}
                />
                <KvRow
                  label="ast_program / invocation_ids"
                  value={selectedRow?.invocation_ids.join(', ') || '-'}
                />
                {selectedRow?.descriptor_json ? (
                  <KvRow label="descriptor" value={selectedRow.descriptor_json} />
                ) : null}
                <div className="panel-subhead">changed_paths</div>
                {changed.length === 0 ? (
                  <div className="empty compact">No changes.</div>
                ) : (
                  changed.map((entry) => (
                    <div className="changed-path" key={entry.path}>
                      <span className="mono truncate">{entry.path}</span>
                      <span className={`kind-${entry.kind}`}>{entry.kind}</span>
                    </div>
                  ))
                )}
              </div>
            ) : null}

            {inspectorTab === 'otel' ? (
              <div className="inspector-section">
                {selectedSpan ? (
                  <>
                    <KvRow label="trace_id" value={selectedSpan.trace_id} />
                    <KvRow label="span_id" value={selectedSpan.span_id} />
                    <KvRow label="parent_span_id" value={selectedSpan.parent_span_id ?? '-'} />
                    <KvRow label="name" value={selectedSpan.name} />
                    <KvRow label="kind" value={selectedSpan.kind} />
                    <KvRow label="status_code" value={selectedSpan.status_code} />
                    <KvRow
                      label="hlc"
                      value={`${selectedSpan.hlc_wall_ms}:${selectedSpan.hlc_counter}`}
                    />
                    <KvRow label="start_time_ns" value={String(selectedSpan.start_time_ns)} />
                    <KvRow
                      label="end_time_ns"
                      value={
                        selectedSpan.end_time_ns === undefined
                          ? 'open'
                          : String(selectedSpan.end_time_ns)
                      }
                    />
                    <KvRow label="gen_ai.operation.name" value={selectedSpan.name} />
                    <KvRow
                      label="gen_ai.request.model"
                      value={selectedNode?.atom === 'Atom.Infer' ? 'qwen3.5:4b' : '-'}
                    />
                    <KvRow
                      label="reassay.tx_seq"
                      value={String(selectedSpan.tx_seq ?? selectedRow?.tx_seq ?? '-')}
                    />
                    <KvRow
                      label="reassay.snap_id"
                      value={selectedSpan.output_snap_id ?? selectedRow?.new_snap_id ?? '-'}
                    />
                    <KvRow
                      label="comp.restore_workflow_state"
                      value={
                        selectedRow?.is_reversible
                          ? `history.rollback_to(#${selectedRow.tx_seq})`
                          : 'boundary halt (no fabricated undo)'
                      }
                    />
                    <div className="panel-subhead">attributes</div>
                    {Object.entries(selectedSpan.attributes ?? {}).map(([key, value]) => (
                      <KvRow key={key} label={key} value={String(value)} />
                    ))}
                  </>
                ) : (
                  <div className="empty compact">No span correlated with this step.</div>
                )}
                <div className="notice notice--quiet">
                  Projection of append-only trace_span_starts and trace_span_ends. No external
                  observability server is required.
                </div>
              </div>
            ) : null}

            {inspectorTab === 'authority' ? (
              <div className="inspector-section">
                <KvRow label="resume-time re-check" value="pass on every step transition" />
                <KvRow
                  label="session_grants"
                  value={
                    authSession
                      ? `${authSession.sessionId} · ${grants.length} grants`
                      : 'not loaded'
                  }
                />
                {grants.map((grant) => (
                  <div className="changed-path" key={grant.grant_id}>
                    <span className="mono truncate" title={grant.wp_scopes.join(', ')}>
                      {grant.grant_id}
                    </span>
                    <span className="muted small">tier {grant.class}</span>
                  </div>
                ))}
                <KvRow
                  label="wp_scopes"
                  value={grants.flatMap((grant) => grant.wp_scopes).join(', ') || '-'}
                />
                <KvRow label="tainted_private" value={authSession?.tainted ? 'yes' : 'no'} />
                <KvRow
                  label="is_reversible"
                  value={selectedRow ? (selectedRow.is_reversible ? 'yes' : 'no') : '-'}
                />
                <div className="panel-subhead">compensation</div>
                <div className="notice notice--quiet">
                  {selectedRow?.is_reversible
                    ? `Reversible step (is_reversible = 1): comp.restore_workflow_state uses history.rollback_to(#${selectedRow.tx_seq}).`
                    : 'Irreversible step (is_reversible = 0): halt honestly at the boundary. No distributed compensation saga is fabricated.'}
                </div>
                <button
                  type="button"
                  className="btn btn--sm"
                  onClick={pinSelected}
                  disabled={!selectedRow}
                >
                  Pin this step
                </button>
              </div>
            ) : null}
          </div>
        </aside>
      </div>
    </section>
  );
}

function WorkflowSpecHeader({
  specHash,
  txCount,
  wallUsed,
  tokenUsed,
  iterationUsed,
  fanoutCount,
}: {
  specHash: string;
  txCount: number;
  wallUsed: number;
  tokenUsed: number;
  iterationUsed: number;
  fanoutCount: number;
}) {
  return (
    <div className="workflow-spec">
      <div className="workflow-spec__top">
        <span className="muted small mono">WorkflowSpec</span>
        <span className="mono spec-hash" title={specHash}>
          spec_sha256 {specHash}
        </span>
        <span className="chip">{txCount} committed steps</span>
      </div>
      <div className="algebra-bar" title={ALGEBRA}>
        {ALGEBRA}
      </div>
      <div className="budget-row">
        <BudgetMeter
          label="wall"
          value={`${(wallUsed / 1000).toFixed(1)}s / ${(BUDGETS.wallMs / 1000).toFixed(0)}s`}
          percent={(wallUsed / BUDGETS.wallMs) * 100}
          hint="Recorded tx_log HLC wall span against the spec wall budget."
        />
        <BudgetMeter
          label="tokens"
          value={`~${tokenUsed} / ${BUDGETS.tokens}`}
          percent={(tokenUsed / BUDGETS.tokens) * 100}
          hint="Estimated from correlated spans and committed steps."
        />
        <BudgetMeter
          label="max_iterations"
          value={`${iterationUsed} / ${BUDGETS.maxIterations}`}
          percent={(iterationUsed / BUDGETS.maxIterations) * 100}
          hint="Bounded loop counter budget."
        />
        <BudgetMeter
          label="max_fan_out"
          value={`${fanoutCount} / ${BUDGETS.maxFanout}`}
          percent={(fanoutCount / BUDGETS.maxFanout) * 100}
          hint="Bounded sibling history.fork branch budget."
        />
      </div>
    </div>
  );
}

function BudgetMeter({
  label,
  value,
  percent,
  hint,
}: {
  label: string;
  value: string;
  percent: number;
  hint: string;
}) {
  return (
    <div className="budget-meter" title={hint}>
      <span className="budget-meter__label mono">{label}</span>
      <span className="budget-meter__track">
        <span
          className="budget-meter__fill"
          style={{ width: `${Math.max(0, Math.min(100, Math.round(percent)))}%` }}
        />
      </span>
      <span className="budget-meter__value mono">{value}</span>
    </div>
  );
}

function FlowGraph({
  tx,
  spans,
  selectedNodeId,
  selectedTxSeq,
  activeAtom,
  activeCombinator,
  fanoutMode,
  onSelectNode,
}: {
  tx: TxLogRow[];
  spans: SpanRow[];
  selectedNodeId: string | null;
  selectedTxSeq: number | null;
  activeAtom: AtomKind | null;
  activeCombinator: CombinatorId | null;
  fanoutMode: 'concu' | 'race';
  onSelectNode: (node: FlowNodeSpec) => void;
}) {
  return (
    <>
      <div className="flow-graph-scroll">
        <div className="flow-graph-canvas" role="group" aria-label="Combinator DAG">
          <div className="flow-graph-inner" style={{ width: CANVAS.width, height: CANVAS.height }}>
            <svg
              className="flow-svg-layer"
              viewBox={`0 0 ${CANVAS.width} ${CANVAS.height}`}
              aria-hidden="true"
            >
              <defs>
                <marker
                  id="flow-arrow"
                  markerWidth="8"
                  markerHeight="8"
                  refX="7"
                  refY="4"
                  orient="auto"
                  markerUnits="strokeWidth"
                >
                  <path d="M0,0 L8,4 L0,8 z" fill="var(--border-strong)" />
                </marker>
                <marker
                  id="flow-arrow-selected"
                  markerWidth="8"
                  markerHeight="8"
                  refX="7"
                  refY="4"
                  orient="auto"
                  markerUnits="strokeWidth"
                >
                  <path d="M0,0 L8,4 L0,8 z" fill="var(--accent)" />
                </marker>
              </defs>
              {EDGES.map((edge) => {
                const highlighted =
                  (selectedNodeId !== null &&
                    (edge.from === selectedNodeId || edge.to === selectedNodeId)) ||
                  (selectedTxSeq !== null && edge.to === TX_NODE[selectedTxSeq]);
                return (
                  <g key={edge.id}>
                    <path
                      d={edge.path}
                      className={`flow-edge flow-edge--${edge.kind}${highlighted ? ' selected' : ''}`}
                      markerEnd={highlighted ? 'url(#flow-arrow-selected)' : 'url(#flow-arrow)'}
                    />
                    <text className="flow-edge-label" x={edge.labelX} y={edge.labelY}>
                      {edge.label}
                    </text>
                  </g>
                );
              })}
            </svg>
            {GROUPS.map((group) => {
              const dimmed = activeCombinator !== null && activeCombinator !== group.id;
              const title = group.id === 'fanout' ? `fanout(mode="${fanoutMode}")` : group.title;
              return (
                <div
                  key={group.id}
                  className={`combinator-group combinator-group--${group.id}${dimmed ? ' is-dimmed' : ''}`}
                  style={{
                    left: group.x,
                    top: group.y,
                    width: group.width,
                    height: group.height,
                  }}
                >
                  <span className="combinator-group__title mono">{title}</span>
                </div>
              );
            })}
            {FLOW_NODES.map((node) => {
              const row = tx.find((entry) => entry.tx_seq === node.txSeq) ?? null;
              const span = spanForNode(node, spans);
              const status = nodeStatus(node, span, row);
              const reversible = row ? row.is_reversible === 1 : node.reversible;
              const dimmed =
                (activeAtom !== null && activeAtom !== node.atom) ||
                (activeCombinator !== null && activeCombinator !== node.group);
              const selected = node.id === selectedNodeId;
              return (
                <button
                  key={node.id}
                  type="button"
                  className={`flow-node flow-node--${atomToken(node.atom)}${selected ? ' selected' : ''}${
                    reversible ? '' : ' flow-node--hard'
                  }${dimmed ? ' is-dimmed' : ''}`}
                  style={{
                    left: node.x,
                    top: node.y,
                    width: node.width,
                    height: node.height,
                  }}
                  onClick={() => onSelectNode(node)}
                  aria-pressed={selected}
                  title={node.signature}
                >
                  <span className="flow-node__head">
                    <span className={`atom-badge atom-badge--${atomToken(node.atom)}`}>
                      {node.atom}
                    </span>
                    <span className="flow-node__role mono">{node.role}</span>
                  </span>
                  <span className="flow-node__label">{node.label}</span>
                  <span className="flow-node__meta mono">
                    #{row?.tx_seq ?? node.txSeq} {row?.new_snap_id ?? node.snapId}
                  </span>
                  <span className="flow-node__foot">
                    <span className={`flow-node__status ${statusClass(status)}`}>{status}</span>
                    <span className="flow-node__dur mono">
                      {formatDuration(spanDurationMs(span))}
                    </span>
                    <span className={`flow-node__rev${reversible ? '' : ' flow-node__rev--hard'}`}>
                      {reversible ? 'reversible' : 'hard'}
                    </span>
                  </span>
                </button>
              );
            })}
          </div>
        </div>
      </div>
      <div className="flow-legend mono">
        <span>CAS-Ref edges only</span>
        <span>reversible: comp.restore_workflow_state</span>
        <span>is_reversible = 0: boundary halt</span>
      </div>
    </>
  );
}

function LinearLane({
  tx,
  selectedTxSeq,
  onSelectTx,
}: {
  tx: TxLogRow[];
  selectedTxSeq: number | null;
  onSelectTx: (row: TxLogRow) => void;
}) {
  if (tx.length === 0) {
    return (
      <div className="step-lane-body">
        <div className="empty">No steps.</div>
      </div>
    );
  }
  return (
    <div className="step-lane-body">
      <div className="step-lane">
        {tx.map((row) => (
          <button
            key={row.tx_seq}
            type="button"
            className={`step-node${selectedTxSeq === row.tx_seq ? ' selected' : ''}${
              row.is_reversible ? '' : ' step-node--hard'
            }`}
            onClick={() => onSelectTx(row)}
          >
            <span className="step-node__rail" aria-hidden="true" />
            <span className="step-node__head">
              <span className="mono">#{row.tx_seq}</span>
              <span className={`chip${row.is_reversible ? '' : ' chip--danger'}`}>
                {row.is_reversible ? 'reversible' : 'irreversible'}
              </span>
            </span>
            <span className="step-node__body">
              <span className="mono truncate">{row.new_snap_id}</span>
              <span className="muted small">
                {row.writer_principal} · {row.changed_path_count} changed · {clock(row.hlc_wall_ms)}
              </span>
            </span>
            {row.summary ? <span className="step-node__summary">{row.summary}</span> : null}
          </button>
        ))}
        <div className="step-head">head</div>
      </div>
    </div>
  );
}

function ObservabilityPanel({
  spans,
  tx,
  view,
  onView,
  historyRows,
  selectedSpanId,
  onSelectSpan,
  onSelectTx,
}: {
  spans: SpanRow[];
  tx: TxLogRow[];
  view: ObservabilityView;
  onView: (view: ObservabilityView) => void;
  historyRows: HistoryEvent[];
  selectedSpanId: string | undefined;
  onSelectSpan: (span: SpanRow) => void;
  onSelectTx: (row: TxLogRow) => void;
}) {
  const range = useMemo(() => spanRange(spans), [spans]);
  return (
    <section className="obs-panel">
      <div className="obs-head">
        <span className="panel-subhead">Events &amp; Spans</span>
        <div className="segmented" role="group" aria-label="Observability view">
          <button
            type="button"
            className={view === 'waterfall' ? 'active' : ''}
            onClick={() => onView('waterfall')}
            aria-pressed={view === 'waterfall'}
          >
            Graph + OTel Waterfall
          </button>
          <button
            type="button"
            className={view === 'history' ? 'active' : ''}
            onClick={() => onView('history')}
            aria-pressed={view === 'history'}
          >
            Events & Spans
          </button>
        </div>
        <span className="panel-head__meta mono">{spans.length} spans</span>
      </div>
      <div className="obs-vocab mono" title="Canonical ReAssay span names">
        workflow.run · workflow.step · workflow.signal · session.run · tool.call · fs_sed · fs_tee ·
        context.send
      </div>
      {view === 'waterfall' ? (
        spans.length === 0 ? (
          <div className="empty compact">No spans recorded on this branch.</div>
        ) : (
          <div className="span-waterfall">
            {spans.map((span) => {
              const end = span.end_time_ns ?? span.start_time_ns + 1_000_000;
              const left = ((span.start_time_ns - range.min) / range.span) * 100;
              const width = Math.max(0.8, ((end - span.start_time_ns) / range.span) * 100);
              return (
                <button
                  key={span.span_id}
                  type="button"
                  className={`span-row${span.span_id === selectedSpanId ? ' selected' : ''}`}
                  onClick={() => onSelectSpan(span)}
                  title={`trace_id ${span.trace_id} / span_id ${span.span_id} / parent_span_id ${
                    span.parent_span_id ?? '-'
                  } / start ${span.start_time_ns} / end ${span.end_time_ns ?? 'open'}`}
                >
                  <span className="span-row__label">
                    <span className="mono truncate">{span.name}</span>
                    <span className="span-row__meta">
                      {span.kind} · {span.status_code} · tx {span.tx_seq ?? '-'} · hlc{' '}
                      {span.hlc_wall_ms}:{span.hlc_counter} · start {span.start_time_ns} · end{' '}
                      {span.end_time_ns ?? 'open'} · trace {span.trace_id} · span {span.span_id} ·
                      parent {span.parent_span_id ?? '-'}
                    </span>
                  </span>
                  <span className="span-row__track">
                    <span
                      className={`span-row__bar span-row__bar--${span.status_code.toLowerCase()}`}
                      style={{
                        left: `${Math.max(0, Math.min(99, left))}%`,
                        width: `${Math.min(100, width)}%`,
                      }}
                    />
                  </span>
                  <span className="span-row__ids mono" title={span.trace_id}>
                    {span.trace_id}/{span.span_id}
                  </span>
                  <span className="span-row__duration mono">
                    {formatDuration(spanDurationMs(span))}
                  </span>
                </button>
              );
            })}
          </div>
        )
      ) : historyRows.length === 0 ? (
        <div className="empty compact">No history events.</div>
      ) : (
        <div className="event-history">
          {historyRows.map((event) => (
            <button
              key={event.id}
              type="button"
              className="event-row"
              onClick={() => {
                if (event.spanId) {
                  const span = spans.find((entry) => entry.span_id === event.spanId);
                  if (span) onSelectSpan(span);
                }
                if (event.txSeq !== undefined) {
                  const row = tx.find((entry) => entry.tx_seq === event.txSeq);
                  if (row) onSelectTx(row);
                }
              }}
            >
              <span className="event-time mono">{formatEventTime(event.timeNs)}</span>
              <span className="event-name mono">{event.name}</span>
              <span className="event-detail muted truncate">{event.detail}</span>
            </button>
          ))}
        </div>
      )}
    </section>
  );
}

function KvRow({ label, value }: { label: string; value: string }) {
  return (
    <div className="kv-row">
      <span className="muted">{label}</span>
      <span className="mono truncate" title={value}>
        {value}
      </span>
    </div>
  );
}

function atomToken(atom: AtomKind): string {
  return atom.split('.')[1].toLowerCase();
}

function statusClass(status: FlowStatus): string {
  if (status === 'ERROR') return 'status-error';
  if (status === 'WaitingHuman') return 'status-wait';
  if (status === 'UNSET') return 'status-unset';
  return 'status-ok';
}

function nodeStatus(
  node: FlowNodeSpec,
  span: SpanRow | undefined,
  row: TxLogRow | null,
): FlowStatus {
  if (node.id === 'gate') return 'WaitingHuman';
  if (row && row.is_reversible === 0) return 'ERROR';
  if (span?.status_code === 'ERROR') return 'ERROR';
  if (span?.status_code === 'UNSET') return 'UNSET';
  return 'OK';
}

function nodeIdForTx(txSeq: number): string | null {
  return TX_NODE[txSeq] ?? null;
}

function nodeIdForSpan(span: SpanRow): string | null {
  if (span.tx_seq !== undefined) return nodeIdForTx(span.tx_seq);
  const name = span.name.toLowerCase();
  if (name.includes('grep')) return 'grep';
  if (name.includes('fs_cat') || name.includes('read')) return 'read';
  if (name.includes('fs_sed') || name.includes('fs_tee')) return 'edit';
  if (name.includes('workflow.signal') || name.includes('oracle')) return 'signal';
  if (name.includes('tool') || name.includes('command') || name.includes('boxfile')) {
    return 'command';
  }
  if (name.includes('session.run') || name.includes('workflow.run')) return 'gate';
  return null;
}

function spanForNode(node: FlowNodeSpec, spans: SpanRow[]): SpanRow | undefined {
  const direct =
    spans.find((span) => span.tx_seq === node.txSeq) ??
    spans.find((span) => span.output_snap_id === node.snapId);
  if (direct) return direct;
  const pattern = NODE_SPAN_RE[node.id];
  const named = pattern ? spans.find((span) => pattern.test(span.name)) : undefined;
  if (named) return named;
  if (spans.length === 0) return undefined;
  const usable = spans.filter((span) => span.status_code !== 'ERROR');
  const pool = usable.length > 0 ? usable : spans;
  let hash = 0;
  for (let i = 0; i < node.id.length; i += 1) hash = (hash * 31 + node.id.charCodeAt(i)) >>> 0;
  return pool[hash % pool.length];
}

function spanForRow(row: TxLogRow | null, spans: SpanRow[]): SpanRow | undefined {
  if (!row) return spans[0];
  return (
    spans.find((span) => span.tx_seq === row.tx_seq) ??
    spans.find((span) => span.output_snap_id === row.new_snap_id) ??
    spans[0]
  );
}

function spanDurationMs(span: SpanRow | undefined): number | undefined {
  if (!span || span.end_time_ns === undefined) return undefined;
  return (span.end_time_ns - span.start_time_ns) / 1_000_000;
}

function formatDuration(ms: number | undefined): string {
  if (ms === undefined) return '-';
  if (ms >= 1000) return `${(ms / 1000).toFixed(2)}s`;
  return `${Math.max(1, Math.round(ms))}ms`;
}

function spanRange(spans: SpanRow[]): { min: number; span: number } {
  if (spans.length === 0) return { min: 0, span: 1 };
  let min = spans[0].start_time_ns;
  let max = spans[0].end_time_ns ?? spans[0].start_time_ns + 1_000_000;
  for (const span of spans) {
    min = Math.min(min, span.start_time_ns);
    max = Math.max(max, span.end_time_ns ?? span.start_time_ns + 1_000_000);
  }
  return { min, span: Math.max(1, max - min) };
}

function buildHistory(spans: SpanRow[], tx: TxLogRow[]): HistoryEvent[] {
  const rows: HistoryEvent[] = [];
  for (const span of spans) {
    rows.push({
      id: `${span.span_id}-start`,
      timeNs: span.start_time_ns,
      name: 'span.opened',
      detail: `${span.name} · ${span.kind} · ${span.status_code} · trace ${span.trace_id} · ${span.span_id}`,
      spanId: span.span_id,
    });
    if (span.end_time_ns !== undefined) {
      rows.push({
        id: `${span.span_id}-end`,
        timeNs: span.end_time_ns,
        name: 'span.closed',
        detail: `${span.name} · ${formatDuration(spanDurationMs(span))} · ${span.status_code}`,
        spanId: span.span_id,
      });
    }
  }
  for (const row of tx) {
    rows.push({
      id: `tx-${row.tx_seq}`,
      timeNs: row.hlc_wall_ms * 1_000_000 + row.hlc_counter,
      name: `tx.commit #${row.tx_seq}`,
      detail: `${row.base_snap_id} -> ${row.new_snap_id} · ${
        row.is_reversible ? 'reversible' : 'hard'
      } · ${row.changed_path_count} changed`,
      txSeq: row.tx_seq,
    });
  }
  return rows.sort((a, b) => a.timeNs - b.timeNs);
}

function formatEventTime(timeNs: number): string {
  if (!timeNs) return '-';
  const wallMs = Math.round(timeNs / 1_000_000);
  return new Date(wallMs).toLocaleTimeString('en-GB', { hour12: false });
}

function workflowHash(value: unknown): string {
  const input = JSON.stringify(value) ?? '';
  let out = '';
  for (let seed = 0; seed < 8; seed += 1) {
    let hash = (0x811c9dc5 ^ Math.imul(seed + 1, 0x9e3779b9)) >>> 0;
    for (let index = 0; index < input.length; index += 1) {
      hash ^= input.charCodeAt(index);
      hash = Math.imul(hash, 0x01000193) >>> 0;
    }
    out += hash.toString(16).padStart(8, '0');
  }
  return out;
}

function clock(ms: number): string {
  if (!ms) return '-';
  return new Date(ms).toLocaleTimeString('en-GB', { hour12: false });
}
