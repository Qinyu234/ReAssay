/**
 * Activity bar — VS Code workbench shape, Zed restraint (`frontend.md` §3).
 *
 * Five primary entries + disabled Workflow/Experiment (out of scope). Glyphs
 * are Wuselfaktor abstract map shapes (`RailIcons`), not codicons. Bottom:
 * theme (日月) · settings · palette — familiar IDE chrome corner.
 */

import { useCallback, useEffect, useState } from 'react';
import { NavLink } from 'react-router-dom';
import { useApprovals } from '../state/queries';
import { currentMode, toggleTheme, type ThemeMode } from '../theme/tokens';
import { RailIcon, type RailGlyph } from './RailIcons';

interface RailItem {
  to: string;
  icon: RailGlyph;
  label: string;
  hint: string;
}

const RAIL: RailItem[] = [
  {
    to: '/w/files',
    icon: 'workspace',
    label: 'Workspace',
    hint: 'Workspace — files, changes, timeline',
  },
  {
    to: '/s',
    icon: 'sessions',
    label: 'Sessions',
    hint: 'Sessions — model first-person flow',
  },
  {
    to: '/tree',
    icon: 'tree',
    label: 'History',
    hint: 'History — branches, snapshots, fork & rollback',
  },
  {
    to: '/approvals',
    icon: 'approvals',
    label: 'Approvals',
    hint: 'Approvals — the human gate',
  },
];

const PLACEHOLDER: Array<{ icon: RailGlyph; label: string; hint: string }> = [
  {
    icon: 'workflow',
    label: 'Workflow',
    hint: 'Workflow — coming later (out of scope v1)',
  },
  {
    icon: 'experiment',
    label: 'Experiment',
    hint: 'Experiment — coming later (out of scope v1)',
  },
];

export function ActivityBar({ onOpenPalette }: { onOpenPalette: () => void }) {
  const approvals = useApprovals('pending');
  const pendingCount = approvals.data?.items.length ?? 0;
  const [themeMode, setThemeMode] = useState<ThemeMode>(() => currentMode());

  useEffect(() => {
    const sync = () => setThemeMode(currentMode());
    const obs = new MutationObserver(sync);
    obs.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
    return () => obs.disconnect();
  }, []);

  const onToggleTheme = useCallback(() => {
    setThemeMode(toggleTheme());
  }, []);

  return (
    <nav className="activity-bar" aria-label="Primary">
      {RAIL.map((item) => (
        <NavLink
          key={item.to}
          to={item.to}
          className={({ isActive }) =>
            'activity-bar__item' + (isActive ? ' activity-bar__item--active' : '')
          }
          title={item.hint}
          aria-label={item.label}
        >
          <RailIcon name={item.icon} />
          {item.label === 'Approvals' && pendingCount > 0 ? (
            <span className="activity-bar__badge" aria-label={`${pendingCount} pending`}>
              {pendingCount > 9 ? '9+' : pendingCount}
            </span>
          ) : null}
        </NavLink>
      ))}

      <div className="activity-bar__spacer" />

      {PLACEHOLDER.map((item) => (
        <button
          key={item.label}
          type="button"
          className="activity-bar__item activity-bar__item--placeholder"
          disabled
          title={item.hint}
          aria-label={`${item.label} (unavailable)`}
        >
          <RailIcon name={item.icon} />
        </button>
      ))}

      <button
        type="button"
        className="activity-bar__item activity-bar__item--theme"
        onClick={onToggleTheme}
        title={
          themeMode === 'dark'
            ? 'Switch to light (anti-flash 200ms cross-fade)'
            : 'Switch to dark (asphalt map · anti-flash 200ms)'
        }
        aria-label={`Theme: ${themeMode}. Toggle day/night`}
      >
        <RailIcon name={themeMode === 'dark' ? 'moon' : 'sun'} />
      </button>

      <NavLink
        to="/settings"
        className={({ isActive }) =>
          'activity-bar__item' + (isActive ? ' activity-bar__item--active' : '')
        }
        title="Settings"
        aria-label="Settings"
      >
        <RailIcon name="settings" />
      </NavLink>

      <button
        type="button"
        className="activity-bar__item"
        onClick={onOpenPalette}
        title="Command palette (⌘K)"
        aria-label="Command palette"
      >
        <RailIcon name="palette" />
      </button>
    </nav>
  );
}
