import { el } from "../dom.js";

// 桩：brief 视图还没做。骨架留出三栏，data-panel 供检查器量宽度；
// 中栏只放「未接线」，不放假数据。
export function mount(root, ctx) {
  root.textContent = "";
  root.append(
    el("aside", { class: "pane left", "data-panel": "left" }),
    el(
      "section",
      {
        class: "pane center stub-center",
        "data-panel": "center",
        "data-unwired": "需要 brief 视图实现",
        title: "需要 brief 视图实现",
      },
      el("span", { class: "stub-word" }, "未接线"),
    ),
    el("aside", { class: "pane right", "data-panel": "right" }),
  );
  void ctx;
  return {
    update(_event) {},
    destroy() {},
  };
}
