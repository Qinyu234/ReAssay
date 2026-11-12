# ADR-0036 Assay scrub：按 Monitor instruction seq 游标

状态：accepted

## 背景

ROADMAP P1；三脸 IA（`d5f4cf9`）中 Assay 的 checkpoint/steps 游标仍有效。现行真相＝Kernel append-only `Monitor`（0025/0030），不是 Go 时代快照链。PenguinHarness Trace scrub 同族「按记录恢复」——只借形状（见 [`../research/penguin-harness.md`](../research/penguin-harness.md)）。

## 决定

1. **游标单位**＝`instruction` 的 `seq`（可含并列列出的 event/denial，但世界重建只吃 instruction forward）。  
2. **只读 API**（`reassay-model ui`）：  
   - `GET /api/log` → 记录条（seq/kind/摘要）  
   - `GET /api/world?through=<seq>` → 重建世界的路径列表（`reconstruct_world_through`）  
3. **Assay 面**：◀▶ / 点选 seq 刷新世界摘要；不写历史、不另起 Trace 产品。  
4. **非目标**：两臂 live scrub（可后接 trial）；Go 模板原样执行；通用 log 平台。

## 后果

- 落点：`crates/reassay-model/src/ui.rs` · `web/faces/assay.html` · `web/static/app.js`。  
- 升级：差异表 / 两臂对照另开切片。
