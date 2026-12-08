import { useEffect, useState } from 'react';
import { useCursor } from '../state/cursor';
import { useGateway } from '../state/gateway';
import type { BranchRow, TxLogRow } from '../gateway/types';

export function TreeRoute() {
  const gateway = useGateway();
  const wp = useCursor((s) => s.wp_id);
  const branch = useCursor((s) => s.branch_id);
  const pin = useCursor((s) => s.pin);
  const [branches, setBranches] = useState<BranchRow[]>([]);
  const [tx, setTx] = useState<TxLogRow[]>([]);

  useEffect(() => {
    if (!wp) return;
    let cancelled = false;
    void (async () => {
      try {
        const [br, page] = await Promise.all([
          gateway['branch.list']({ wp_id: wp }),
          gateway['history.query']({ wp_id: wp, branch_id: branch, limit: 200 }),
        ]);
        if (cancelled) return;
        setBranches(br.branches);
        setTx(page.items);
      } catch {
        if (!cancelled) {
          setBranches([]);
          setTx([]);
        }
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [gateway, wp, branch]);

  return (
    <section className="surface">
      <div className="toolbar">
        <strong>Time Tree</strong>
        <span className="muted">{branches.length} branches</span>
        <span className="muted">{tx.length} snapshots</span>
      </div>
      <div className="surface-3col">
        <aside className="panel">
          <div className="panel-head">Branches</div>
          <div className="panel-body">
            {branches.map((b) => (
              <div className="kv-row" key={b.branch_id}>
                <span className="mono">{b.branch_id}</span>
                <span className="muted mono">{b.head_snap_id}</span>
              </div>
            ))}
          </div>
        </aside>
        <main className="center-stage">
          <div className="panel-head">Snapshot timeline</div>
          <div className="panel-body">
            {tx.map((row) => (
              <button
                key={row.tx_seq}
                type="button"
                className="lane-row"
                style={{
                  width: '100%',
                  textAlign: 'left',
                  background: 'none',
                  border: 'none',
                  borderBottom: '1px solid var(--border-subtle)',
                }}
                onClick={() =>
                  pin(row.new_snap_id, { wall_ms: row.hlc_wall_ms, counter: row.hlc_counter })
                }
              >
                <span className="mono">
                  #{row.tx_seq} {row.new_snap_id}
                </span>
                <span className="muted">{row.writer_principal}</span>
                <span className={row.is_reversible ? 'kind-added' : 'kind-removed'}>
                  {row.is_reversible ? 'reversible' : 'irreversible'}
                </span>
              </button>
            ))}
            {tx.length === 0 ? <div className="empty">No snapshots.</div> : null}
          </div>
        </main>
        <aside className="panel">
          <div className="panel-head">Legend</div>
          <div className="panel-body muted" style={{ fontSize: 12 }}>
            <p>reversible snapshot</p>
            <p>irreversible boundary</p>
            <p>Click a snapshot to pin time.</p>
          </div>
        </aside>
      </div>
    </section>
  );
}
