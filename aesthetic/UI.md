# UI Design Principles

**Status:** General design principles  
**Scope:** Cross-product, cross-interface  
**Non-goal:** 不规定具体产品布局、页面结构、组件库或技术栈。

## 0. Core Principle — Function Determines Focus

功能决定重点，重点决定 UI。

- 先确定用户需要完成什么任务、观察什么信息、做出什么判断。
- 再确定信息层级、布局、视觉权重和交互方式。
- 视觉设计服务于信息理解、操作判断和状态反馈。
- 不为了视觉效果而牺牲功能正确性、信息完整性或操作效率。

## 1. Visual Hierarchy — 信息层级

- 重要信息应当一眼可辨。
- 使用字体大小、字重、对比度、空间和位置建立层级。
- 减少无意义的边框、阴影、卡片和装饰。
- 相关内容在空间上保持接近。
- 使用 Progressive Disclosure 控制信息密度：先展示当前任务所需信息，细节按需展开。
- UI 的视觉顺序应反映实际任务和信息的重要程度。

## 2. Typography — 字体与阅读

采用 Sans-serif + Monospace 双字体体系。

- Sans-serif：普通 UI、菜单、说明、长文本。
- Monospace：代码、指令、路径、ID、日志、时间戳和数值。
- 技术标识应易于辨认，避免相似字符混淆。
- 数值密集区域使用 Tabular Numbers，避免数字宽度变化造成布局抖动。
- 字体大小、行高和字重应服务于阅读层级，而非纯装饰。

可选参考：
- Sans-serif：Inter、IBM Plex Sans。
- Monospace：JetBrains Mono、Cascadia Code。

## 3. Color System — 色彩体系

- 使用 Semantic Color，而不是让颜色直接绑定具体组件。
- 基础色负责背景、表面、文字和边界。
- 强调色负责交互、选中和当前焦点。
- 状态色负责成功、警告、错误和阻断。
- 颜色不应是表达状态的唯一手段，应配合文字、图标、形状或位置。
- 保持足够的前景与背景对比度。
- 支持 Dark / Light Theme，避免将语义与某套具体色板绑定。

视觉参考：Nord、Polar Night、Frost、Aurora。

Nord 是可选视觉基调，不是强制设计规范。

## 4. Motion & Transition — 动态与过渡

- 动画必须表达状态变化、空间关系或交互反馈。
- 避免突然闪白、闪黑、强烈闪烁和无意义的全屏过渡。
- 保持空间连续性，让用户理解对象从哪里来、移动到哪里。
- Hover、Focus、Panel Transition、Spatial Transition 可以使用不同的时间和缓动。
- 动画应当柔和、短暂、可预测，不干扰持续工作。
- 支持 Reduced Motion，允许用户减少或关闭非必要动画。

动画时间参考：
- Micro Interaction：约 100–150ms。
- Panel Transition：约 150–200ms。
- Spatial Transition：约 180–250ms。

这些是初始参考值，应根据距离、复杂度和实际交互测试调整。

## 5. Dynamic Emphasis — 动态强调

UI 应当根据真实的功能事件和状态变化调整视觉重点。

建议区分四种强调等级：

- Passive：普通状态，不主动吸引注意。
- Active：正在执行或发生变化。
- Attention：需要用户关注、等待决策或存在预警。
- Critical：失败、安全阻断或必须立即处理的问题。

设计规则：

- 动态强调由真实事件驱动，不由前端随意推断。
- 事件刚发生时可以短暂突出。
- 无需持续关注的事件逐渐恢复普通视觉状态（Focus Decay）。
- 未解决的问题应持续保持可见。
- 用户主动选中的对象优先保持焦点。
- 避免所有活动对象同时高亮，防止视觉噪声。

## 6. Consistency & Continuity — 一致性与连续性

- 相同语义应使用相同视觉表达和交互行为。
- 相同操作应产生可预测的反馈。
- 不同视角可以改变信息组织方式，但不应破坏用户对对象、状态和上下文的理解。
- 尽可能保留选中对象、工作上下文和空间位置。
- 视觉切换不应让用户感觉进入了一个完全不同的应用。

## 7. Information Density — 信息密度

- 信息密度由任务决定，不追求一味简洁，也不追求一屏塞满。
- 保留专业工具所需的高信息密度。
- 通过层级、分组、折叠和展开管理复杂度。
- 减少纯装饰性空间占用。
- 提供适当的 Compact / Comfortable 显示密度选择。

## 8. Accessibility & Usability — 可访问性与可用性

- 颜色不是唯一的信息表达渠道。
- 保证文本和交互元素有足够对比度。
- 支持键盘操作和清晰的 Focus 状态。
- 避免不可预测的自动跳转和上下文变化。
- 提供可理解的错误反馈和恢复路径。
- 避免高频闪烁及不必要的运动。
- 保证不同字体大小和显示条件下信息仍然可读。

## 9. Design Priority — 设计优先级

设计和评审时，按以下顺序考虑：

1. 功能正确性与任务可完成性。
2. 信息层级与视觉重点。
3. 状态反馈与动态强调。
4. Typography 与阅读体验。
5. 空间连续性与交互一致性。
6. Motion 与过渡体验。
7. 色彩、装饰与视觉细节。

## 10. Design Philosophy — 总结

- Function before Decoration.
- Hierarchy before Density.
- Meaningful Motion before Animation.
- Semantic Color before Component Color.
- Real State before Visual Guessing.
- Consistency without Rigidity.
- Information Clarity before Visual Novelty.

**最终目标：让 UI 帮助用户理解系统、识别重点、采取行动，而不是让用户花精力理解 UI 本身。**


appendix

标准 / 体系	解决的问题	推荐程度
WCAG 2.2	可访问性、对比度、键盘操作、闪烁	必须了解
Nielsen Norman Group Heuristics	通用交互可用性	必须了解
Apple HIG	Desktop / Native Interaction	推荐
Material Design 3	组件、Motion、色彩体系	推荐
GitHub Primer	开发者工具、信息密度、设计规范	非常推荐
Microsoft Fluent 2	Desktop、跨平台一致性	推荐

最重要的三个
WCAG 2.2
正式标准
四个基本原则：
- Perceivable：可感知
- Operable：可操作
- Understandable：可理解
- Robust：健壮兼容
具体有可测试的成功标准，Level AA 是很实用的目标。
WCAG 2.2 官方规范WCAG 快速指南
Nielsen Norman Group
UX 方法论
十条 Usability Heuristics：
1. Visibility of system status
2. Match between system and real world
3. User control and freedom
4. Consistency and standards
5. Error prevention
6. Recognition rather than recall
7. Flexibility and efficiency of use
8. Aesthetic and minimalist design
9. Help users recognize and recover from errors
10. Help and documentation
10 Usability Heuristics
GitHub Primer
开发者工具参考
重点关注：
- Foundations
- Typography
- Color
- Spacing
- Components
- Accessibility
- Patterns
Primer Design System