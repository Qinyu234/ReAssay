// 前端框架的核心：vnode → 渲染 → 按 key 做 diff → 把 patch 真的应用回旧树。
// 这是 JS 的主场：浏览器里跑的渲染引擎；换到服务端语言，这套东西基本没人写。
// 应用顺序照着真实框架来：先改文本，再删（倒序），最后插（正序）——否则下标会串。
const h = (tag, key, ...children) => ({ tag, key, children });
const text = (value) => ({ text: value });

function render(node) {
  if (node.text !== undefined) return node.text;
  const key = node.key ? ` key=${node.key}` : "";
  return `<${node.tag}${key}>${node.children.map(render).join("")}</${node.tag}>`;
}

function diff(prev, next, path, patches) {
  if (prev.text !== undefined || next.text !== undefined) {
    if (prev.text !== next.text) {
      patches.push({ op: "text", path, value: next.text ?? "" });
    }
    return;
  }
  if (prev.tag !== next.tag || prev.key !== next.key) {
    patches.push({ op: "replace", path, value: next });
    return;
  }
  reconcile(prev.children, next.children, path, patches);
}

function reconcile(prev, next, path, patches) {
  const index = new Map();
  prev.forEach((child, slot) => index.set(child.key ?? `#${slot}`, slot));

  const keep = [];
  next.forEach((child, slot) => {
    const id = child.key ?? `#${slot}`;
    if (index.has(id)) {
      keep.push(index.get(id));
      diff(prev[index.get(id)], child, `${path}/${slot}`, patches);
    } else {
      patches.push({ op: "insert", path, slot, value: child });
    }
  });

  const alive = new Set(keep);
  prev.forEach((child, slot) => {
    if (!alive.has(slot)) patches.push({ op: "remove", path, slot });
  });
}

function plan(patches) {
  const rank = { text: 0, replace: 0, remove: 1, insert: 2 };
  return [...patches].sort((left, right) => {
    if (rank[left.op] !== rank[right.op]) return rank[left.op] - rank[right.op];
    if (left.op === "remove") return right.slot - left.slot;
    return left.path.localeCompare(right.path) || left.slot - right.slot;
  });
}

function apply(tree, patches) {
  const resolve = (path) => {
    let node = tree;
    for (const part of path.split("/").filter(Boolean)) {
      node = node.children[Number(part)];
    }
    return node;
  };
  for (const patch of patches) {
    if (patch.op === "text" || patch.op === "replace") {
      // 路径指向元素本身：落到父节点的对应槽位上改。
      const parts = patch.path.split("/").filter(Boolean);
      const parent = resolve("/" + parts.slice(0, -1).join("/"));
      const slot = Number(parts[parts.length - 1]);
      if (patch.op === "text") parent.children[slot].text = patch.value;
      else parent.children[slot] = patch.value;
    } else {
      // 路径指向容器：`slot` 是容器内的目标位置。
      const container = resolve(patch.path);
      if (patch.op === "insert") container.children.splice(patch.slot, 0, patch.value);
      else container.children.splice(patch.slot, 1);
    }
  }
  return tree;
}

const before = h("main", null, h("h1", null, text("ReAssay")), h("ul", null, h("li", "a", text("A")), h("li", "b", text("B"))));
const after = h("main", null, h("h1", null, text("ReAssay v2")), h("ul", null, h("li", "a", text("A2")), h("li", "c", text("C"))));

const patches = [];
diff(before, after, "", patches);
const ordered = plan(patches);

console.log(`render=${render(before)}`);
for (const patch of ordered) {
  const detail =
    patch.op === "text"
      ? `"${patch.value}"`
      : patch.op === "remove"
        ? `slot=${patch.slot}`
        : render(patch.value);
  console.log(`patch=${patch.op} ${patch.path} ${detail}`);
}
console.log(`patched=${render(apply(before, ordered))}`);
