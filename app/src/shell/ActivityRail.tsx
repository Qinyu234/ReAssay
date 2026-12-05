import { Link, useLocation } from 'react-router-dom';
import { useGatewayMode } from '../state/gateway';

interface RailItem {
  to: string;
  label: string;
  glyph: string;
  title: string;
  match: (pathname: string) => boolean;
}

const PRIMARY: RailItem[] = [
  {
    to: '/w/files',
    label: 'Read',
    glyph: 'R',
    title: 'IDE / Read',
    match: (pathname) => pathname.startsWith('/w/'),
  },
  {
    to: '/s/s_01',
    label: 'Agent',
    glyph: 'A',
    title: 'Agent / Session',
    match: (pathname) => pathname.startsWith('/s/'),
  },
  {
    to: '/workflow',
    label: 'Flow',
    glyph: 'W',
    title: 'Workflow / Experiment',
    match: (pathname) => pathname === '/workflow' || pathname === '/experiment',
  },
];

const SECONDARY: RailItem[] = [
  {
    to: '/tree',
    label: 'Tree',
    glyph: 'T',
    title: 'Time tree',
    match: (pathname) => pathname === '/tree',
  },
  {
    to: '/approvals',
    label: 'Appr',
    glyph: '!',
    title: 'Approvals',
    match: (pathname) => pathname === '/approvals',
  },
];

export function ActivityRail({ onOpenPalette }: { onOpenPalette: () => void }) {
  const mode = useGatewayMode();
  const { pathname } = useLocation();

  return (
    <nav className="rail" aria-label="Primary surfaces">
      <div className="rail-logo" title="ReAssay" aria-hidden="true">
        RA
      </div>
      {PRIMARY.map((item) => (
        <RailLink key={item.to} item={item} active={item.match(pathname)} />
      ))}
      <div className="rail-spacer" />
      <button
        type="button"
        className="rail-btn rail-btn--action"
        title="Command palette (Ctrl/Cmd+K)"
        aria-label="Command palette"
        onClick={onOpenPalette}
      >
        <span className="rail-glyph" aria-hidden="true">
          K
        </span>
        <span className="rail-label">Find</span>
      </button>
      {SECONDARY.map((item) => (
        <RailLink key={item.to} item={item} active={item.match(pathname)} />
      ))}
      <div className="rail-tag mono" title={`gateway ${mode}`}>
        {mode}
      </div>
    </nav>
  );
}

function RailLink({ item, active }: { item: RailItem; active: boolean }) {
  return (
    <Link
      to={item.to}
      title={item.title}
      aria-label={item.title}
      aria-current={active ? 'page' : undefined}
      className={`rail-btn${active ? ' active' : ''}`}
    >
      <span className="rail-glyph" aria-hidden="true">
        {item.glyph}
      </span>
      <span className="rail-label">{item.label}</span>
    </Link>
  );
}
