// TS／现代界面甜点：页面模型 → 渲染串（node 直接跑，免打包）。
const page = {
  brand: "ReAssay",
  headline: "Edit",
  cta: "Open",
};
function render(p) {
  return `<main><h1>${p.brand}</h1><p>${p.headline}</p><button>${p.cta}</button></main>`;
}
process.stdout.write(render(page) + "\n");
