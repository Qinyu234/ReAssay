import { useEffect, useState } from 'react';
import { useGateway } from '../state/gateway';
import type { TreeEntryItem } from '../gateway/client';

export function FileTree({
  wpId,
  snapId,
  selected,
  onSelect,
}: {
  wpId: string;
  snapId: string;
  selected: string;
  onSelect: (path: string) => void;
}) {
  if (!wpId || !snapId) return <div className="empty">No snapshot.</div>;
  return (
    <div>
      <DirChildren wpId={wpId} snapId={snapId} dir="" selected={selected} onSelect={onSelect} />
    </div>
  );
}

function DirChildren({
  wpId,
  snapId,
  dir,
  selected,
  onSelect,
}: {
  wpId: string;
  snapId: string;
  dir: string;
  selected: string;
  onSelect: (path: string) => void;
}) {
  const gateway = useGateway();
  const [items, setItems] = useState<TreeEntryItem[]>([]);
  const [loaded, setLoaded] = useState(false);

  useEffect(() => {
    let cancelled = false;
    gateway['tree.list']({ wp_id: wpId, base_snap_id: snapId, dir_path: dir, limit: 200 })
      .then((page) => {
        if (cancelled) return;
        setItems(page.items);
        setLoaded(true);
      })
      .catch(() => {
        if (!cancelled) setLoaded(true);
      });
    return () => {
      cancelled = true;
    };
  }, [gateway, wpId, snapId, dir]);

  if (!loaded) return <div className="empty">Loading...</div>;
  if (items.length === 0) return <div className="empty">Empty.</div>;

  return (
    <>
      {items.map((item) =>
        item.kind === 'dir' ? (
          <DirNode
            key={item.path}
            item={item}
            wpId={wpId}
            snapId={snapId}
            selected={selected}
            onSelect={onSelect}
          />
        ) : (
          <button
            key={item.path}
            type="button"
            className={`list-item${selected === item.path ? ' active' : ''}`}
            onClick={() => onSelect(item.path)}
            title={item.path}
          >
            {item.name}
          </button>
        ),
      )}
    </>
  );
}

function DirNode({
  item,
  wpId,
  snapId,
  selected,
  onSelect,
}: {
  item: TreeEntryItem;
  wpId: string;
  snapId: string;
  selected: string;
  onSelect: (path: string) => void;
}) {
  const [open, setOpen] = useState(false);
  return (
    <div className="tree-children">
      <button
        type="button"
        className="list-item"
        aria-expanded={open}
        onClick={() => setOpen((v) => !v)}
      >
        {open ? '▾' : '▸'} {item.name}
      </button>
      {open ? (
        <DirChildren
          wpId={wpId}
          snapId={snapId}
          dir={item.path}
          selected={selected}
          onSelect={onSelect}
        />
      ) : null}
    </div>
  );
}
