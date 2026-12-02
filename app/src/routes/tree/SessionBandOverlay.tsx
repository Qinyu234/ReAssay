import type { SessionBandGeom } from './sessionBands';

export function SessionBandOverlay({
  visible,
  bands,
}: {
  visible: boolean;
  bands: SessionBandGeom[];
}) {
  if (!visible) return null;
  const sessions = [...new Set(bands.map((band) => band.session_id))];
  return (
    <div className="session-band-overlay" role="status">
      <div className="session-band-overlay__title">Session bands</div>
      {sessions.length === 0 ? (
        <p className="session-band-overlay__body muted">
          No turn spans in this HLC window. Bands come from top-level trace spans on each session
          lane.
        </p>
      ) : (
        <ul className="session-band-overlay__list mono">
          {sessions.map((id) => (
            <li key={id}>{id}</li>
          ))}
        </ul>
      )}
    </div>
  );
}
