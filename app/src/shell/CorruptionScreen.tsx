/**
 * `CorruptionScreen` — the hard error boundary for §5.1 coherence violations.
 *
 * Shown when a snapshot-pinned cache key returned two different bodies. This is
 * never dismissed inline and never "repaired": an append-only violation means the
 * process cannot trust any projection it holds. The screen states the invariant,
 * shows both bodies, and offers exactly one action — reload, which discards every
 * cache.
 *
 * Styled with the design tokens: full-screen `bg.base`, no illustration, no
 * gradient, `err` colour only on the invariant line.
 */

import { css } from '../theme/css';
import { useCorruptionStore } from '../state/coherence';

export function CorruptionScreen() {
  const report = useCorruptionStore((state) => state.report);
  const acknowledge = useCorruptionStore((state) => state.acknowledge);
  if (!report) return null;

  return (
    <div
      className="corruption-screen"
      role="alertdialog"
      aria-modal="true"
      aria-labelledby="corruption-title"
    >
      <div className="corruption-screen__panel">
        <div className="corruption-screen__head">
          <span className="codicon codicon-error" aria-hidden style={{ color: css.statusErr }} />
          <span id="corruption-title">Snapshot cache returned two different bodies</span>
        </div>

        <p className="corruption-screen__lede">
          A snapshot-pinned read is keyed by immutable identity, so its body can never change.
          Seeing two bodies under one key means <strong>history was rewritten</strong> — an
          append-only violation on the gateway. Every projection this tab holds is now suspect, so
          nothing is being silently repaired.
        </p>

        <div className="corruption-screen__grid mono">
          <div>
            <span className="dim">cache key</span>
            <code>{report.key_label}</code>
          </div>
          <div>
            <span className="dim">first digest</span>
            <code>{report.first_digest.slice(0, 32)}…</code>
          </div>
          <div>
            <span className="dim">observed digest</span>
            <code style={{ color: css.statusErr }}>{report.observed_digest.slice(0, 32)}…</code>
          </div>
          <div>
            <span className="dim">detected</span>
            <code>
              {new Date(report.detected_at).toLocaleTimeString('en-GB', { hour12: false })}
            </code>
          </div>
        </div>

        <div className="corruption-screen__bodies">
          <div>
            <div className="mono dim">first body</div>
            <pre>{report.first_excerpt}</pre>
          </div>
          <div>
            <div className="mono dim">observed body</div>
            <pre style={{ borderColor: css.statusErr }}>{report.observed_excerpt}</pre>
          </div>
        </div>

        <div className="corruption-screen__foot mono">
          invariant: snapshots / tx_log are append-only (schema_and_contracts.md §2) · this is a
          backend defect, not a client cache miss
        </div>

        <div className="corruption-screen__actions">
          <button className="btn" onClick={acknowledge}>
            Reload and discard all caches
          </button>
        </div>
      </div>
    </div>
  );
}
