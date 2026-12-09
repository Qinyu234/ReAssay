# 02 · Wireframes

Low-fidelity composition for the global shell and the three default workspaces. Dimensions are working values in CSS pixels at a 1440×900 window; the layout is fluid, not fixed.

## Global shell

```
+--------------------------------------------------------------------------------+
| Ceiling  36px                                                                  |
| [ReAssay ▾ project ▾ root]  [Edit | Brief | Assay]  [command] [+ new]  ● sync   |
+--------------------------------------------------------------------------------+
| Workspace  flex                                                                |
|                                                                                |
|   [rail] [Navigation] [Primary ....................] [Context] [Auxiliary]     |
|                                                                                |
+--------------------------------------------------------------------------------+
| Bottom  28px collapsed · 180px default · resizable up to 60%                  |
| [range 14:02:10 - 14:07:40]  [zoom - +]  [tracks: Session Agent Workflow Tool] |
| Session   ====  =======  ====                                                  |
| Agent     ==  =========  =====                                                 |
| Workflow  ========  =============                                              |
| Tool      =  ===  ====  =  ======                                             |
| [selected event: identity · source · status · parent · children · jump]       |
+--------------------------------------------------------------------------------+
```

| Region | Height | Behavior |
|---|---|---|
| Ceiling | 36px, fixed | Always visible; never scrolls. |
| Workspace | flex | Holds docked panels, the collapsed rail, and the overlay layer. |
| Bottom | 28px collapsed, 180px default, up to 60% expanded | Drag handle resizes; expand and collapse keep the global bottom position. |

## Edit — default layout

```
+--------------------------------------------------------------------------------+
| Ceiling                                                                        |
+-----------+------------------------------------------------------+-------------+
| Explorer  | [tab: docs/session.md *] [tab: workflow.md] [+]     | Review      |
| 240px     |------------------------------------------------------| 280px       |
| v docs/   |  1  # Session                                        | Comments    |
|   a.md    |  2                                                   |  > L12-14   |
|   b.md    |  3  The session pins one agent spec ...              |  > L31      |
| v crates/ |  4                                                   | Review      |
|   > path/ |  5  <- trace ref 14:03:12                            |  2 open     |
|           |                                                      | Refs        |
|           |                                                      |  3 events   |
+-----------+------------------------------------------------------+-------------+
| Bottom timeline                                                                |
+--------------------------------------------------------------------------------+
```

| Surface | Role | Default width | Notes |
|---|---|---|---|
| Explorer | Navigation | 240px | Tree; collapses to rail. |
| Document | Primary | flex | Tabs plus line-numbered document; widest surface. |
| Review | Context | 280px | Comments, review state, and trace references anchored to lines. |
| Search and references | Auxiliary | collapsed rail | Promotes into the primary slot on demand. |

## Brief — default layout

```
+--------------------------------------------------------------------------------+
| Ceiling                                                                        |
+-----------+------------------------------------------------------+-------------+
| Sessions  |  session-7f2a · running · agent spec: writer_v2      | Actions     |
| 260px     |------------------------------------------------------| 300px       |
| * 7f2a    |  you > refactor the auth middleware                  | [card]      |
|   running |  agent > tool: grep -r "auth" src/   1.2s  ok        |  allow once |
| ! 9c31    |  agent > tool: read src/auth/index.ts   0.3s  ok     |  allow sess |
|   blocked |  agent > waiting for permission  paused             |  deny       |
| v 4b10    |  ...                                                 | [card]      |
|   done    |                                                      |  question   |
| Graph >   |------------------------------------------------------|  3 options  |
|           | [ instruction input ............................ ] ⏎  |             |
+-----------+------------------------------------------------------+-------------+
| Bottom timeline                                                                |
+--------------------------------------------------------------------------------+
```

| Surface | Role | Default width | Notes |
|---|---|---|---|
| Sessions | Navigation | 260px | Status marker, blocked and pending badges, relationship entry. |
| Conversation | Primary | flex | Messages, tool activity, input pinned at the bottom. |
| Actions | Context | 300px | Interactive cards; collapses to a badge when no decision is pending. |
| Session graph | Auxiliary | collapsed rail | Promotes into the primary slot to inspect relationships. |

## Assay — default layout

```
+--------------------------------------------------------------------------------+
| Ceiling                                                                        |
+-----------+------------------------------------------------------+-------------+
| Workflows | [Graph] [Source]                    zoom - 100% +   | Inspector   |
| 260px     |------------------------------------------------------| 320px       |
| ingest    |      +--------+     +---------+     +--------+      | Agent spec  |
|   v3 · 12 |      | trigger|---->| agent   |---->| commit |      |  preset     |
| review    |      +--------+     +----+----+     +--------+      |  model      |
|   v1 · 4  |                          | fanout                   |  effort     |
| Agent     |                     +----+----+                     | Execution   |
| spec >    |                     | grade   |                     |  budget     |
|           |                     +---------+                     |  attempts   |
+-----------+------------------------------------------------------+-------------+
| Bottom timeline                                                                |
+--------------------------------------------------------------------------------+
```

| Surface | Role | Default width | Notes |
|---|---|---|---|
| Workflows | Navigation | 260px | Workflow cards with version and run count; agent spec entry. |
| Workflow | Primary | flex | Visual graph or source configuration; mode switch preserves selection and viewport. |
| Inspector | Context | 320px | Adapts to the selected object: definition, execution, experiment configuration, experiment result. |
| Executions and experiments | Auxiliary | collapsed rail | Promotes into the primary slot for run history and comparisons. |

## Contextual and expanded states

| State | Composition |
|---|---|
| Bottom expanded | Timeline grows to 60% of the window; workspaces stay mounted and keep state. |
| Bottom collapsed | 28px rail with range, track summary, and the count of events in range. |
| Overlay open | A panel covers a neighbor surface without resizing it; the underlying surface keeps its state. |
| Promoted auxiliary | The auxiliary surface takes the primary slot as a tab next to the original primary; both keep state. |
| Collapsed rail | 36px rail with an icon and a badge; selecting it restores the last mode. |
| Blocked session | The blocking card expands into the primary slot; the conversation remains a tab. |
| Execution selected | Inspector switches to execution parameters, attempts, artifacts, and history. |

## Ceiling zones

| Zone | Content | Behavior |
|---|---|---|
| Identity | ReAssay mark and workspace chip, for example `reassay-core · 2 mounts` | The chip opens a menu: refresh snapshot, mount, resolve. |
| Mode switch | Edit, Brief, Assay, each with a live badge | `Ctrl+1/2/3`; badges count dirty documents, blocked sessions, and running runs. |
| Global status | Blocked, Running, Claims, HLC | Each chip navigates to the objects it counts. |
| Global actions | Command palette, layout presets, theme | `Ctrl+K`; a preset applies to the active workspace only. |

The ceiling never holds workspace content and never changes height.

## State bar

A 20px fixed strip under the bottom region prints observable state: the mode of every panel, the preserved selection, draft length, scroll offsets, and trace counters. It exists so the state preservation contract can be verified by reading the window instead of trusting a claim.

## Dimensions

| Element | Value | Status |
|---|---|---|
| Ceiling height | 36px | prototype |
| Rail width | 36px | prototype |
| Panel header | 24px | prototype |
| List, tree, and table row | 22px | prototype |
| State bar height | 20px | specified |
| Navigation width | Edit 240px, Brief 260px, Assay 260px | prototype |
| Context width | Edit 280px, Brief 300px, Assay 320px | prototype |
| Bottom height | 28px collapsed, 180px default, 60% expanded | prototype |
| Timeline lane row | 18px | prototype |
| Timeline inspector width | 320px | specified |
| Navigation drag range | 170px to 560px | specified |
| Context drag range | 220px to 620px | specified |
| Auxiliary docked height | 210px to 230px, drag range 70px to 460px | specified |
| Bottom drag range | 90px to 560px | specified |

A value marked prototype is exercised by [`../prototype/index.html`](../prototype/index.html). A value marked specified is binding for the next implementation and is not implemented there yet.

## Surface composition

The prototype composes each surface as stacked sections. The specification below moves every surface to a fixed tab set; an implementer must keep the section content and add the tab chrome.

| Workspace | Surface | Specified tabs | Prototype today |
|---|---|---|---|
| Edit | Navigation | Explorer, Outline, Search, Mounts | Tree only |
| Edit | Primary | Document tabs, breadcrumb, Source and Rendered switch | Document tabs and line-numbered source |
| Edit | Context | Comments, Review, References, Discuss | Review, Comments, New comment, Trace references |
| Edit | Auxiliary | Diff, Instruction log | Search and Results |
| Brief | Navigation | Sessions, Graph, Blocked | Session list and graph entry |
| Brief | Primary | Header, continuum strip, transcript, composer | Header, transcript, composer |
| Brief | Context | Pending, Spec, Permissions, Window | Pending decisions, Resolved, Cross-session trace, Relationships |
| Brief | Auxiliary | Session graph, Approval inbox | Session graph |
| Assay | Navigation | Workflows, Runs, Studies, Specs | Workflow list |
| Assay | Primary | Lens header, Visual workflow, Source and configuration | Graph and source switch |
| Assay | Context | Adapts to selection: workflow, run, study, agent spec, node | Same adaptation, as stacked sections |
| Assay | Auxiliary | Metric comparison, Run events | Executions, Experiments, Experiment configuration, Experiment results, Recorded events |

## Not implemented in the prototype

Specified here, absent from the prototype. An implementer must build these; a reader must not assume the prototype demonstrates them.

| Capability | Surface |
|---|---|
| Outline, Search, and Mounts tabs | Edit navigation |
| Breadcrumb and Rendered document mode | Edit primary |
| Discuss tab | Edit context |
| Diff surface and Instruction log | Edit auxiliary |
| Typed `REVERT` compensation | Edit context, Review |
| Continuum strip, compaction markers, historical read-only view | Brief primary |
| Queue steer while a turn is active | Brief composer |
| Merged tool rows with a repeat count | Brief transcript |
| Spec, Permissions, and Window tabs | Brief context |
| Approval inbox across sessions | Brief auxiliary |
| Runs, Studies, and Specs tabs | Assay navigation |
| Combinator group boxes and a graph note | Assay primary |
| Structured configuration pane beside the source | Assay primary |
| Metric comparison and Run events | Assay auxiliary |
| Layout presets and theme toggle | Ceiling |
| State bar | Window |
| A/B markers with a band, and lineage focus | Bottom |
| Saved views and offline record inspection | Bottom |

## Related

[Reference analysis](00-reference-analysis.md) · [Information architecture](01-information-architecture.md) · [Interaction specification](03-interaction-spec.md)
