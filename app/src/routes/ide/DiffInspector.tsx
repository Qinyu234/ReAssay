import type { ChangedPath } from '../../gateway/types';

export function DiffInspector({
  changed,
  selectedPath,
  onSelect,
}: {
  changed: ChangedPath[];
  selectedPath: string;
  onSelect: (path: string) => void;
}) {
  const selected = changed.find((entry) => entry.path === selectedPath);

  return (
    <aside className="panel diff-inspector" aria-label="Diff inspector">
      <div className="panel-head">
        <span>Diff / Inspector</span>
        <span className="panel-head__meta mono">{changed.length}</span>
      </div>
      {changed.length === 0 ? (
        <div className="panel-body">
          <div className="empty">No changes vs parent snapshot.</div>
        </div>
      ) : (
        <>
          <div className="diff-filebar">
            <span className="mono truncate" title={selectedPath || selected?.path}>
              {selectedPath || selected?.path || '-'}
            </span>
            {selected ? (
              <span className={`chip kind-${selected.kind}`}>{selected.kind}</span>
            ) : (
              <span className="chip">unchanged</span>
            )}
          </div>
          {changed.length > 1 ? (
            <label className="diff-select-wrap">
              <span className="muted">Changed file</span>
              <select
                className="select diff-select"
                value={selected?.path ?? ''}
                onChange={(event) => onSelect(event.target.value)}
                aria-label="Select changed file"
              >
                {!selected ? <option value="">Select a changed file</option> : null}
                {changed.map((entry) => (
                  <option key={entry.path} value={entry.path}>
                    {entry.path}
                  </option>
                ))}
              </select>
            </label>
          ) : null}
          <div className="panel-body diff-body">
            {!selected ? (
              <div className="empty">
                The selected path is unchanged at this snapshot. Pick a changed file above.
              </div>
            ) : selected.hunks && selected.hunks.length > 0 ? (
              selected.hunks.map((hunk, hunkIndex) => (
                <div className="diff-hunk" key={hunkIndex}>
                  <div className="diff-hunk__head mono">
                    @@ -{hunk.old_start},{hunk.old_lines} +{hunk.new_start},{hunk.new_lines} @@
                  </div>
                  {hunk.lines.map((line, lineIndex) => {
                    const marker = line.charAt(0);
                    const kind = marker === '+' ? 'add' : marker === '-' ? 'remove' : 'context';
                    return (
                      <div key={lineIndex} className={`diff-line diff-line--${kind} mono`}>
                        {line.length ? line : ' '}
                      </div>
                    );
                  })}
                </div>
              ))
            ) : (
              <div className="empty">
                Line hunks are omitted for this changeset. The changed-path list is still
                authoritative.
              </div>
            )}
          </div>
          <div className="diff-foot mono">
            Changes vs parent snapshot. Read-only until you fork from the scrubber.
          </div>
        </>
      )}
    </aside>
  );
}
