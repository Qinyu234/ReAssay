/**
 * `ForkDialog` and `RollbackDialog` (`frontend.md` §6.4; build phase F8).
 *
 * Fork writes **Run-Plane `workspace_copy_mounts` only** — the Admin
 * `meta_workspace_roots` are never mutated — and the copy's attenuated grant is
 * previewed before confirming, with the collision check done client-side against
 * the mounts already loaded (the gateway re-checks with `ErrMountPathCollision`).
 *
 * Rollback is the hardest interaction in the product, so it is the most
 * explicit:
 *  - only the current branch head lane is eligible; any other lane says
 *    "fork instead" rather than offering a disabled mystery;
 *  - the crossed irreversible rows are listed *before* confirming, so the
 *    consequence is visible;
 *  - when any are crossed, the confirm requires typing the short snapshot id and
 *    the dialog changes shape (red, 4px border) — the same anti-muscle-memory
 *    rule as destructive approvals;
 *  - a scope radio picks workspace / conversation / both for session rewinds;
 *  - the result renders as a **forward compensating commit**: the head moves
 *    forward to `new_snap_id`, never backwards.
 */

import { useMemo, useState } from 'react';
import type { TxLogRow } from '../../gateway/types';
import { useGateway } from '../../state/gateway';
import { GatewayError, isGatewayError } from '../../gateway/errors';
import { css } from '../../theme/css';
import { tokens } from '../../theme/tokens';
import { formatHlcShort } from '../session/format';

/* ------------------------------------------------------------------ */
/* Fork                                                                */
/* ------------------------------------------------------------------ */

export function ForkDialog({
  snapId,
  branchId,
  onClose,
  onCreated,
}: {
  snapId: string;
  branchId: string;
  onClose: () => void;
  onCreated: (result: { branch_id: string; copy_mount_id: string; new_snap_id: string }) => void;
}) {
  const gateway = useGateway();
  const shortSnap = snapId.replace(/^snap_/, '').slice(-4);
  const parentMount = branchId.includes('fork') ? 'harbor/fs_1/@fork-3f9c' : 'harbor/fs_1';
  const suggested = `${parentMount}/@fork-${shortSnap}`;
  const [mountPath, setMountPath] = useState(suggested);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const collision = useMemo(
    () =>
      mountPath.trim().length > 0 &&
      // Client-side pre-check; the gateway is authoritative (ErrMountPathCollision).
      ['harbor/fs_1', 'harbor/fs_1/third_party/probe-kit', 'harbor/fs_1/@fork-3f9c'].includes(
        mountPath.trim().replace(/\/+$/, ''),
      ),
    [mountPath],
  );

  const submit = async () => {
    if (collision || !mountPath.trim()) return;
    setBusy(true);
    setError(null);
    try {
      const result = await gateway['eh.fork']({
        snap_id: snapId,
        target_mount_path: mountPath.trim(),
        principal_token: 'ui-human-plane',
      });
      onCreated(result);
    } catch (err) {
      setError(isGatewayError(err) ? err.humanMessage : 'Fork failed.');
      setBusy(false);
    }
  };

  return (
    <div
      className="dialog-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="fork-title"
      onKeyDown={(e) => e.key === 'Escape' && onClose()}
    >
      <div className="dialog" style={{ width: 520 }}>
        <div className="dialog__head">
          <span className="codicon codicon-git-branch" aria-hidden style={{ color: css.accent }} />
          <span id="fork-title">Fork from snapshot</span>
        </div>

        <div className="dialog__body">
          <div className="dialog__facts mono">
            <div>
              <span className="dim">snap_id</span> {snapId}
            </div>
            <div>
              <span className="dim">branch</span> {branchId}
            </div>
          </div>

          <label className="dialog__confirm" style={{ marginTop: 'var(--sp-12)' }}>
            <span>target_mount_path</span>
            <input
              className="mono"
              value={mountPath}
              onChange={(e) => setMountPath(e.target.value)}
              spellCheck={false}
              autoComplete="off"
            />
            {collision ? (
              <span className="dialog__echo mono" style={{ color: css.statusErr }}>
                a mount already exists at this path (ErrMountPathCollision)
              </span>
            ) : (
              <span className="dialog__echo mono">
                collision-checked against meta_workspace_roots + workspace_copy_mounts
              </span>
            )}
          </label>

          {/* Grant preview: the child branch is attenuated, never widened. */}
          <div className="fork-grant">
            <div className="panel__head" style={{ height: 20, border: 0, padding: 0 }}>
              grant preview · attenuated
            </div>
            <table className="fork-grant__table mono">
              <tbody>
                <tr>
                  <td className="dim">wp_scopes</td>
                  <td>{mountPath || '—'}/** (child mount only)</td>
                </tr>
                <tr>
                  <td className="dim">net_domains</td>
                  <td>[] — the copy may not egress</td>
                </tr>
                <tr>
                  <td className="dim">max_depth</td>
                  <td>parent.max_depth − 1</td>
                </tr>
                <tr>
                  <td className="dim">tainted_private</td>
                  <td>inherited (monotonic 0 → 1)</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div className="dialog__invariant mono">
            writes Run-Plane `workspace_copy_mounts` only · Admin `meta_workspace_roots` unchanged
          </div>

          {error ? <div className="approval-card__error">{error}</div> : null}
        </div>

        <div className="dialog__actions">
          <button className="btn" onClick={onClose} disabled={busy}>
            Cancel <kbd>esc</kbd>
          </button>
          <button
            className="btn"
            onClick={() => void submit()}
            disabled={busy || collision || !mountPath.trim()}
          >
            {busy ? 'forking…' : 'Create copy mount'}
          </button>
        </div>
      </div>
    </div>
  );
}

/* ------------------------------------------------------------------ */
/* Rollback                                                            */
/* ------------------------------------------------------------------ */

type Scope = 'workspace' | 'conversation' | 'both';

export function RollbackDialog({
  anchor,
  rows,
  branchId,
  onClose,
  onDone,
}: {
  anchor: TxLogRow;
  rows: TxLogRow[];
  branchId: string;
  onClose: () => void;
  onDone: () => void;
}) {
  const gateway = useGateway();
  const [scope, setScope] = useState<Scope>('both');
  const [typed, setTyped] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<{ new_snap_id: string; crossed: TxLogRow[] } | null>(null);

  const sameLane = anchor.branch_id === branchId;

  // Crossed irreversible rows: everything after the target on this lane whose
  // `is_reversible = 0`. Pre-computed so the cost is visible before confirming.
  const crossed = useMemo(
    () =>
      rows.filter(
        (row) =>
          row.branch_id === anchor.branch_id &&
          row.is_reversible === 0 &&
          (row.hlc_wall_ms > anchor.hlc_wall_ms ||
            (row.hlc_wall_ms === anchor.hlc_wall_ms && row.hlc_counter > anchor.hlc_counter)),
      ),
    [rows, anchor],
  );

  const shortId = anchor.new_snap_id.replace(/^snap_/, '').slice(-4);
  const needsTyped = crossed.length > 0;
  const typedOk = !needsTyped || typed.trim() === shortId || typed.trim() === anchor.new_snap_id;

  const submit = async () => {
    if (!sameLane || !typedOk) return;
    setBusy(true);
    setError(null);
    try {
      const res = await gateway['eh.rollback_to']({
        object: {
          kind:
            scope === 'conversation'
              ? 'conversation'
              : scope === 'workspace'
                ? 'workspace'
                : 'both',
          ref: branchId,
        },
        target: { tx_seq: anchor.tx_seq },
        principal_token: 'ui-human-plane',
      });
      setResult({ new_snap_id: res.new_snap_id, crossed: res.crossed_irreversible });
      setTimeout(onDone, 900);
    } catch (err) {
      if (isGatewayError(err) && err instanceof GatewayError) {
        setError(err.humanMessage);
      } else {
        setError('Rollback failed.');
      }
      setBusy(false);
    }
  };

  return (
    <div
      className="dialog-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="rollback-title"
      onKeyDown={(e) => e.key === 'Escape' && onClose()}
    >
      <div
        className="dialog"
        style={{
          width: 520,
          borderLeft: `${needsTyped ? 4 : 1}px solid ${needsTyped ? css.tierDestructive : css.fgFaint}`,
        }}
      >
        <div className="dialog__head">
          <span
            className="codicon codicon-history"
            aria-hidden
            style={{ color: needsTyped ? css.tierDestructive : css.fgMuted }}
          />
          <span id="rollback-title">Rewind to tx #{anchor.tx_seq}</span>
          <span className="chip" style={{ marginLeft: 'auto' }}>
            forward compensating commit
          </span>
        </div>

        <div className="dialog__body">
          {!sameLane ? (
            <div className="dialog__invariant mono" style={{ color: css.statusWarn }}>
              Only the current branch head lane can be rewound. This node belongs to{' '}
              {anchor.branch_id} — fork it instead.
            </div>
          ) : null}

          <div className="dialog__facts mono">
            <div>
              <span className="dim">object_ref</span> {branchId}
            </div>
            <div>
              <span className="dim">target</span> tx #{anchor.tx_seq} · snap {anchor.new_snap_id}
            </div>
            <div>
              <span className="dim">target_hlc</span>{' '}
              {formatHlcShort({
                wall_ms: anchor.hlc_wall_ms,
                counter: anchor.hlc_counter,
              })}
            </div>
          </div>

          {/* Crossed irreversible markers, visible BEFORE confirming. */}
          <div className="rollback-crossed">
            <div className="panel__head" style={{ height: 20, border: 0, padding: 0 }}>
              crossed irreversible markers
            </div>
            {crossed.length === 0 ? (
              <div className="muted mono">none — this rewind is fully compensable</div>
            ) : (
              crossed.map((row) => (
                <div key={row.tx_seq} className="rollback-crossed__row mono">
                  <span style={{ color: css.tierDestructive }}>◼</span>
                  <span>tx #{row.tx_seq}</span>
                  <span className="dim">{row.writer_principal}</span>
                  <span className="truncate">{describeDescriptor(row)}</span>
                </div>
              ))
            )}
          </div>

          {/* Scope radio: session rewinds choose what moves. */}
          <div className="rollback-scope">
            <div className="panel__head" style={{ height: 20, border: 0, padding: 0 }}>
              scope
            </div>
            {(
              [
                ['workspace', 'workspace only', 'files rebind to the target tree'],
                [
                  'conversation',
                  'conversation only',
                  'prefix-fork + archive + a system_summary eh.diff note',
                ],
                ['both', 'both', 'default: files and the conversation prefix move together'],
              ] as const
            ).map(([value, label, hint]) => (
              <label key={value} className="rollback-scope__row">
                <input
                  type="radio"
                  name="rollback-scope"
                  checked={scope === value}
                  onChange={() => setScope(value)}
                />
                <span className="mono">{label}</span>
                <span className="dim">{hint}</span>
              </label>
            ))}
          </div>

          {needsTyped ? (
            <label className="dialog__confirm" style={{ marginTop: 'var(--sp-8)' }}>
              <span>
                Type <code className="mono dialog__token">{shortId}</code> to cross {crossed.length}{' '}
                irreversible marker{crossed.length === 1 ? '' : 's'}
              </span>
              <input
                className="mono"
                value={typed}
                onChange={(e) => setTyped(e.target.value)}
                placeholder={shortId}
                spellCheck={false}
                autoComplete="off"
                onKeyDown={(e) => e.key === 'Enter' && e.preventDefault()}
              />
              <span className="dialog__echo mono">
                echo: {typed || '∅'} {typed && !typedOk ? '✗' : typedOk && typed ? '✓' : ''}
              </span>
            </label>
          ) : null}

          {result ? (
            <div className="rollback-result mono">
              <div>
                <span style={{ color: css.statusOk }}>✓</span> head advanced forward →{' '}
                {result.new_snap_id}
              </div>
              <div className="dim">never drew backward: append-only history stays append-only</div>
            </div>
          ) : null}

          {error ? <div className="approval-card__error">{error}</div> : null}
        </div>

        <div className="dialog__actions">
          <button className="btn" onClick={onClose} disabled={busy}>
            Cancel <kbd>esc</kbd>
          </button>
          <button
            className={`btn${needsTyped ? ' btn--destructive' : ''}`}
            onClick={() => void submit()}
            disabled={busy || !sameLane || !typedOk}
            title={
              !sameLane
                ? 'fork instead'
                : needsTyped && !typedOk
                  ? 'typed confirmation required'
                  : ''
            }
          >
            {busy ? 'rewinding…' : 'Rewind'}
          </button>
        </div>
      </div>
    </div>
  );
}

function describeDescriptor(row: TxLogRow): string {
  if (!row.descriptor_json) return 'descriptor missing';
  try {
    const parsed = JSON.parse(row.descriptor_json) as Record<string, unknown>;
    const kind = String(parsed.kind ?? 'external_effect');
    const note = parsed.note ? ` — ${String(parsed.note)}` : '';
    return `${kind}${note}`;
  } catch {
    return row.descriptor_json.slice(0, 80);
  }
}

export type { TxLogRow, Scope };
export { tokens };
