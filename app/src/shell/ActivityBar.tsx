/**
 * Activity bar — VS Code workbench shape, Zed restraint (`frontend.md` §3).
 *
 * Exactly the five rail entries the spec names, and the `Workflow / Experiment`
 * group routes to honest placeholder panels (`frontend.md` §9 out-of-scope). No
 * sixth entry is invented; anything else the product grows later arrives as a
 * dockview panel, not a rail item.
 */

import { NavLink } from 'react-router-dom';
import { useApprovals } from '../state/queries';

interface RailItem {
  to: string;
  icon: string;
  label: string;
  hint: string;
}

const RAIL: RailItem[] = [
  {
    to: '/w/files',
    icon: 'codicon-files',
    label: 'Workspace',
    hint: 'Workspace — files, changes, timeline',
  },
  {
    to: '/s',
    icon: 'codicon-comment-discussion',
    label: 'Sessions',
    hint: 'Sessions — model first-person flow',
  },
  {
    to: '/tree',
    icon: 'codicon-type-hierarchy-sub',
    label: 'Time Tree',
    hint: 'Global Time Tree — history as lanes',
  },
  {
    to: '/approvals',
    icon: 'codicon-shield',
    label: 'Approvals',
    hint: 'Approvals — the human gate',
  },
];

const PLACEHOLDER: RailItem[] = [
  {
    to: '/workflow',
    icon: 'codicon-run-all',
    label: 'Workflow',
    hint: 'Workflow — placeholder panel (out of scope v1)',
  },
  {
    to: '/experiment',
    icon: 'codicon-beaker',
    label: 'Experiment',
    hint: 'Experiment — placeholder panel (out of scope v1)',
  },
];

export function ActivityBar({ onOpenPalette }: { onOpenPalette: () => void }) {
  const approvals = useApprovals('pending');
  const pendingCount = approvals.data?.items.length ?? 0;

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
          <span className={`codicon ${item.icon}`} aria-hidden />
          {item.label === 'Approvals' && pendingCount > 0 ? (
            <span className="activity-bar__badge" aria-label={`${pendingCount} pending`}>
              {pendingCount}
            </span>
          ) : null}
        </NavLink>
      ))}

      <div className="activity-bar__spacer" />

      {PLACEHOLDER.map((item) => (
        <NavLink
          key={item.to}
          to={item.to}
          className={({ isActive }) =>
            [
              'activity-bar__item',
              'activity-bar__item--placeholder',
              isActive ? 'activity-bar__item--active' : '',
            ].join(' ')
          }
          title={item.hint}
          aria-label={`${item.label} (placeholder)`}
        >
          <span className={`codicon ${item.icon}`} aria-hidden />
        </NavLink>
      ))}

      <NavLink
        to="/settings"
        className={({ isActive }) =>
          'activity-bar__item' + (isActive ? ' activity-bar__item--active' : '')
        }
        title="Settings — meta_* admin"
        aria-label="Settings"
      >
        <span className="codicon codicon-settings-gear" aria-hidden />
      </NavLink>

      <button
        className="activity-bar__item"
        onClick={onOpenPalette}
        title="Command palette (⌘K)"
        aria-label="Command palette"
      >
        <span className="codicon codicon-search" aria-hidden />
      </button>
    </nav>
  );
}
