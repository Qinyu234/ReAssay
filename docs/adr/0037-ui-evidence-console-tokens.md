# ADR-0037 UI 视觉：Claude Code 表面语言（单向）

状态：accepted

## 背景

三脸 IA 有效。观感对齐 Claude Code / claude.com 产品面（暖炭、奶油字、珊瑚 accent），非 Archify 仪器青。0015 REUSE：只借色板/字阶/留白，不搬产品运行时。

## 决定

1. **借**：暖炭 `#141413` / 抬升面 `#262624`；奶油字 `#faf9f5`；珊瑚 `#d97757`；浅色纸面 `#faf9f5`；品牌衬线 + UI 无衬线 + mono 代码。  
2. **默认暗色**（Claude Code）；`data-theme="light"`＝纸面奶油。  
3. **语义色**：accent＝coral；ok＝苔绿；info＝雾蓝；danger＝暖红。  
4. **不借**：Anthropic CDN 字体包、星标 SVG 资产、Claude 产品壳/运行时。系统字体近似即可。  
5. **IA 不变**：Assay/Edit/Brief/Session。

## 后果

落点：`web/static/style.css` · [`../VISUAL.reuse.md`](../../web/VISUAL.reuse.md)。STOP：整页仿 Claude 聊天产品或引入其运行时。
