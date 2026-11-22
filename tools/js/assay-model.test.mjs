// assay 模型的单元测试：不碰 DOM、不碰网络，只用 node --test。
//
//   node --test tools/js/
//
// 这些是 assay 里真正会错的地方：图的边有没有出处、时间线排序、影响面的方向。
// 渲染对不对仍然是浏览器的事（V1–V13），这里不假装能验。

import test from "node:test";
import assert from "node:assert/strict";

import {
  buildGraph,
  layout,
  mergeTimeline,
  impactOf,
  pathsOf,
  shortKind,
  matchesCall,
} from "../../go/web/views/assay-model.js";

const record = (seq, call, pairs, extra = {}) => ({
  seq,
  call: call || "",
  cmd: `cmd-${seq}`,
  kind: "",
  at: `2026-11-21T21:0${seq}:00+08:00`,
  pairs,
  ...extra,
});

const pair = (kind, path, extra = {}) => ({
  forward: { kind, path, ...extra },
  inverse: { kind: "fs.redirect", path },
});

test("pathsOf 同时收 forward 与 inverse 的路径", () => {
  const rec = {
    pairs: [
      pair("fs.mv", "a.txt", { dst: "b.txt" }),
      { forward: { kind: "fs.rm", path: "c.txt" }, inverse: { kind: "fs.rm_undo", path: "c.txt" } },
    ],
  };
  assert.deepEqual(pathsOf(rec), ["a.txt", "b.txt", "c.txt"]);
});

test("buildGraph：会话→工具→记录→路径，边全都有出处", () => {
  const events = [
    { seq: 1, type: "message", role: "assistant", tool_calls: [{ id: "call_a", name: "write", arguments: "{}" }] },
    { seq: 2, type: "message", role: "assistant", tool_calls: [{ id: "call_b", name: "bash", arguments: "{}" }] },
  ];
  const records = [record(7, "call_a", [pair("fs.splice", "src/a.go")])];
  const graph = buildGraph({ session: { id: "s1", title: "t" }, events, records });

  const ids = graph.nodes.map((node) => node.id);
  assert.ok(ids.includes("session:s1"));
  assert.ok(ids.includes("tool:call_a"));
  assert.ok(ids.includes("tool:call_b"));
  assert.ok(ids.includes("seq:7"));
  assert.ok(ids.includes("path:src/a.go"));
  // 没有 call 的记录才需要 external 节点；这里所有记录都对上了。
  assert.ok(!ids.includes("external"));

  // tool_a → seq:7 一条；call_b 没有记录，所以 unmatched 里只有它。
  assert.deepEqual(graph.stats.unmatched, ["call_b"]);
  assert.equal(graph.stats.records, 1);
  assert.equal(graph.stats.paths, 1);

  const edge = graph.edges.find((item) => item.from === "tool:call_a" && item.to === "seq:7");
  assert.ok(edge, "工具到记录必须有边");
  assert.equal(edge.label, "写下");
});

test("buildGraph：没有 call 的记录挂到 external，不会凭空消失", () => {
  const records = [record(3, "", [pair("fs.splice", "a.txt")])];
  const graph = buildGraph({ session: { id: "s1", title: "t" }, events: [], records });
  assert.ok(graph.nodes.some((node) => node.id === "external"));
  assert.ok(graph.edges.some((edge) => edge.from === "external" && edge.to === "seq:3"));
});

test("buildGraph：同一路径的多个动作在边上计成 ×N", () => {
  const records = [
    record(1, "", [
      pair("fs.splice", "a.txt"),
      { forward: { kind: "fs.splice", path: "a.txt" }, inverse: { kind: "fs.splice_restore", path: "a.txt" } },
    ]),
  ];
  const graph = buildGraph({ session: { id: "s1", title: "t" }, events: [], records });
  const edge = graph.edges.find((item) => item.from === "seq:1" && item.to === "path:a.txt");
  assert.equal(edge.count, 2);
});

test("layout 是纯函数，且四列从左到右", () => {
  const graph = buildGraph({
    session: { id: "s1", title: "t" },
    events: [{ seq: 1, role: "assistant", tool_calls: [{ id: "c1", name: "write" }] }],
    records: [record(1, "c1", [pair("fs.splice", "a.txt")])],
  });
  const once = layout(graph, 900);
  const twice = layout(graph, 900);
  assert.deepEqual(
    once.nodes.map((node) => [node.id, node.x, node.y]),
    twice.nodes.map((node) => [node.id, node.x, node.y]),
  );
  const session = once.nodes.find((node) => node.kind === "session");
  const path = once.nodes.find((node) => node.kind === "path");
  assert.ok(session.x < path.x);
  assert.ok(once.height > 0);
  assert.ok(once.edges.every((edge) => edge.d.startsWith("M")));

  // 每条边从源节点右边缘到目标节点左边缘；端点不能悬空。
  const byId = new Map(once.nodes.map((node) => [node.id, node]));
  for (const edge of once.edges) {
    const from = byId.get(edge.from);
    const to = byId.get(edge.to);
    assert.ok(from && to, `边 ${edge.from}→${edge.to} 的端点必须是已放置节点`);
    assert.equal(edge.x1, from.x + from.w);
    assert.equal(edge.y1, from.y + from.h / 2);
    assert.equal(edge.x2, to.x);
    assert.equal(edge.y2, to.y + to.h / 2);
  }
});

test("layout：密度只改行高，列宽与列位不变", () => {
  const graph = buildGraph({
    session: { id: "s1", title: "t" },
    events: [{ seq: 1, role: "assistant", tool_calls: [{ id: "c1", name: "write" }] }],
    records: [record(1, "c1", [pair("fs.splice", "a.txt")])],
  });
  const comfortable = layout(graph, 900, { rowHeight: 26 });
  const compact = layout(graph, 900, { rowHeight: 20 });
  const c = comfortable.nodes.find((node) => node.id === "session:s1");
  const k = compact.nodes.find((node) => node.id === "session:s1");
  assert.equal(c.x, k.x);
  assert.equal(c.w, k.w);
  assert.equal(c.h, 42);
  assert.equal(k.h, 36);
  assert.ok(comfortable.height > compact.height);
});

test("layout：截断的列给出列级 overflow，节点上不再重复挂", () => {
  const records = Array.from({ length: 14 }, (_, index) =>
    record(index + 1, "", [pair("fs.splice", `file-${index + 1}.txt`)]),
  );
  const graph = buildGraph({ session: { id: "s1", title: "t" }, events: [], records });
  const placed = layout(graph, 900);
  const keptRecords = placed.nodes.filter((node) => node.kind === "record");
  assert.equal(keptRecords.length, 12);
  const recordColumn = placed.columns.find((column) => column.column === 2);
  assert.equal(recordColumn.count, 14);
  assert.equal(recordColumn.kept, 12);
  assert.equal(recordColumn.overflow, 2);
  assert.ok(placed.edges.every((edge) => edge.from && edge.to));
});

test("layout：源或目标未放置的边不画", () => {
  const graph = {
    nodes: [{ id: "a", kind: "session", column: 0, label: "a" }],
    edges: [{ from: "a", to: "missing", label: "派发", count: 1 }],
  };
  const placed = layout(graph, 900);
  assert.deepEqual(placed.edges, []);
});

test("mergeTimeline 按时间排，并保留两类来源", () => {
  const events = [
    { seq: 1, role: "user", time: 300, content: "你好" },
    { seq: 2, role: "tool", time: 500, content: "ok", tool_call_id: "c1" },
  ];
  const records = [record(1, "c1", [pair("fs.splice", "a.txt")])];
  const rows = mergeTimeline({ events, records });
  assert.deepEqual(
    rows.map((row) => row.kind),
    ["event", "event", "record"],
  );
  assert.equal(rows[2].source, "actual");
  assert.equal(rows[0].source, "user");
});

test("impactOf：记录的之后/之前都只算碰同一批路径的", () => {
  const records = [
    record(1, "", [pair("fs.splice", "a.txt")]),
    record(2, "", [pair("fs.splice", "b.txt")]),
    record(3, "", [pair("fs.splice", "a.txt")]),
  ];
  const impact = impactOf({ kind: "record", seq: 1 }, { records });
  assert.deepEqual(impact.paths, ["a.txt"]);
  assert.deepEqual(impact.later.map((item) => item.seq), [3]);
  assert.deepEqual(impact.earlier.map((item) => item.seq), []);
});

test("impactOf：路径的影响面是触及它的全部记录", () => {
  const records = [
    record(1, "", [pair("fs.splice", "a.txt")]),
    record(2, "", [pair("fs.splice", "b.txt")]),
    record(3, "", [pair("fs.splice", "a.txt")]),
  ];
  const impact = impactOf({ kind: "path", id: "a.txt" }, { records });
  assert.deepEqual(impact.later.map((item) => item.seq), [1, 3]);
});

test("matchesCall 只认严格相等（不做前缀或大小写匹配）", () => {
  assert.equal(matchesCall({ call: "c1" }, "c1"), true);
  assert.equal(matchesCall({ call: "c1" }, "c10"), false);
  assert.equal(matchesCall({ call: "" }, ""), false);
});

test("shortKind 把指令压成一个词", () => {
  assert.equal(shortKind(record(1, "", [pair("fs.splice", "a")])), "改");
  assert.equal(shortKind(record(2, "", [pair("fs.rm", "a")])), "删");
  assert.equal(shortKind(record(3, "", [pair("fs.mv", "a")])), "移");
  assert.equal(shortKind(record(4, "", [pair("fs.redirect", "a")])), "写");
  assert.equal(shortKind({ seq: 5, kind: "undo", pairs: [] }), "撤销");
});
