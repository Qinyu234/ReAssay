import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useCursor } from '../state/cursor';
import { useGateway } from '../state/gateway';

interface PaletteCommand {
  id: string;
  label: string;
  hint: string;
  run: () => void;
}

export function CommandPalette({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const navigate = useNavigate();
  const gateway = useGateway();
  const follow = useCursor((s) => s.follow);
  const [query, setQuery] = useState('');
  const [active, setActive] = useState(0);
  const inputRef = useRef<HTMLInputElement | null>(null);

  const commands = useMemo<PaletteCommand[]>(() => {
    const go = (to: string) => () => {
      navigate(to);
      onOpenChange(false);
    };
    return [
      { id: 'ide', label: 'Open IDE / Read', hint: '/w/files', run: go('/w/files') },
      { id: 'agent', label: 'Open Agent / Session', hint: '/s/s_01', run: go('/s/s_01') },
      { id: 'workflow', label: 'Open Workflow', hint: '/workflow', run: go('/workflow') },
      { id: 'experiment', label: 'Open Experiment', hint: '/experiment', run: go('/experiment') },
      { id: 'tree', label: 'Open Time Tree', hint: '/tree', run: go('/tree') },
      { id: 'approvals', label: 'Open Approvals', hint: '/approvals', run: go('/approvals') },
      {
        id: 'follow-head',
        label: 'Follow current branch head',
        hint: 'view cursor',
        run: () => {
          onOpenChange(false);
          const state = useCursor.getState();
          if (state.branch_id) {
            follow(state.branch_id, state.snap_id, state.hlc);
            return;
          }
          void gateway.defaultContext().then((ctx) => {
            follow(ctx.branch_id, ctx.snap_id, ctx.hlc);
          });
        },
      },
    ];
  }, [follow, gateway, navigate, onOpenChange]);

  const filtered = useMemo(() => {
    const needle = query.trim().toLowerCase();
    if (!needle) return commands;
    return commands.filter((command) =>
      `${command.label} ${command.hint}`.toLowerCase().includes(needle),
    );
  }, [commands, query]);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if ((event.ctrlKey || event.metaKey) && (event.key === 'k' || event.key === 'p')) {
        event.preventDefault();
        onOpenChange(!open);
        return;
      }
      if (event.key === 'Escape' && open) {
        event.preventDefault();
        onOpenChange(false);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [onOpenChange, open]);

  useEffect(() => {
    if (!open) return;
    setQuery('');
    setActive(0);
    const id = window.setTimeout(() => inputRef.current?.focus(), 0);
    return () => window.clearTimeout(id);
  }, [open]);

  const runActive = useCallback(() => {
    const command = filtered[active] ?? filtered[0];
    command?.run();
  }, [active, filtered]);

  if (!open) return null;

  return (
    <div
      className="palette-backdrop"
      role="presentation"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onOpenChange(false);
      }}
    >
      <div className="palette" role="dialog" aria-modal="true" aria-label="Command palette">
        <div className="palette__head">
          <span className="palette__glyph" aria-hidden="true">
            {'>'}
          </span>
          <input
            ref={inputRef}
            className="palette__input"
            value={query}
            placeholder="Jump to a surface or follow head"
            aria-label="Command palette query"
            onChange={(event) => {
              setQuery(event.target.value);
              setActive(0);
            }}
            onKeyDown={(event) => {
              if (event.key === 'ArrowDown') {
                event.preventDefault();
                setActive((value) => (filtered.length ? (value + 1) % filtered.length : 0));
              } else if (event.key === 'ArrowUp') {
                event.preventDefault();
                setActive((value) =>
                  filtered.length ? (value - 1 + filtered.length) % filtered.length : 0,
                );
              } else if (event.key === 'Enter') {
                event.preventDefault();
                runActive();
              }
            }}
          />
          <kbd className="palette__kbd">esc</kbd>
        </div>
        <div className="palette__list" role="listbox" aria-label="Commands">
          {filtered.length === 0 ? (
            <div className="palette__empty">No matching command.</div>
          ) : (
            filtered.map((command, index) => (
              <button
                key={command.id}
                type="button"
                role="option"
                aria-selected={index === active}
                className={`palette__row${index === active ? ' active' : ''}`}
                onMouseEnter={() => setActive(index)}
                onClick={command.run}
              >
                <span>{command.label}</span>
                <span className="palette__hint mono">{command.hint}</span>
              </button>
            ))
          )}
        </div>
        <div className="palette__foot mono">
          <span>Ctrl/Cmd+K</span>
          <span className="dim">command palette</span>
          <span style={{ marginLeft: 'auto' }}>overlay only · no extra surface</span>
        </div>
      </div>
    </div>
  );
}
