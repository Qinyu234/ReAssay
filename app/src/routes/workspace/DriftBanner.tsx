import { useCursorStore, formatHlc } from '../../state/stores';
import { useDriftStore } from '../../state/drift';
import { css } from '../../theme/css';

export function DriftBanner() {
  const wpId = useCursorStore((s) => s.wp_id);
  const banner = useDriftStore((s) => s.banner);
  const dismiss = useDriftStore((s) => s.dismiss);
  if (!banner || banner.wp_id !== wpId) return null;

  return (
    <div className="drift-banner" role="status">
      <span className="codicon codicon-info" aria-hidden style={{ color: css.statusWarn }} />
      <span>
        drift detected — reconciled at hlc <span className="mono">{formatHlc(banner.hlc)}</span>
      </span>
      <button
        type="button"
        className="btn btn--sm btn--ghost drift-banner__dismiss"
        onClick={dismiss}
      >
        dismiss
      </button>
    </div>
  );
}
