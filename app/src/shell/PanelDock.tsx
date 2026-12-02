/**
 * Generic dockview host used by every route.
 *
 * Each route declares a static panel set (id, title, component, serializable
 * params). Panel *content* reads route state from React context, so the
 * serialized layout stays JSON-safe — which is what makes layout persistence
 * across reloads work.
 *
 * Default arrangement reproduces the VS Code workbench shape:
 *   left column  = first `left` panel, then subsequent ones stacked BELOW it
 *   center       = the `center` panel (the reading surface)
 *   right column = `right` panels stacked
 *   bottom       = `bottom` panels stacked in one row group
 *
 * Stacking (rather than tabbing) matters: the mount tree and the SCM list are
 * both permanently useful, and hiding one behind the other wastes the column.
 */

import {
  DockviewReact,
  type DockviewApi,
  type DockviewReadyEvent,
  type IDockviewPanelProps,
} from 'dockview';
import { useEffect, useRef, type ReactNode } from 'react';

export interface PanelSpec {
  id: string;
  title: string;
  component: string;
  params?: Record<string, unknown>;
  group?: 'left' | 'center' | 'right' | 'bottom';
  initialWidth?: number;
  initialHeight?: number;
}

export interface PanelDockProps {
  layoutKey: string;
  panels: PanelSpec[];
  components: Record<string, React.FunctionComponent<IDockviewPanelProps>>;
  onApi?: (api: DockviewApi) => void;
  toolbar?: ReactNode;
}

const DEFAULT_RIGHT_WIDTH = 420;

export function PanelDock({ layoutKey, panels, components, onApi, toolbar }: PanelDockProps) {
  const savedRef = useRef<string | null>(null);

  useEffect(() => {
    savedRef.current = localStorage.getItem(layoutKey);
  }, [layoutKey]);

  const handleReady = (event: DockviewReadyEvent) => {
    const api = event.api;

    let restored = false;
    if (savedRef.current) {
      try {
        api.fromJSON(JSON.parse(savedRef.current));
        restored = true;
      } catch {
        localStorage.removeItem(layoutKey);
      }
    }

    if (!restored) {
      buildWorkbenchLayout(api, panels);
    } else {
      // A restored layout may predate a panel the route now requires.
      for (const spec of panels) {
        if (!api.getPanel(spec.id)) {
          api.addPanel({
            id: spec.id,
            component: spec.component,
            title: spec.title,
            params: spec.params,
            position: api.panels.length
              ? { referencePanel: api.panels[0].id, direction: 'within' }
              : undefined,
          });
        }
      }
    }

    api.onDidLayoutChange(() => {
      try {
        localStorage.setItem(layoutKey, JSON.stringify(api.toJSON()));
      } catch {
        // Private mode or quota: persistence is a convenience, not a contract.
      }
    });

    onApi?.(api);
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', minHeight: 0 }}>
      {toolbar}
      <div className="dockview-theme-reassay" style={{ flex: 1, minHeight: 0 }}>
        <DockviewReact
          components={components}
          onReady={handleReady}
          watermarkComponent={DockWatermark}
        />
      </div>
    </div>
  );
}

/**
 * Lay out the workbench: centre first (it owns the space), then left column,
 * right column and bottom row relative to it.
 */
function buildWorkbenchLayout(api: DockviewApi, panels: PanelSpec[]) {
  const center = panels.find((panel) => panel.group === 'center') ?? panels[0];
  if (!center) return;

  api.addPanel({
    id: center.id,
    component: center.component,
    title: center.title,
    params: center.params,
  });

  // Left column: first panel splits off, the rest stack beneath it.
  const left = panels.filter((panel) => panel.group === 'left');
  let leftAnchor: string | null = null;
  for (const [index, spec] of left.entries()) {
    api.addPanel({
      id: spec.id,
      component: spec.component,
      title: spec.title,
      params: spec.params,
      position:
        index === 0
          ? { referencePanel: center.id, direction: 'left' }
          : { referencePanel: leftAnchor!, direction: 'below' },
      initialWidth: spec.initialWidth ?? 280,
    });
    leftAnchor = spec.id;
  }

  // Bottom row: first splits below, the rest join it as tabs.
  const bottom = panels.filter((panel) => panel.group === 'bottom');
  let bottomAnchor: string | null = null;
  for (const [index, spec] of bottom.entries()) {
    api.addPanel({
      id: spec.id,
      component: spec.component,
      title: spec.title,
      params: spec.params,
      position:
        index === 0
          ? { referencePanel: center.id, direction: 'below' }
          : { referencePanel: bottomAnchor!, direction: 'within' },
      initialHeight: spec.initialHeight ?? 108,
    });
    bottomAnchor = spec.id;
  }

  // Right column: first splits right, the rest stack beneath it.
  const right = panels.filter((panel) => panel.group === 'right');
  let rightAnchor: string | null = null;
  for (const [index, spec] of right.entries()) {
    api.addPanel({
      id: spec.id,
      component: spec.component,
      title: spec.title,
      params: spec.params,
      position:
        index === 0
          ? { referencePanel: center.id, direction: 'right' }
          : { referencePanel: rightAnchor!, direction: 'below' },
      initialWidth: spec.initialWidth ?? DEFAULT_RIGHT_WIDTH,
    });
    rightAnchor = spec.id;
  }
}

function DockWatermark() {
  return (
    <div className="empty-state">
      <div>
        Press <span className="chip">⌘K</span> to open something.
      </div>
    </div>
  );
}
