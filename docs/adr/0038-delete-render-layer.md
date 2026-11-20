# ADR-0038 Delete the render layer (UI · desktop shell · design mockups)

Status: accepted
> **Supplemented by [0046](0046-three-views.md) (2026-11-15)**: the new three-view design is recorded separately as a design record; the old `web/`/`desktop/` mockups are **discarded and not restored from git `40ea10b`**; the STOP condition of clause 2 of this ADR (two-arm records meeting 0017) is **not lifted**, and "premised on two-arm evidence" in the Consequences section remains the precondition for reopening.
>
> **Unsealed (2026-11-16, user goal)**: delivering the desktop GUI (Edit/Assay/Brief per [`../views.md`](../views.md)) is authorized; **clause 2's STOP is lifted for this goal**. Still no restore of `40ea10b`, no reuse of the 0035/0036/0037 visual language; the A/B two arms and the three prohibitions (0017) are unchanged; the new shell's truth lives only in chain / projection, the UI has zero local truth.

## Context

G1 (expansion without A/B is an error), G3 (minimal core), "surface monotonicity" and "deletion first" in [`12-evaluation-criteria.md`](../detail/12-evaluation-criteria.md); [`0017`](0017-ab-target.md) §4. Evaluation conclusion of 2026-11-13: the render layer never produced a comparable experimental result, yet was the largest block of manual investment — `web/` + `desktop/` + design snapshots totaled 41 files, of which `style.css` was 1059 lines and the 9 high-fidelity mockups in `web/design/go-static/` totaled 885 lines, while the three faces actually served totaled 187 lines; demo screenshots came from static mockups, not the app. The visual language was the old `0037` (aligning with Claude Code's surface language) — handing the facade to another product's palette, not this system's character.

## Decision

1. **Delete wholesale**: `web/` (faces/static/design), `desktop/` (Tauri shell, icons, capabilities, binaries), `.screenshots/`, `scripts/desktop-{dev,bundle}.ps1`, `crates/reassay-model/src/ui.rs` and the `ui` subcommand; deprecate ADR-0035 / 0036 / 0037.
2. **STOP**: any render layer (browser face, desktop shell, mockups, evidence panel) must not enter main before two-arm records meeting 0017 exist.
3. **Readable surface** becomes the command line: the log lines of `records` / `verify` / `trial` / `agent|mcp-run` are the only interface.
4. **Do not delete**: kernel capabilities such as `ckpt`/`trial`/`monitor` and the `session_ops` state machine (the old UI was only their consumer).

## Consequences

- Benefit: the tree returns to `src/` + `crates/` + `data/`; surface monotonicity is restored; no more maintaining CSS and a shell for a fake app.
- Cost: no visualization; humans must read logs. Acceptable — 0017 has not yet produced a comparable experiment, so visualization has no object.
- Recovery: the whole layer can be recovered from git `40ea10b`; this ADR does not prevent reopening a layer in the future **premised on two-arm evidence**.
