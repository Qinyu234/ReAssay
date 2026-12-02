# UI Design Language (Pinned)

> **Status**: The visual/interaction port. Functional truth lives in [`api_contract.md`](api_contract.md) and [`frontend.md`](frontend.md); **craft truth lives here**. Design polish that disagrees with this document is wrong; changes are explicit revisions.
> **Audience**: **vibe-working with agents** (含老板低认知负担). Specialists write their own tools; this surface makes writing/running agents as guided and readable as professional game UX—serious content, smooth guidance, no IQ gate.
> **Evaluation**: aesthetics has no automated arbiter — acceptance is a screenshot loop with the owner, plus the “non-gamer can understand the main path” sniff test.
> **Copy discipline (owner hard pin)**: **极简 is absolute** — especially **极简游戏** image / model / scheme. Primary references: **Wuselfaktor** (Mini Metro / Mini Motorways family) + **Brilliant**-class interactive learning. Secondary: game-HUD clarity · Zed restraint · Linear · Raycast · GitKraken lanes · Cursor/Claude tool-cards. Copy *discipline and visual grammar*, never a consumer-game skin or course marketplace chrome. **Not gamification** (no points/streaks/trophies).

---

## 0. Minimal craft references (owner — copy these)

**极简绝对正确.** Ornament that fights figure/ground is a fail. Prefer abstract, high-legibility glyphs and networks over illustrated chrome.

### 0.1 Wuselfaktor (primary game model)

German design term: joy of watching many small agents busy in a readable system ([Wikipedia](https://de.wikipedia.org/wiki/Wuselfaktor); Dinosaur Polo Club GDC 2023 on Mini Motorways / Mini Metro). **Steal the image, the model, and the control scheme—not the theme park.**

| Borrow | Meaning | ReAssay mapping |
|---|---|---|
| **Predictable agents on a growing network** | More units over time; path still readable | Agents / turns / tool spans on Time Tree + SessionBand; traffic must stay legible as density rises |
| **Narrow player control** | Human owns a critical slice; simulation runs the rest | Human owns grants, approvals, fork/rollback, pins; agents run work; do not ask the human to micromanage every step |
| **Numerous small decisions** | Reactive prompts beat empty-canvas “just design a city” | WaitingHuman / Tips / Toast / small compose actions; avoid blank multi-page wizards |
| **Calm → frantic arc** | Complexity grows with the map | Early workspace calm; Tree/Session densify under load without muddying contrast |
| **Toy before rules** | Watching motion is already satisfying | Live lanes, streaming tool cards, head advance — interesting *to watch* before explaining why |
| **Abstract map grammar** | Flat color fields, thick lines, tiny movers, slow zoom | Time Tree + workspace as network diagrams; glyphs not cards; avoid decorative city/illustration skins |

**Anti-copy**: Settlers-cute clutter, sim micromanagement UIs, free-draw chaos that kills readability. Wuselfaktor without 辨识度 is just noise.

### 0.2 Brilliant-class interactive learning (primary teaching model)

YouTube-saturated interactive STEM learning (**Brilliant.org** pattern): guided discovery, constant micro-checks, visual intuition before lecture. **Steal the lesson loop, not the edtech landing page.**

| Borrow | Meaning | ReAssay mapping |
|---|---|---|
| **Hands dirty first** | Manipulate, then name the concept | Show the live state / diff / tool card, then Tip gloss—not a manual first |
| **Micro feedback every step** | Question → answer → immediate check | Toast/Tips/approval outcome; hold/compare/flag reconciliation; never silent success |
| **Guided discovery** | Lead to the right action at point of need | Empty states name the next mission; stuck → fix in view (便捷) |
| **Visual intuition** | Diagrams that *are* the lesson | Time Tree / SpanTree / diffs teach causality by looking |
| **Build from one concrete example** | One path before abstraction | One session / one fork story before advanced filters |

**Anti-copy**: Video-lecture panels, long course syllabi in Overlay, badge/XP courses, passive “watch then maybe click.”

### 0.3 How this coexists with 兼容

Keep the familiar IDE shell (rail, ⌘K, approval shapes). **Under that shell**, visuals and feedback loops should feel like Mini Motorways traffic + Brilliant lesson rhythm—not like a dashboard or a trophed game.

**Chrome vocabulary**: use IDE / agent words users already know (`Send`, `Sessions`, `Trace`, `History`, `Needs approval`, `Open in Workspace`, **Read / Edit / StringReplace**). Game-craft terms stay in this doc as craft guidance — **they do not appear in UI chrome**. Never habit-train **sed** as the agent edit verb; `fs_sed*` is internal lowering / Read windows only.

### 0.4 Three surfaces (owner IA — primary)

Every day product is **three screens**, same grammar: **left list · center stage · right inspector · bottom time scrubber** (continuous pull, not a separate “time page” as the daily habit).

| Surface | Left | Center | Right | Bottom |
|---|---|---|---|---|
| **1. IDE / read** | File tree | File (source / rendered) | Comment · analysis · diff | Time scrubber (tx / HLC) |
| **2. Agent** | Sessions | Transcript + composer | Pending approvals · approval workspace | Same scrubber (shared cursor) |
| **3. Workflow / Experiment** | Workflow list | Run / graph view | Clicked-node config icons · params · experiment knobs | Same scrubber |

**Rail** maps to these three (WF/Exp may stay disabled until scoped). `/approvals` inbox and `/tree` History remain secondary deep-links — **not** the daily time habit; time lives on the bottom scrubber.

**Edit vs read (owner)**: opening an **edit** surface may **substantially squeeze** the read-only view. That is acceptable — judge per situation (split/dock), do not block edit to protect a wide read pane.

---

## 1. Priority stack (ranked — non-negotiable)

**便捷性 > 易用性 > 包容性 > 美观性.** Nord-style “pretty but unreadable” is a hard fail. **极简** is the default aesthetic strategy under 美观—subtract until Wuselfaktor + Brilliant feedback remain.

1. **便捷 (Convenience).** Fit habits and scene; predict the next action; when stuck, put the fix **in view**; never split one job into two trips (no “档案馆” help graves).
2. **易用 (Usability).** Cut understanding cost; strong **辨识度** (figure/ground, clickable vs not); full interactive states (hover / active / selected / disabled).
3. **包容 (Inclusivity).** Myopia, color-weak, impatient, genre-new—**do not assume they know**. Contrast, type size, and labels beat clever icons.
4. **美观 (Aesthetics).** Consistency only after the three above. Prefer **flat subtraction** if ornament fights text. UI is the leaf, content is the flower.
5. **兼容 (Habit compatibility).** Users arrive with **muscle memory** from IDEs, agent CLIs, and prior ReAssay builds. **Large IA/interaction rewrites that are merely “clever” lose the room**—nobody adopts them. Change layout, verbs, or keybindings only when the new path is *clearly* better on 便捷/易用/包容, or keep the familiar shell and improve under the hood (tokens, contrast, Tips/Toast, copy). Game-craft vocabulary is for *guidance and clarity*, not for renaming the product into an unfamiliar game. Progressive disclosure > big-bang reinvention.
6. **Motion explains causality** (lane fork, head advance)—never decoration.
7. **Keyboard is primary.** Visible equivalents; focus as designed as hover. Prefer industry-common bindings (⌘K, Esc, rail order) unless a measured win justifies a break.
8. **Honesty over polish.** Hatched loading, named empties, irreversible harder than reversible.

**Density is subordinate to inclusivity.** Comfortable rows may be denser than a chat app, but never by muddying contrast or shrinking type below the scale in §2.

### Game-craft vocabulary (not URL renames)

| Term | ReAssay |
|---|---|
| Mission / objective | `task_contract` / approval intent line |
| Unit / actor | Agent process (session + grant + book + config) |
| Stage / map | Workspace mounts + pinned snap |
| Timeline / replay | Time Tree / `eh` (not agent lineage) |
| Loadout | Grant scopes / allowed ops |
| Interrupt / confirm | `WaitingHuman` / approval tiers (typed confirm = hard interrupt) |
| HUD | Status bar cursor (`wp · branch · snap · hlc · taint`) |
| Quest log | Session `mental_flow` + SpanTree |

---

## 2. Surface taxonomy

| Term | Meaning | Use here |
|---|---|---|
| **Page** | Full route; leaving stops the prior page | Workspace / Session / Tree / Approvals / Settings |
| **Overlay** | Stacked on the stage; may block | Panel dock, help, large inspectors |
| **Modal** | Blocking confirm / first-unlock explain | Destructive typed confirm; rare capability unlock |
| **Tips** | User-triggered (hover / select) | Tool args, tier, taint, field glosses |
| **Toast** | Passive light notice; does not block | Drift reconciled, ticket expiry, append ok |

**Rule: Toast > Tips > Modal/Overlay docs.** Point-of-need beats archive lookup.

---

## 3. Tokens (anti-Nord; light default)

```ts
// Light is product default (myopia-first). Dark is secondary with equal contrast budget — not Nord mud.
// Body text ≥ 7:1 on base; muted ≥ 4.5:1.

light: {
  bg:     { base: '#F5F6F8', raised: '#FFFFFF', overlay: '#FFFFFF', inset: '#EBEEF2' }
  fg:     { primary: '#0F1419', secondary: '#1A2330', muted: '#3A4658', faint: '#5C6B7E' }
  accent: '#0B6BCB'   // interactive only
  tier:   { read: '#546E7A', write: '#1565C0', destructive: '#C62828' }
  taint:  '#7B1FA2'
  lanes:  ['#0B6BCB','#2E7D32','#B28900','#7B1FA2','#00695C','#D84315']
  status: { ok: '#2E7D32', warn: '#B28900', err: '#C62828', running: '#0B6BCB' }
}

dark: {
  // Mini Motorways night asphalt — neutral map, vivid lanes. Not blue-mud Nord.
  bg:     { base: '#121212', raised: '#1C1C1C', overlay: '#2A2A2A', inset: '#0A0A0A' }
  fg:     { primary: '#FAFAFA', secondary: '#E6E6E6', muted: '#B3B3B3', faint: '#8A8A8A' }
  accent: '#4DA3FF'
  tier:   { read: '#B3B3B3', write: '#64B5F6', destructive: '#FF5252' }
  taint:  '#CE93D8'
  lanes:  ['#4DA3FF','#66BB6A','#FFD54F','#CE93D8','#4DB6AC','#FF8A65']
  status: { ok: '#66BB6A', warn: '#FFD54F', err: '#FF5252', running: '#4DA3FF' }
}

font: {
  ui:   '"Source Han Sans SC", "Noto Sans SC", "Segoe UI", system-ui, sans-serif'
  mono: 'JetBrains Mono, Consolas, "SF Mono", monospace'
  scale: [13, 14, 16, 20, 24]   // small / small+ / mid / large / display — even sizes preferred for mid+
  base: 16, monoSize: 14, lineHeight: 1.5
}
space: [2, 4, 6, 8, 12, 16, 24]
radius: { card: 6, chip: 4, dialog: 8 }
elevation: overlays only (0 8px 24px rgb(0 0 0 / .18) light / .45 dark)
```

**Density**: `comfortable` (default, **32px** rows) / `compact` (26px). No third mode.

**Interactives**: every clickable control has hover + active/selected + disabled; non-clickable areas show **no** hover chrome (Vampire Survivors discipline).

---

## 4. Motion Spec

| Trigger | Animation | Duration / easing |
|---|---|---|
| Panel open/close, collapse | height/opacity | 120ms `ease-out` |
| New lane / fork edge | slide-from-origin + fade | 200ms `ease-out` |
| Head pointer advance | translate along lane | 250ms `ease-in-out` |
| Hover | color / underline / border | 80ms |
| Streaming tokens | none | — |
| Approval dock | slide from composer | 150ms `ease-out` |
| **Forbidden** | spring/bounce, shimmer loops, parallax, >300ms, blocking animation | |

`prefers-reduced-motion`: cuts → instant (head advance → 0ms + highlight ring).

---

## 5. Component craft

**Activity rail & HUD status bar.** **Wuselfaktor glyphs** (`RailIcons`) on the rail and status chrome — thick map lines, tiny movers, stop diamonds — **not** `@vscode/codicons` for primary IA. Monochrome via `currentColor`; active = accent edge. Approvals badge only when pending (destructive → err dot). Workflow/Experiment stay **disabled** (not navigable dead ends). Rail **History** = `/tree` (secondary). **日月 theme** = activity-bar bottom (beside Settings / ⌘K) — primary habit place; also status-bar chip + Settings → Appearance. No floating FAB. Status bar ≥26px, mono cursor segments `·`. Anti-flash on toggle: 200ms token cross-fade, first paint always resolved `bg.base`.

**Session (Agent surface).** L sessions · M wide transcript + tall **Send** · R **Approvals** (default) with Trace/Context/Diff as secondary tabs; panels collapsible. Bottom = shared time scrubber. Agent tools display Read/Edit/StringReplace — not sed.

**IDE surface.** L tree · M file · R analysis/diff/comments; bottom scrubber. Edit dock may squeeze read — OK when the job needs it.

**Logical vs visual lines.** RPC / Source use **LogicalLineSpan** (`1..N` on `\n`, windowed reads). Rendered HTML uses **VisualDOMBlock** tagged with `data-ll-start` / `data-ll-end`. Source ↔ Rendered toggles and edit-squeeze **must re-anchor by logical line**, never by raw scroll pixels across different layouts.

**ToolCallCard.** Status · mono name · duration always visible. Tips on truncated args. Merged `×N`. Error: `destructive` left edge.

**Approval.** Overlay card; command is center (mono, full, wrap). Countdown hairline. **Destructive = Modal** (typed confirm)—different shape from inline write cards. Allow/Deny equal weight.

**Time Tree.** Lane bands, circle=reversible / square=irreversible; density ribbon; A/B rings; shared-ancestor trace. Topology unchanged this pass—tokens/chrome only.

**Diffs / rendered.** High-contrast washes; no ornamental backgrounds under prose. Iframe/editor themed before first paint.

---

## 6. Anti-Flash Invariants (闪光弹)

Transitions cross-fade; **no unstyled flash**.

1. **Boot — `bg.base` from pixel zero** for the **resolved** theme (default **light**). Inline `<style>` + sync `<head>` script set `data-theme` / `color-scheme` / background before CSS/JS. Content fades in from that base (150ms opacity). Wails: native window bg = theme `bg.base` before webview.
2. Route/panel: keep previous until next ready; 120ms cross-fade.
3. File open: cross-fade; hatched wash over previous, never blank flash.
4. Sandboxed iframes: element background = current `bg.base`; document inline `color-scheme` + background first.
5. Editors/diffs: container background via static CSS before mount.
6. Theme toggle: 200ms token cross-fade; `color-scheme` same frame.

**Acceptance**: 60fps recordings; outside light theme, zero frames over light-luminance threshold when in dark; boot first frame already equals resolved `bg.base`. Myopia smoke: body text readable at arm’s length on 1080p.

---

## 7. Anti-Goals

- Chat-app product shape; dashboard widget grids; marketing empties.
- Glass / glow / gradient theater; muddy low-contrast themes (**Nord retired**).
- Trophy/streak gamification; per-hunk accept/reject.
- Pretty backgrounds that steal text (砍画面).
- Dark patterns on destructive (Allow louder than Deny).
- Help that only lives in a deep Overlay “archive.”
- Habit-breaking “clever” redesigns without a clear 便捷/易用/包容 win (兼容失败 = 没人用).
- Illustrated / ornate “pretty sim” skins that kill Wuselfaktor readability.
- Passive-lecture or syllabus Overlay instead of Brilliant-style micro feedback.

---

## Changelog

- 2026-12-02: Initial Nord pin; anti-flash; ui-acceptance skill.
- 2026-12-02: **Owner rewrite** — vibe-working / game-craft (not gamification); priority 便捷>易用>包容>美观; Page/Overlay/Modal/Tips/Toast; **anti-Nord high-contrast light default**; myopia-first type/contrast; Zhihu indie-UI lessons absorbed.
- 2026-12-02: Owner pin — **兼容 (habit compatibility)**: unless the change is clearly better, big UX rewrites go unused; keep familiar shell/keybindings; game-craft guides, does not cosplay a new product.
- 2026-12-02: Owner pin — **极简绝对正确**; copy **Wuselfaktor** (Mini Metro/Motorways image/model/control) + **Brilliant**-class interactive lesson loops (§0).
- 2026-12-02: Owner critique — dark = Motorways asphalt `#121212` (not Nord mud); rail glyphs = abstract map shapes; ops restore IDE habits (disabled WF/Exp; theme in status bar / Settings).
- 2026-12-02: Habit-first Session — wide chat, collapsible panels, Trace default, History demotes global tree; chrome IDE/Agent vocab; **Read/Edit/StringReplace not sed**.
- 2026-12-02: Owner IA — **three surfaces** (IDE / Agent / WF·Exp) + **bottom time scrubber**; Agent right = Approvals; edit may squeeze read (situational OK).
- 2026-12-02: Owner note — **LogicalLineSpan ↔ VisualDOMBlock** on frontend; toggle/edit-squeeze keep logical line, not scroll pixels.
