## Requirement

<!-- The R row this lands, copied verbatim: When …, the <component> shall …. -->

## Change

<!-- The smallest touch: which files, and why nothing smaller works. -->

## Witness

- test: `<name>` in `tests/<file>.rs`
- red before this PR? <!-- paste the failing line on the base commit -->
- green after: <!-- the passing line -->

## Surface

- event kinds: `none` | adds `<kind>` | removes `<kind>`
- chain compatibility: older builds still replay old chains? `yes` | `no` (why)
- UI: `none` | `<view>`

<!-- A new or removed StoredEvent variant is a compatibility event: it needs a migration witness and
cannot land while the stage is rc (see docs/detail/feedback-form.md). -->

## Rollback

<!-- Is the inverse already covered by the chain, or is this one-way? -->

## Gate

- [ ] `pwsh -File ./scripts/check.ps1`
- [ ] new links resolve (`cargo test --test doc_code`)
