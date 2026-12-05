import { useEffect, useState } from 'react';
import { useCursor } from '../state/cursor';
import { useGateway } from '../state/gateway';
import type { BranchRow, SessionRow, SpanRow } from '../gateway/types';

export function ExperimentRoute() {
  const gateway = useGateway();
  const wp = useCursor((s) => s.wp_id);
  const [sessions, setSessions] = useState<SessionRow[]>([]);
  const [branches, setBranches] = useState<BranchRow[]>([]);
  const [aId, setAId] = useState('');
  const [bId, setBId] = useState('');
  const [spansA, setSpansA] = useState<SpanRow[]>([]);
  const [spansB, setSpansB] = useState<SpanRow[]>([]);

  useEffect(() => {
    if (!wp) return;
    let cancelled = false;
    void (async () => {
      try {
        const [sess, br] = await Promise.all([
          gateway['session.list']({ wp_id: wp, limit: 200 }),
          gateway['branch.list']({ wp_id: wp }),
        ]);
        if (cancelled) return;
        setSessions(sess.items);
        setBranches(br.branches);
        setAId((current) => current || sess.items[0]?.session_id || '');
        setBId(
          (current) => current || sess.items[1]?.session_id || sess.items[0]?.session_id || '',
        );
      } catch {
        return;
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [gateway, wp]);

  useEffect(() => {
    if (!aId) {
      setSpansA([]);
      return;
    }
    let cancelled = false;
    gateway['trace.query']({ session_id: aId, limit: 200 })
      .then((res) => {
        if (!cancelled) setSpansA(res.items);
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [gateway, aId]);

  useEffect(() => {
    if (!bId) {
      setSpansB([]);
      return;
    }
    let cancelled = false;
    gateway['trace.query']({ session_id: bId, limit: 200 })
      .then((res) => {
        if (!cancelled) setSpansB(res.items);
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [gateway, bId]);

  const a = sessions.find((session) => session.session_id === aId) ?? null;
  const b = sessions.find((session) => session.session_id === bId) ?? null;

  return (
    <section className="surface">
      <header className="toolbar surface-head">
        <div className="surface-title">
          <span className="surface-kicker mono">Surface 3</span>
          <strong>Experiment</strong>
        </div>
        <span className="chip">{sessions.length} runs</span>
        <span className="chip">
          {branches.length} {branches.length === 1 ? 'branch' : 'branches'}
        </span>
        <span className="toolbar-spacer" />
        <span className="muted small">A/B config compare · no automatic promote</span>
      </header>
      <div className="surface-3col">
        <aside className="panel panel--nav">
          <div className="panel-head">
            <span>Runs / Experiments</span>
            <span className="panel-head__meta mono">{sessions.length}</span>
          </div>
          <div className="panel-body">
            {sessions.length === 0 ? (
              <div className="empty">No runs.</div>
            ) : (
              <ul className="list step-list">
                {sessions.map((session) => (
                  <li key={session.session_id} className="run-row">
                    <button
                      type="button"
                      className={`list-item run-row__main${session.session_id === aId ? ' active' : ''}`}
                      onClick={() => setAId(session.session_id)}
                      title="Select as A"
                    >
                      <span className="mono truncate">{session.session_id}</span>
                      <span className={`pill ${session.wait_state}`}>{session.wait_state}</span>
                    </button>
                    <button
                      type="button"
                      className={`mini-btn${session.session_id === bId ? ' active' : ''}`}
                      onClick={() => setBId(session.session_id)}
                      title="Select as B"
                      aria-label={`Select ${session.session_id} as B`}
                    >
                      B
                    </button>
                  </li>
                ))}
              </ul>
            )}
            <div className="panel-subhead">Branches</div>
            <ul className="list mount-list">
              {branches.map((entry) => (
                <li
                  key={entry.branch_id}
                  className="muted mono mount-row"
                  title={entry.head_snap_id}
                >
                  {entry.branch_id} -&gt; {entry.head_snap_id}
                </li>
              ))}
            </ul>
          </div>
        </aside>
        <main className="center-stage">
          <div className="panel-head">
            <span>A/B compare</span>
            <span className="panel-head__meta mono">
              {aId || '-'} vs {bId || '-'}
            </span>
          </div>
          <div className="panel-body compare-body">
            {a || b ? (
              <div className="compare-grid">
                <CompareColumn label="A" session={a} spans={spansA} />
                <CompareColumn label="B" session={b} spans={spansB} />
              </div>
            ) : (
              <div className="empty">Select two runs to compare.</div>
            )}
            <div className="notice notice--quiet">
              Comparing configuration and trace shape is read-only. Promoting a winner is an
              explicit approval-gated action, not a scrub or a click on this matrix.
            </div>
          </div>
        </main>
        <aside className="panel panel--inspector">
          <div className="panel-head">
            <span>Run inspector</span>
            <span className="panel-head__meta mono">A</span>
          </div>
          <div className="panel-body">
            {a ? (
              <>
                <KvRow label="session" value={a.session_id} />
                <KvRow label="branch" value={a.branch_id} />
                <KvRow label="state" value={a.wait_state} />
                <KvRow label="provider" value={a.model_spec.provider} />
                <KvRow label="model" value={a.model_spec.model_id} />
                <KvRow label="context" value={a.active_context_id} />
                <KvRow label="private" value={a.tainted_private ? 'yes' : 'no'} />
                <div className="panel-subhead">Trace</div>
                {spansA.length === 0 ? (
                  <div className="empty compact">No spans.</div>
                ) : (
                  spansA.map((span) => (
                    <div className="lane-row" key={span.span_id}>
                      <span className="mono truncate">{span.name}</span>
                      <span className="muted small">{span.kind}</span>
                      <span
                        className={span.status_code === 'ERROR' ? 'kind-removed' : 'kind-added'}
                      >
                        {span.status_code}
                      </span>
                    </div>
                  ))
                )}
              </>
            ) : (
              <div className="empty">No run selected.</div>
            )}
          </div>
        </aside>
      </div>
    </section>
  );
}

function CompareColumn({
  label,
  session,
  spans,
}: {
  label: 'A' | 'B';
  session: SessionRow | null;
  spans: SpanRow[];
}) {
  return (
    <section className="compare-column" aria-label={`Run ${label}`}>
      <div className="compare-column__head">
        <span className="compare-badge">{label}</span>
        <span className="mono truncate">{session?.session_id ?? 'not selected'}</span>
      </div>
      {session ? (
        <div className="compare-rows">
          <KvRow label="branch" value={session.branch_id} />
          <KvRow label="state" value={session.wait_state} />
          <KvRow label="provider" value={session.model_spec.provider} />
          <KvRow label="model" value={session.model_spec.model_id} />
          <KvRow label="private" value={session.tainted_private ? 'yes' : 'no'} />
          <KvRow label="spans" value={String(spans.length)} />
          <KvRow
            label="last span"
            value={spans.length ? (spans[spans.length - 1].name ?? '-') : '-'}
          />
        </div>
      ) : (
        <div className="empty compact">Not selected.</div>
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
