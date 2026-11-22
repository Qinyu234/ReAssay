// 界面不变量检查器（core/GUI.md §8）。
//
// 只读两样东西：DOM 标记（data-*）与 computed style。不读源码、不改界面。
// ?check=1 时由 app.js 动态 import；?check=1&selftest=1 额外做自我反证。
//
// 结果写进 body 末尾的 #check-report（hidden，不参与布局，不影响任何断言），
// 并给 <html> 设 data-check="pass|fail"。
//
// 约定：任何一条抛出异常都按 FAIL 报，不吞。

const MODES = ["edit", "brief", "assay"];
const PANEL_ORDER = { left: 1, center: 2, right: 3 };
const REPORT_ID = "check-report";
const MODE_SPEC = {
  edit: { left: 280, rightPct: 38 },
  brief: { left: 280, rightPct: 42 },
  assay: { left: 240, rightPct: 40 },
};
const PLACEHOLDER_SOURCES = new Set(["", "none", "unknown", "-"]);
const FOCUSABLE = 'a[href], button, input, select, textarea, [tabindex]:not([tabindex="-1"])';

class CheckFailure extends Error {}

// --- 小工具 ---------------------------------------------------------------

// 不用 requestAnimationFrame：headless Edge 的 --dump-dom 不驱动渲染帧，
// rAF 回调可能永远不执行，检查器会静默卡住。布局读取本身是同步的，
// 切完 hidden 后让出一个任务再读即可；虚拟时间会推进 setTimeout。
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
const nextFrame = () => sleep(30);

function parseFloatPx(value) {
  const n = Number.parseFloat(value);
  return Number.isFinite(n) ? n : 0;
}

function describe(el) {
  if (!el) return "(null)";
  let out = el.tagName ? el.tagName.toLowerCase() : "?";
  if (el.id) out += `#${el.id}`;
  const classes = el.classList ? [...el.classList].slice(0, 2) : [];
  if (classes.length) out += `.${classes.join(".")}`;
  const text = (el.textContent || "").replace(/\s+/g, " ").trim();
  if (text) out += ` "${text.slice(0, 20)}"`;
  return out;
}

// WCAG 相对亮度与对比度。输入 {r,g,b} 0..255。
function srgbChannel(value) {
  const v = value / 255;
  return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
}

function luminance(c) {
  return 0.2126 * srgbChannel(c.r) + 0.7152 * srgbChannel(c.g) + 0.0722 * srgbChannel(c.b);
}

function contrastRatio(a, b) {
  const la = luminance(a);
  const lb = luminance(b);
  const hi = Math.max(la, lb);
  const lo = Math.min(la, lb);
  return (hi + 0.05) / (lo + 0.05);
}

// 支持 rgb()/rgba()/color(srgb …) 与 transparent；认不出的返回 null。
function parseColor(value) {
  if (!value) return null;
  const text = String(value).trim();
  if (text === "transparent") return { r: 0, g: 0, b: 0, a: 0 };

  const rgb = text.match(/^rgba?\(([^)]+)\)$/i);
  if (rgb) {
    const parts = rgb[1].split(/[\s,/]+/).filter(Boolean);
    if (parts.length < 3) return null;
    const [r, g, b] = parts.slice(0, 3).map(Number.parseFloat);
    if (![r, g, b].every(Number.isFinite)) return null;
    let a = parts.length > 3 ? Number.parseFloat(parts[3]) : 1;
    if (!Number.isFinite(a)) a = 1;
    return { r, g, b, a };
  }

  const srgb = text.match(/^color\(srgb\s+([^)]+)\)$/i);
  if (srgb) {
    const parts = srgb[1].split(/[\s/]+/).filter(Boolean);
    if (parts.length < 3) return null;
    const [r, g, b] = parts.slice(0, 3).map((v) => Number.parseFloat(v) * 255);
    if (![r, g, b].every(Number.isFinite)) return null;
    let a = parts.length > 3 ? Number.parseFloat(parts[3]) : 1;
    if (!Number.isFinite(a)) a = 1;
    return { r, g, b, a };
  }

  return null;
}

// top 半透明叠在 bottom 上。
function blend(top, bottom) {
  const a = top.a + bottom.a * (1 - top.a);
  if (a <= 0) return { r: 0, g: 0, b: 0, a: 0 };
  return {
    r: (top.r * top.a + bottom.r * bottom.a * (1 - top.a)) / a,
    g: (top.g * top.a + bottom.g * bottom.a * (1 - top.a)) / a,
    b: (top.b * top.a + bottom.b * bottom.a * (1 - top.a)) / a,
    a,
  };
}

// 元素背后的第一个不透明背景（含元素自身），半透明层按顺序合成。
function resolveBackground(el) {
  const layers = [];
  for (let node = el; node; node = node.parentElement) {
    const color = parseColor(getComputedStyle(node).backgroundColor);
    if (!color || color.a <= 0) continue;
    if (color.a >= 1) {
      let out = color;
      for (let i = layers.length - 1; i >= 0; i -= 1) out = blend(layers[i], out);
      return out;
    }
    layers.push(color);
  }
  return null;
}

// --- 可见性 ---------------------------------------------------------------

function hasBox(el) {
  if (!el || !el.isConnected) return false;
  const rect = el.getBoundingClientRect();
  return rect.width > 0 && rect.height > 0;
}

// 渲染可见：display/visibility/opacity 非隐藏且尺寸 > 0。
// offsetParent 为 null 的固定定位元素仍然算可见。
function isVisible(el) {
  if (!el || !el.isConnected) return false;
  const style = getComputedStyle(el);
  if (style.display === "none" || style.visibility === "hidden") return false;
  if (style.visibility === "collapse") return false;
  if (Number(style.opacity) === 0) return false;
  if (!hasBox(el)) return false;
  if (el.offsetParent === null && style.position !== "fixed") return false;
  return true;
}

// V2 的可见判据按 §8.2 原文：offsetParent !== null 且尺寸 > 0。
function isSlotVisible(el) {
  return Boolean(el) && el.offsetParent !== null && hasBox(el);
}

// --- 模式与栏 -------------------------------------------------------------

// 模式根 = 带 data-mode 的块级元素；顶栏的 data-mode 是按钮，不算。
function findModeRoots() {
  const roots = new Map();
  for (const el of document.querySelectorAll("[data-mode]")) {
    const mode = el.getAttribute("data-mode");
    if (!MODES.includes(mode)) continue;
    if (el.matches("button, a, [role='tab']")) continue;
    if (!roots.has(mode)) roots.set(mode, el);
  }
  return roots;
}

function requireModeRoots() {
  const roots = findModeRoots();
  const missing = MODES.filter((mode) => !roots.has(mode));
  if (missing.length) {
    throw new CheckFailure(
      `缺少 data-mode 根：${missing.join(", ")}（三个模式根都要打 data-mode）`,
    );
  }
  return roots;
}

function saveHidden(roots) {
  return new Map([...roots].map(([mode, el]) => [mode, el.hidden]));
}

function restoreHidden(roots, saved) {
  for (const [mode, el] of roots) el.hidden = saved.has(mode) ? saved.get(mode) : el.hidden;
}

function activateMode(roots, mode) {
  for (const [name, el] of roots) el.hidden = name !== mode;
}

function currentMode(roots) {
  for (const mode of MODES) {
    const el = roots.get(mode);
    if (el && !el.hidden) return mode;
  }
  return null;
}

async function eachMode(fn) {
  const roots = requireModeRoots();
  const saved = saveHidden(roots);
  try {
    for (const mode of MODES) {
      activateMode(roots, mode);
      await nextFrame();
      await fn(mode, roots.get(mode));
    }
  } finally {
    restoreHidden(roots, saved);
    await nextFrame();
  }
}

function panelIn(root, name) {
  if (!root) return null;
  return root.querySelector(`[data-panel="${name}"]`);
}

function panelOfFocusable(el) {
  const panel = el.closest("[data-panel]");
  return panel ? panel.getAttribute("data-panel") : "";
}

function panelRank(name) {
  return PANEL_ORDER[name] || 0;
}

function focusableElements() {
  const list = [];
  for (const el of document.querySelectorAll(FOCUSABLE)) {
    if (el.disabled) continue;
    if (el.getAttribute("tabindex") === "-1") continue;
    if (el.matches("input[type='hidden']")) continue;
    if (!isVisible(el)) continue;
    list.push(el);
  }
  return list;
}

// 在元素作用域内取元素；scope 省略时取整个文档。
function elementsIn(scope, selector) {
  if (!scope) return [...document.querySelectorAll(selector)];
  return [...scope.querySelectorAll(selector)];
}

// --- 自检用的作用域 -------------------------------------------------------

let activeScope = null;

function scopedQuery(selector) {
  return elementsIn(activeScope, selector);
}

// --- V1 三模式底色相同 ----------------------------------------------------

async function checkV1() {
  const samples = {};
  await eachMode(async (mode) => {
    samples[mode] = getComputedStyle(document.body).backgroundColor;
  });
  const unique = new Set(Object.values(samples));
  if (unique.size === 1) return;
  throw new CheckFailure(
    `三模式 body 底色不同：${MODES.map((m) => `${m}=${samples[m]}`).join(" / ")}`,
  );
}

// --- V2 彩色对象 ≤ 2，每槽 ≤ 1 ------------------------------------------

function hasColoredAncestor(el) {
  for (let node = el.parentElement; node; node = node.parentElement) {
    const emphasis = node.getAttribute("data-emphasis");
    if (emphasis === "attention" || emphasis === "critical") return true;
  }
  return false;
}

async function checkV2() {
  // 先抓所有可见的彩色强调对象，不先按 data-focus-slot 过滤：
  // 「忘了写槽」恰恰是最容易犯的错，漏打标记不能变成检查不到的豁免。
  // 只留最外层（祖先已是 attention/critical 的不再重复计数）。
  const colored = scopedQuery("[data-emphasis]").filter((el) => {
    const emphasis = el.getAttribute("data-emphasis");
    if (emphasis !== "attention" && emphasis !== "critical") return false;
    if (!isSlotVisible(el)) return false;
    return !hasColoredAncestor(el);
  });

  const problems = [];
  const bySlot = new Map();
  const missingSlot = [];
  for (const el of colored) {
    const slot = (el.getAttribute("data-focus-slot") || "").trim();
    if (!slot) {
      missingSlot.push(
        `${describe(el)} 是 ${el.getAttribute("data-emphasis")} 但没有 data-focus-slot`,
      );
      continue;
    }
    bySlot.set(slot, (bySlot.get(slot) || 0) + 1);
  }

  if (missingSlot.length) {
    problems.push(`${missingSlot.length} 个彩色对象缺 data-focus-slot：${missingSlot.slice(0, 3).join("、")}`);
  }
  for (const [slot, count] of bySlot) {
    if (count > 1) problems.push(`${slot} 槽有 ${count} 个彩色对象（上限 1）`);
  }
  if (colored.length > 2) problems.push(`彩色对象共 ${colored.length} 个（上限 2）`);
  if (problems.length) throw new CheckFailure(problems.join("；"));
}

// --- V3 无横向滚动 --------------------------------------------------------

async function checkV3() {
  const problems = [];
  const html = document.documentElement;
  if (html.scrollWidth > html.clientWidth + 1) {
    problems.push(
      `documentElement.scrollWidth=${html.scrollWidth} > clientWidth=${html.clientWidth}`,
    );
  }
  // 中栏允许横向滚动（代码行会超宽）；左右栏内部溢出不算「不滚动」。
  for (const side of ["left", "right"]) {
    for (const panel of scopedQuery(`[data-panel="${side}"]`)) {
      if (panel.scrollWidth <= panel.clientWidth + 1) continue;
      const modeRoot = panel.closest("[data-mode]");
      const mode = modeRoot ? modeRoot.getAttribute("data-mode") : "?";
      problems.push(
        `${mode} ${side} 栏内部横向溢出：scrollWidth=${panel.scrollWidth} > clientWidth=${panel.clientWidth}`,
      );
    }
  }
  if (problems.length) {
    throw new CheckFailure(`${problems.slice(0, 3).join("；")}（+1px 容差，中栏跳过）`);
  }
}

// --- V4 栏宽符合模式 ------------------------------------------------------

async function checkV4() {
  const problems = [];
  await eachMode(async (mode, root) => {
    const spec = MODE_SPEC[mode];
    const left = panelIn(root, "left");
    const right = panelIn(root, "right");
    const viewport = window.innerWidth;

    if (!left) {
      problems.push(`${mode} 缺 [data-panel="left"]`);
    } else {
      const width = left.getBoundingClientRect().width;
      if (Math.abs(width - spec.left) > 1) {
        problems.push(`${mode} 左栏 ${width.toFixed(1)}px ≠ ${spec.left}px`);
      }
    }

    if (!right) {
      problems.push(`${mode} 缺 [data-panel="right"]`);
    } else {
      const width = right.getBoundingClientRect().width;
      const pct = (width / viewport) * 100;
      if (Math.abs(pct - spec.rightPct) > 1) {
        problems.push(
          `${mode} 右栏 ${pct.toFixed(2)}% ≠ ${spec.rightPct}%（${width.toFixed(1)}px / ${viewport}px）`,
        );
      }
    }
  });
  if (problems.length) throw new CheckFailure(problems.join("；"));
}

// --- V5 未接线可解释 ------------------------------------------------------

async function checkV5() {
  const missing = scopedQuery("[data-unwired]").filter(
    (el) => !(el.getAttribute("title") || "").trim(),
  );
  if (!missing.length) return;
  throw new CheckFailure(
    `${missing.length} 个 [data-unwired] 没有 title：${missing
      .slice(0, 3)
      .map(describe)
      .join("、")}`,
  );
}

// --- V6 文字对比度 --------------------------------------------------------

const SKIP_TEXT_TAGS = new Set([
  "SCRIPT",
  "STYLE",
  "NOSCRIPT",
  "TEMPLATE",
  "HEAD",
  "META",
  "LINK",
  "TITLE",
  "BASE",
]);

function hasDirectText(el) {
  for (const node of el.childNodes) {
    if (node.nodeType === Node.TEXT_NODE && node.nodeValue.trim()) return true;
  }
  return false;
}

function textContrastFailures(scope) {
  const failures = [];
  let checked = 0;
  const elements = scope
    ? [scope, ...scope.querySelectorAll("*")]
    : [...document.querySelectorAll("*")];
  for (const el of elements) {
    if (!el.tagName || SKIP_TEXT_TAGS.has(el.tagName)) continue;
    if (!hasDirectText(el)) continue;
    if (el.closest("[data-text-disabled]")) continue;
    if (!isVisible(el)) continue;

    const style = getComputedStyle(el);
    const foreground = parseColor(style.color);
    if (!foreground || foreground.a <= 0) continue;
    const background = resolveBackground(el);
    if (!background) continue;

    checked += 1;
    const size = parseFloatPx(style.fontSize);
    const weight =
      style.fontWeight === "bold" ? 700 : Number.parseInt(style.fontWeight, 10) || 400;
    const large = size >= 24 || (size >= 18.66 && weight >= 700);
    const threshold = large ? 3 : 4.5;
    const ratio = contrastRatio(foreground, background);
    if (ratio + 1e-6 < threshold) {
      failures.push({
        el,
        ratio,
        threshold,
        color: style.color,
        background: `rgb(${Math.round(background.r)}, ${Math.round(background.g)}, ${Math.round(background.b)})`,
      });
    }
  }
  return { failures, checked };
}

async function checkV6() {
  const { failures, checked } = textContrastFailures(activeScope);
  if (!failures.length) return;
  const first = failures[0];
  const more = failures.length > 1 ? `（共 ${failures.length} 处）` : "";
  throw new CheckFailure(
    `文字对比不足 ${first.threshold}:1：${describe(first.el)} 为 ${first.ratio.toFixed(
      2,
    )}:1，前景 ${first.color} / 背景 ${first.background}${more}`,
  );
}

// --- V7 无整屏过渡 --------------------------------------------------------

function splitTopLevel(value, separator) {
  const parts = [];
  let depth = 0;
  let current = "";
  for (const ch of value) {
    if (ch === "(") depth += 1;
    if (ch === ")") depth = Math.max(0, depth - 1);
    if (ch === separator && depth === 0) {
      parts.push(current);
      current = "";
    } else {
      current += ch;
    }
  }
  parts.push(current);
  return parts.map((part) => part.trim()).filter(Boolean);
}

function durationMs(token) {
  const match = /^(-?[\d.]+)(ms|s)$/i.exec(token.trim());
  if (!match) return null;
  const value = Number.parseFloat(match[1]);
  if (!Number.isFinite(value)) return null;
  return match[2].toLowerCase() === "s" ? value * 1000 : value;
}

function transitionOffence(label, style) {
  const properties = splitTopLevel(style.transitionProperty || "", ",")
    .map((token) => token.toLowerCase())
    .filter(Boolean);
  const risky = properties.filter(
    (prop) => prop === "all" || prop === "color" || prop === "background" || prop.startsWith("background-"),
  );
  if (!risky.length) return null;
  const durations = splitTopLevel(style.transitionDuration || "0s", ",").map(durationMs);
  if (durations.every((ms) => ms === 0)) return null;
  return `${label} 的 transition-property 含 ${risky.join("/")}，duration=${style.transitionDuration}`;
}

async function checkV7() {
  const problems = new Set();
  const bodyOffence = transitionOffence("body", getComputedStyle(document.body));
  if (bodyOffence) problems.add(bodyOffence);
  for (const panel of scopedQuery("[data-panel]")) {
    const offence = transitionOffence(
      `[data-panel="${panel.getAttribute("data-panel")}"]`,
      getComputedStyle(panel),
    );
    if (offence) problems.add(offence);
  }
  if (problems.size) throw new CheckFailure([...problems].slice(0, 3).join("；"));
}

// --- V8 数字不抖 ----------------------------------------------------------

async function checkV8() {
  const bad = scopedQuery("[data-num]").filter((el) => {
    const value = getComputedStyle(el).fontVariantNumeric || "";
    return !value.toLowerCase().includes("tabular-nums");
  });
  if (!bad.length) return;
  throw new CheckFailure(
    `${bad.length} 个 [data-num] 缺 tabular-nums：${bad.slice(0, 3).map(describe).join("、")}`,
  );
}

// --- V9 Tab 顺序 = 视觉顺序 ----------------------------------------------

async function checkV9() {
  const list = focusableElements();
  const groups = new Map();
  list.forEach((el, index) => {
    const rank = panelRank(panelOfFocusable(el));
    if (!groups.has(rank)) groups.set(rank, []);
    groups.get(rank).push({ el, index });
  });

  for (const [rank, entries] of groups) {
    let previous = null;
    for (const entry of entries) {
      const top = entry.el.offsetTop;
      const left = entry.el.offsetLeft;
      if (
        previous &&
        (top < previous.top || (top === previous.top && left < previous.left))
      ) {
        const panelWord = rank === 0 ? "无面板" : `面板 ${rank}`;
        throw new CheckFailure(
          `Tab 顺序逆序：${panelWord} 中第 ${entry.index + 1} 个可聚焦元素 ${describe(
            entry.el,
          )} 的 offset(${left},${top}) 早于前一个的 offset(${previous.left},${previous.top})`,
        );
      }
      previous = { top, left };
    }
  }
}

// --- V10 焦点可见 ---------------------------------------------------------

function shadowRingWidth(value) {
  if (!value || value === "none") return 0;
  const first = splitTopLevel(value, ",")[0] || "";
  const lengths = [...first.matchAll(/(-?[\d.]+)px/g)].map((m) => Number.parseFloat(m[1]));
  if (lengths.length >= 4) return Math.max(lengths[2], lengths[3]);
  if (lengths.length === 3) return lengths[2];
  return 0;
}

async function checkV10() {
  const list = focusableElements();
  if (!list.length) throw new CheckFailure("页面上没有可见可聚焦元素");
  const target = list[0];
  const previous = document.activeElement;

  try {
    // focusVisible 让 :focus-visible 生效，等价于键盘 Tab 到的焦点。
    try {
      target.focus({ preventScroll: true, focusVisible: true });
    } catch {
      target.focus({ preventScroll: true });
    }
    await nextFrame();
    if (document.activeElement !== target) {
      throw new CheckFailure(`无法聚焦首个可聚焦元素 ${describe(target)}`);
    }

    const style = getComputedStyle(target);
    const outlineWidth = parseFloatPx(style.outlineWidth);
    const usesOutline = style.outlineStyle !== "none" && outlineWidth > 0;
    const ringWidth = usesOutline ? outlineWidth : shadowRingWidth(style.boxShadow);
    if (ringWidth <= 0) {
      throw new CheckFailure(
        `聚焦 ${describe(target)} 后既无 outline 也无 box-shadow（outline=${
          style.outlineStyle
        } ${style.outlineWidth}，box-shadow=${style.boxShadow}）`,
      );
    }

    if (usesOutline) {
      const outline = parseColor(style.outlineColor);
      const background = resolveBackground(target);
      if (!outline || outline.a <= 0 || !background) {
        throw new CheckFailure(
          `聚焦 ${describe(target)} 的 outline 颜色无法解析：${style.outlineColor}`,
        );
      }
      const ratio = contrastRatio(outline, background);
      if (ratio < 3) {
        throw new CheckFailure(
          `聚焦 ${describe(target)} 的 outline ${style.outlineColor} 对背景对比 ${ratio.toFixed(
            2,
          )}:1 < 3:1`,
        );
      }
    }
  } finally {
    if (document.activeElement === target) target.blur();
    if (previous instanceof HTMLElement && previous !== target && previous.isConnected) {
      previous.focus({ preventScroll: true });
    }
  }
}

// --- V11 切模式不丢状态 ---------------------------------------------------

function hashPath() {
  const hash = window.location.hash || "";
  const mark = hash.indexOf("?");
  if (mark < 0) return "";
  return new URLSearchParams(hash.slice(mark + 1)).get("path") || "";
}

function visibleCenterScrollTop() {
  for (const panel of document.querySelectorAll('[data-panel="center"]')) {
    if (panel.offsetParent !== null && hasBox(panel)) return panel.scrollTop;
  }
  return null;
}

function clickMode(mode) {
  for (const button of document.querySelectorAll("button[data-mode], [data-mode][role='tab']")) {
    if (button.getAttribute("data-mode") !== mode) continue;
    if (!isVisible(button)) continue;
    button.click();
    return true;
  }
  return false;
}

async function checkV11() {
  const roots = requireModeRoots();
  const startMode = currentMode(roots) || MODES[0];
  const targetMode = MODES.find((mode) => mode !== startMode);
  if (!targetMode) throw new CheckFailure("至少需要两个模式才能验证切换");

  const before = {
    scrollTop: visibleCenterScrollTop(),
    hash: window.location.hash,
    path: hashPath(),
  };
  if (before.scrollTop === null) throw new CheckFailure('切模式前找不到可见的 [data-panel="center"]');

  const saved = saveHidden(roots);
  let restoreHash = false;
  try {
    if (!clickMode(targetMode)) activateMode(roots, targetMode);
    await nextFrame();
    await nextFrame();

    if (!clickMode(startMode)) activateMode(roots, startMode);
    await nextFrame();
    await nextFrame();

    const after = {
      scrollTop: visibleCenterScrollTop(),
      hash: window.location.hash,
      path: hashPath(),
    };

    const problems = [];
    if (after.scrollTop === null) {
      problems.push("切回后找不到可见的中心面板");
    } else if (Math.abs(after.scrollTop - before.scrollTop) > 0) {
      problems.push(`中栏 scrollTop ${before.scrollTop} → ${after.scrollTop}`);
    }
    if (after.hash !== before.hash) problems.push(`location.hash 「${before.hash}」→「${after.hash}」`);
    if (after.path !== before.path) problems.push(`?path= 「${before.path}」→「${after.path}」`);
    restoreHash = after.hash !== before.hash;
    if (problems.length) throw new CheckFailure(problems.join("；"));
  } finally {
    if (restoreHash) {
      const base = window.location.pathname + window.location.search;
      window.history.replaceState(null, "", base + (before.hash || ""));
    }
    restoreHidden(roots, saved);
  }
}

// --- V12 数字都有出处 -----------------------------------------------------

async function checkV12() {
  const bad = scopedQuery("[data-num]").filter((el) => {
    const source = (el.getAttribute("data-source") || "").trim().toLowerCase();
    return PLACEHOLDER_SOURCES.has(source);
  });
  if (!bad.length) return;
  throw new CheckFailure(
    `${bad.length} 个 [data-num] 没有有效 data-source：${bad
      .slice(0, 3)
      .map(describe)
      .join("、")}`,
  );
}

// --- V13 无框：不许用线把东西框起来 ---------------------------------------

// 边框只允许两种形态：
//   1. 2px 的单边条（Active 灰条 / Critical 红条——它们是强调形状，不是框）；
//   2. 宽 1px、透明度 ≤ 0.15 的柔和分隔。
// 三条边以上可见 ＝ 把内容装进盒子；1px 却用实色 ＝ 硬线。两者都红。
// 分隔优先用 box-shadow 手影（var(--hairline)），那不是边框，不在这里管。
const BORDER_SIDES = ["Top", "Right", "Bottom", "Left"];

function visibleBorders(el) {
  const style = getComputedStyle(el);
  const found = [];
  for (const side of BORDER_SIDES) {
    const width = parseFloatPx(style[`border${side}Width`]);
    if (width <= 0) continue;
    const line = style[`border${side}Style`];
    if (line === "none" || line === "hidden") continue;
    const color = parseColor(style[`border${side}Color`]);
    if (!color || color.a <= 0) continue;
    found.push({ side, width, alpha: color.a });
  }
  return found;
}

async function checkV13() {
  const frames = [];
  const hard = [];
  for (const el of scopedQuery("*")) {
    if (!isVisible(el)) continue;
    const sides = visibleBorders(el);
    if (sides.length >= 3) {
      frames.push(describe(el));
      continue;
    }
    for (const side of sides) {
      if (side.width < 2 && side.alpha > 0.15) {
        hard.push(`${describe(el)} ${side.side} 边框 alpha=${side.alpha.toFixed(2)}`);
        break;
      }
    }
  }
  const problems = [];
  if (frames.length) {
    problems.push(`${frames.length} 个元素被框住：${frames.slice(0, 3).join("、")}`);
  }
  if (hard.length) {
    problems.push(`${hard.length} 条硬线：${hard.slice(0, 3).join("、")}`);
  }
  if (problems.length) throw new CheckFailure(problems.join("；"));
}

// --- V14 密度三档只改间距与字号 -------------------------------------------

const DENSITY_SPEC = [
  { name: "comfortable", content: 15 },
  { name: "default", content: 14 },
  { name: "compact", content: 13 },
];

async function waitFor(predicate, timeout = 2000) {
  const deadline = Date.now() + timeout;
  while (Date.now() < deadline) {
    if (predicate()) return true;
    await sleep(30);
  }
  return false;
}

async function withAssay(fn) {
  const roots = requireModeRoots();
  const saved = saveHidden(roots);
  try {
    activateMode(roots, "assay");
    const ready = await waitFor(
      () => document.querySelector(".timeline-scroll .tl-row") && document.querySelector(".graph-canvas .gnode"),
    );
    if (!ready) throw new CheckFailure("assay 的执行图/时间线没有渲染出来，无法测密度");
    await nextFrame();
    return await fn();
  } finally {
    restoreHidden(roots, saved);
    await nextFrame();
  }
}

function triple(values) {
  return values.map((value) => (Number.isFinite(value) ? String(Math.round(value * 10) / 10) : "—")).join("/");
}

async function checkV14() {
  const savedDensity = document.body.dataset.density || "default";
  const run = async () => {
    const readings = [];
    for (const tier of DENSITY_SPEC) {
      document.body.dataset.density = tier.name;
      await nextFrame();
      let content;
      let rowHeight;
      let nodeHeight;
      if (activeScope) {
        const sample = activeScope.querySelector("[data-density-sample]");
        if (!sample) throw new CheckFailure("V14 自检夹具缺少 [data-density-sample]");
        content = parseFloatPx(getComputedStyle(sample).fontSize);
        rowHeight = sample.getBoundingClientRect().height;
        nodeHeight = rowHeight;
      } else {
        const row = document.querySelector(".timeline-scroll .tl-row");
        const node = document.querySelector(".graph-canvas .gnode");
        content = parseFloatPx(getComputedStyle(document.body).fontSize);
        rowHeight = row ? row.getBoundingClientRect().height : 0;
        nodeHeight = node ? node.getBoundingClientRect().height : 0;
      }
      readings.push({ tier: tier.name, content, rowHeight, nodeHeight });
    }

    const expected = DENSITY_SPEC.map((tier) => tier.content);
    const fontTriple = readings.map((item) => item.content);
    const rowTriple = readings.map((item) => item.rowHeight);
    const nodeTriple = readings.map((item) => item.nodeHeight);
    const decreasing = (values) => values.length === 3 && values[0] > values[1] && values[1] > values[2];

    const problems = [];
    if (fontTriple.some((value, index) => value !== expected[index])) {
      problems.push(`正文 ${triple(fontTriple)}px，应为 ${expected.join("/")}px`);
    }
    if (!decreasing(rowTriple)) {
      problems.push(`时间线行高 ${triple(rowTriple)}px 不严格递减`);
    }
    if (!decreasing(nodeTriple)) {
      problems.push(`图节点高 ${triple(nodeTriple)}px 不严格递减`);
    }
    if (problems.length) {
      throw new CheckFailure(`密度三档没有各自动起来：${problems.join("；")}`);
    }
  };

  try {
    if (activeScope) {
      await run();
    } else {
      await withAssay(run);
    }
  } finally {
    document.body.dataset.density = savedDensity;
    await nextFrame();
  }
}

// --- V15 图节点不重叠，边端点贴在节点盒子上 -------------------------------

function intersects(a, b) {
  const width = Math.min(a.right, b.right) - Math.max(a.left, b.left);
  const height = Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top);
  return width > 0.5 && height > 0.5;
}

function nearBoxEdge(point, rect, tolerance = 2) {
  const withinY = point.y >= rect.top - tolerance && point.y <= rect.bottom + tolerance;
  const withinX = point.x >= rect.left - tolerance && point.x <= rect.right + tolerance;
  if (!withinX || !withinY) return false;
  return (
    (withinY &&
      (Math.abs(point.x - rect.left) <= tolerance ||
        Math.abs(point.x - rect.right) <= tolerance)) ||
    (withinX &&
      (Math.abs(point.y - rect.top) <= tolerance ||
        Math.abs(point.y - rect.bottom) <= tolerance))
  );
}

async function checkV15() {
  const run = () => {
    const nodes = elementsIn(activeScope, ".gnode").filter(isVisible);
    if (nodes.length < 2) {
      throw new CheckFailure("可见的 .gnode 少于 2 个，无法证明不重叠、也无法验证边");
    }
    const boxes = nodes.map((node) => ({ node, rect: node.getBoundingClientRect() }));
    for (let i = 0; i < boxes.length; i += 1) {
      for (let j = i + 1; j < boxes.length; j += 1) {
        if (intersects(boxes[i].rect, boxes[j].rect)) {
          throw new CheckFailure(
            `节点重叠：${describe(boxes[i].node)} 与 ${describe(boxes[j].node)} 的盒子相交`,
          );
        }
      }
    }

    const edges = elementsIn(activeScope, "path.gedge");
    for (const edge of edges) {
      const svg = edge.ownerSVGElement;
      if (!svg) throw new CheckFailure(`边 ${describe(edge)} 不在 SVG 里，端点无法量`);
      const origin = svg.getBoundingClientRect();
      const length = edge.getTotalLength();
      for (const point of [edge.getPointAtLength(0), edge.getPointAtLength(length)]) {
        const page = { x: origin.left + point.x, y: origin.top + point.y };
        if (!boxes.some(({ rect }) => nearBoxEdge(page, rect))) {
          throw new CheckFailure(
            `边端点不在任何节点盒子的边上：${describe(edge)} @(${page.x.toFixed(1)},${page.y.toFixed(1)})`,
          );
        }
      }
    }
  };

  if (activeScope) {
    run();
    return;
  }
  await withAssay(async () => run());
}

// --- 自检：故意违规的节点 ------------------------------------------------

// 每个违规节点单独活在一个 fixture 里：own scope，互不干扰，加一条就多验一条。
// expect 是必须出现在失败理由里的词——「抓到了但理由不对」也算自检不过，
// 否则改坏了判据仍然显示 PASS。
const SELFTEST_CASES = [
  {
    rule: "V6",
    label: "对比度 1.2 的文字",
    runner: checkV6,
    html: '<div class="st-lowcontrast">自检：低对比度文字</div>',
  },
  {
    rule: "V12",
    label: "有 data-num 但没有 data-source",
    runner: checkV12,
    html: '<span data-num="42">42</span>',
  },
  {
    rule: "V5",
    label: "没有 title 的 data-unwired",
    runner: checkV5,
    html: '<button type="button" data-unwired="selftest">未接线</button>',
  },
  {
    rule: "V2",
    label: "第二个 problem 槽",
    runner: checkV2,
    html:
      '<span data-focus-slot="problem" data-emphasis="critical">问题一</span>' +
      '<span data-focus-slot="problem" data-emphasis="attention">问题二</span>',
    expect: "problem 槽有 2 个",
  },
  {
    rule: "V2·缺槽",
    label: "只有 data-emphasis 漏写 data-focus-slot",
    runner: checkV2,
    html: '<span data-emphasis="critical">没有槽</span>',
    expect: "缺 data-focus-slot",
  },
  {
    rule: "V13",
    label: "1px 实线把内容框住",
    runner: checkV13,
    html: '<div style="border:1px solid #6a6f76;padding:2px">框</div>',
    expect: "被框住",
  },
  {
    rule: "V13·硬线",
    label: "单边 1px 实色分隔",
    runner: checkV13,
    html: '<div style="border-bottom:1px solid #6a6f76">线</div>',
    expect: "硬线",
  },
  {
    rule: "V14",
    label: "三档密度下都不动的样本",
    runner: checkV14,
    html:
      '<div data-density-sample="1" style="height:24px;font-size:13px;line-height:24px">密度样本</div>',
    expect: "密度",
  },
  {
    rule: "V15",
    label: "两个重叠节点与一条断开的边",
    runner: checkV15,
    html:
      '<div class="gnode" data-node-id="a" style="left:0;top:0;width:60px;height:40px"></div>' +
      '<div class="gnode" data-node-id="b" style="left:20px;top:10px;width:60px;height:40px"></div>' +
      '<svg width="300" height="120"><path class="gedge" d="M220,100 L240,110"></path></svg>',
    expect: "重叠",
  },
];

async function runSelftest() {
  const outcomes = [];
  for (const selftestCase of SELFTEST_CASES) {
    const fixture = document.createElement("div");
    fixture.id = "selftest-fixture";
    fixture.setAttribute("data-selftest", "1");
    // 绝对定位，脱离布局；自带不透明背景，给对比度一个确定的底色。
    fixture.style.cssText =
      "position:absolute;left:0;top:0;width:260px;padding:4px;z-index:99999;" +
      "background:#303030;color:#3a3a3a;font:13px/1.4 sans-serif;";
    fixture.innerHTML = selftestCase.html;
    document.body.append(fixture);
    await nextFrame();

    let caught = false;
    let reason = "没有报 FAIL";
    try {
      activeScope = fixture;
      await selftestCase.runner();
    } catch (err) {
      if (!(err instanceof CheckFailure)) {
        reason = `检查器异常 ${err.message}`;
      } else if (selftestCase.expect && !err.message.includes(selftestCase.expect)) {
        reason = `抓到了但理由不对（要含「${selftestCase.expect}」）：${err.message}`;
      } else {
        caught = true;
        reason = err.message;
      }
    } finally {
      activeScope = null;
      fixture.remove();
      await nextFrame();
    }
    outcomes.push({
      rule: selftestCase.rule,
      label: selftestCase.label,
      caught,
      reason,
    });
  }

  const missed = outcomes.filter((outcome) => !outcome.caught);
  if (missed.length) {
    return {
      ok: false,
      line:
        "SELFTEST FAIL " +
        missed.map((outcome) => `${outcome.rule}(${outcome.label}) ${outcome.reason}`).join("；"),
    };
  }
  return {
    ok: true,
    line: `SELFTEST PASS（${outcomes.map((outcome) => outcome.rule).join("/")} 共 ${
      outcomes.length
    } 个违规节点均被抓到）`,
  };
}

// --- 报告 -----------------------------------------------------------------

function ensureReport() {
  let report = document.getElementById(REPORT_ID);
  if (!report) {
    report = document.createElement("div");
    report.id = REPORT_ID;
    // hidden：DOM 里可读，但不参与布局、不进入可见文本，避免污染 V2/V6/V3。
    report.hidden = true;
    report.setAttribute("aria-hidden", "true");
    document.body.append(report);
  }
  return report;
}

function publish(lines, ok) {
  const report = ensureReport();
  report.textContent = lines.join("\n");
  document.documentElement.setAttribute("data-check", ok ? "pass" : "fail");
  window.__reassayCheck = { status: ok ? "pass" : "fail", lines: [...lines] };
  return report;
}

// 等页面稳定：load + 两帧 + 给异步取数一点虚拟时间。
async function settle() {
  if (document.readyState !== "complete") {
    await new Promise((resolve) => {
      const done = () => resolve();
      window.addEventListener("load", done, { once: true });
      setTimeout(done, 2000);
    });
  }
  await nextFrame();
  const deadline = Date.now() + 1200;
  while (!document.querySelector("[data-panel]") && Date.now() < deadline) {
    await sleep(50);
  }
  await nextFrame();
}

const CHECKS = [
  ["V1", "三模式底色相同", checkV1],
  ["V2", "彩色对象 ≤ 2 且每槽 ≤ 1", checkV2],
  ["V3", "无横向滚动", checkV3],
  ["V4", "栏宽符合模式", checkV4],
  ["V5", "未接线可解释", checkV5],
  ["V6", "文字对比度 ≥ 4.5（大字 3.0）", checkV6],
  ["V7", "无整屏过渡", checkV7],
  ["V8", "数字不抖", checkV8],
  ["V9", "Tab 顺序 = 视觉顺序", checkV9],
  ["V10", "焦点可见", checkV10],
  ["V11", "切模式不丢状态", checkV11],
  ["V12", "数字都有出处", checkV12],
  ["V13", "没有框、没有硬线", checkV13],
  ["V14", "密度三档真的改间距与字号", checkV14],
  ["V15", "图节点不重叠、边端点贴盒子", checkV15],
];

async function runAll(options = {}) {
  const lines = [];
  let selftestOk = true;
  await settle();

  if (options.selftest) {
    try {
      const result = await runSelftest();
      selftestOk = result.ok;
      lines.push(result.line);
    } catch (err) {
      selftestOk = false;
      lines.push(`SELFTEST FAIL 自检本身崩溃：${err && err.message ? err.message : err}`);
    }
    await settle();
  }

  let allOk = selftestOk;
  for (const [id, label, runner] of CHECKS) {
    try {
      await runner();
      lines.push(`${id} PASS`);
    } catch (err) {
      allOk = false;
      const reason =
        err instanceof CheckFailure
          ? err.message
          : `检查器异常：${err && err.message ? err.message : String(err)}`;
      lines.push(`${id} FAIL ${reason.replace(/\s+/g, " ").trim()}`);
    }
  }

  publish(lines, allOk);
  return { ok: allOk, lines };
}

// 同一个页面只跑一次；app.js 无论 import 后是否显式调用 runChecks 都成立。
let running = null;

export function runChecks(options = {}) {
  if (!running) running = runAll(options);
  return running;
}

// 动态 import 本身即触发：app.js 只在 ?check 存在时 import；这里再排除 check=0。
const params = new URLSearchParams(window.location.search);
if (params.has("check") && params.get("check") !== "0") {
  const start = () => {
    runChecks({ selftest: params.get("selftest") === "1" }).catch((err) => {
      const line = `V0 FAIL 检查器崩溃：${err && err.message ? err.message : String(err)}`;
      publish([line], false);
    });
  };
  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start, { once: true });
  } else {
    start();
  }
}
