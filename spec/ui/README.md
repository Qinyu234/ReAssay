# `spec/ui` — TLA+ models of the frontend's core state machines

Exploratory. The brief allowed failure, so this records what the exercise
actually produced rather than what would look best: two specs that earned their
keep, one that mostly argued against itself, five negative findings, and one
prediction of mine that the model-checker disproved.

Grounded in [`docs/engineering/frontend.md`](../../docs/engineering/frontend.md) §5 (client state and
versioning), §6.4 (rollback as forward commit), §7 (`WaitingHuman` approval) and
§8 (streaming). This directory is self-contained: it owns nothing outside
`spec/ui/` and reads `spec/tools/tla2tools.jar` only as a shared binary.

| File | What it is |
|---|---|
| `StreamBuffer.tla` | the delta → commit → swap path (§8.1, §5.2, §2) |
| `ApprovalGate.tla` | the ticket state machine (§7.1–§7.3) |
| `CacheCoherence.tla` | snapId-keyed cache vs. moving head, plus pinned views (§5.1–§5.3) |
| `*.cfg` | one experiment each: the intended design, or exactly one knob broken |
| `run_tlc.ps1` | runs every config and **asserts each one's expected outcome** |

## Running

```powershell
.\run_tlc.ps1                       # all 26 configs, ~70 s
.\run_tlc.ps1 -Spec StreamBuffer    # one spec
.\run_tlc.ps1 -Config StreamBuffer_Eager
.\run_tlc.ps1 -Java C:\path\to\java.exe
```

The script locates Java via `PATH`, `JAVA_HOME`, or a scan of the usual install
roots, because on this machine Temurin 21 was installed but not on `PATH`. If it
cannot find a runtime or the jar it prints `BLOCKED` and exits 1 — it never
prints a result it did not observe.

**Every config declares its expected outcome in `$Expected`.** A config that
starts *passing* when it is supposed to violate an invariant fails the build
just as loudly as the reverse, because a spec that quietly stops exercising its
bug is worse than no spec.

## Results

`gen / distinct` is what TLC reported. For the violating configs this is only
the prefix explored before the counterexample — not the size of the reachable
space.

| Config | Expectation | Observed | gen / distinct | ✓ |
|---|---|---|---|---|
| `StreamBuffer` | all hold | all hold | 66 017 / 17 949 | ✓ |
| `StreamBuffer_Eager` | violates `NoSilentLoss` | same | 43 / 37 | ✓ |
| `StreamBuffer_EagerClear` | violates `NoSilentLoss` | same | 43 / 37 | ✓ |
| `StreamBuffer_LateOnly` | violates `LateDeltaSurfaced` | same | 208 / 160 | ✓ |
| `StreamBuffer_EagerLateOnly` | all hold | all hold | 104 629 / 28 189 | ✓ |
| `StreamBuffer_DropLate` | violates `NoSilentLoss` | same | 208 / 160 | ✓ |
| `StreamBuffer_Concat` | violates `NoDuplicateToken` | same | 209 / 161 | ✓ |
| `StreamBuffer_DupNotify` | violates `BlockOnce` | same | 18 / 15 | ✓ |
| `ApprovalGate` | all hold | all hold | 7 739 / 2 420 | ✓ |
| `ApprovalGate_TypedBatch` | all hold | all hold | 12 406 / 3 872 | ✓ |
| `ApprovalGate_TypedBatch_Narrow` | violates `DestructiveNeverBatched` | same | 12 / 12 | ✓ |
| `ApprovalGate_FlatEnter` | violates `DestructiveOnlyViaTyped` | same | 86 / 64 | ✓ |
| `ApprovalGate_ExpiryAllows` | violates `ExpiryDenies` | same | 2 / 2 | ✓ |
| `ApprovalGate_OpenReentry` | violates `NoDoubleSubmit` | same | 22 / 21 | ✓ |
| `ApprovalGate_FlatBatch` | violates `DestructiveOnlyViaTyped` | same | 125 / 81 | ✓ |
| `ApprovalGate_ReachBatch` | violates `NoWriteBatchEver` | same | 11 / 11 | ✓ |
| `ApprovalGate_ReachBatchTyped` | violates `NoDestructiveBatchEver` | same | 12 / 12 | ✓ |
| `ApprovalGate_ReachEnter` | violates `NoEnterEver` | same | 6 / 6 | ✓ |
| `CacheCoherence` | all hold | all hold | 18 789 / 3 100 | ✓ |
| `CacheCoherence_LateResponse` | violates `CacheAgreesWithTruth` | same | 160 / 100 | ✓ |
| `CacheCoherence_LateOnly` | violates `OneBodyPerKey` | same | 1 788 / 691 | ✓ |
| `CacheCoherence_Rebase` | violates `CacheAgreesWithTruth` | same | 669 / 363 | ✓ |
| `CacheCoherence_RebaseImmutable` | all hold | all hold | 27 627 / 5 020 | ✓ |
| `CacheCoherence_FollowHead` | violates `PinnedStaysPinned` | same | 403 / 206 | ✓ |
| `CacheCoherence_StaleProbe_Rebase` | violates `StaleEntry…` | same | 669 / 363 | ✓ |
| `CacheCoherence_StaleProbe_LateResponse` | violates `StaleEntry…` | same | 160 / 100 | ✓ |

All 26 produced their declared outcome. The `Reach*` configs are **non-vacuity
probes**: they deny a reachability claim, so a violation is the pass. Without
them, `DestructiveNeverBatched` holding would be indistinguishable from
batching never happening at all.

---

## 1. `StreamBuffer` — what modelled cleanly

The streaming path modelled well, better than expected, because the doc contains
an unexamined word. §8.1 says:

> on `context.event_appended` the buffer is **atomically swapped** for the
> committed event

But §2 says every notification except `stream.delta` carries "ids + HLC only,
**never payloads**". So at the instant `event_appended(b)` arrives the client
*does not have* the committed text. The swap cannot be atomic across those two
channels; it is necessarily at least two transitions with a network round trip
in between, and `stream.delta` keeps arriving across that gap.

The model found that "atomic" is doing work it cannot do, and that the real
requirement is three separate obligations:

1. **hold** — keep rendering the live buffer until the body lands (do not clear
   at notify time);
2. **compare** — when the body arrives, check whether the stream ran past it;
3. **flag** — if it did, raise the gap/refetch marker rather than silently
   dropping the extra tokens.

`Rendered` is a single declarative function of `(body known?, buffer, policy)`,
so each policy is a constant, not a branch scattered through the actions. The
rendering function *is* the bug surface, which is why it is the only place the
policies appear.

The sharpest result is the `eager` vs. `eagerClear` pair:

| | `LateDeltaSurfaced` | why |
|---|---|---|
| `hold` | holds | buffer retained; the gap is detectable |
| `eager` (stop rendering, keep the record) | **holds** | the evidence survives; only the pixels flash |
| `eagerClear` (drop the record — the literal reading of "swapped for") | **fails** | the evidence needed to *notice* the gap was deleted by the swap itself |

That is the honest version of the property: a swap that discards the buffer
cannot be honest even in principle, because the information required to detect
its own dishonesty is gone. `eagerClear` cannot be repaired by better rendering;
only by not discarding the record.

Counterexample for `LateDeltaSurfaced` under `eagerClear` (verbatim — token 1 is
painted, the commit arrives, the record is cleared, the body comes back empty,
and no marker is raised):

```
State 3: streamed = b1 :> <<1>>, notified = b1 :> FALSE   \* token 1 painted
State 4: streamed = b1 :> <<>>, notified = b1 :> TRUE,
         forgot = b1 :> TRUE, committed = <<b1>>          \* record discarded
State 5: body = b1 :> 0, seen = b1 :> {1}, flagged = FALSE
                                                          \* seen ≠ rendered,
                                                          \* and nothing says so
```

## 2. `ApprovalGate` — what modelled cleanly, and the doc contradiction

§7.1–§7.3 reduce to a small honest state machine: `pending → {approving,
rejecting} → {approved, denied}`, plus expiry. Provenance is a ghost (`how`), so
the safety claims are about *which route* reached `approved`, not the final
state — four different paths can produce `approved` and only some are
acceptable.

Checked as predicates over that machine:

- **a** `DestructiveOnlyViaTyped` — destructive reaches approved only via a
  typed path. Fails under `EnterPolicy = "flat"`, i.e. if the tier check lives in
  a classname/onClick instead of the reducer.
- **b** `ExpiryDenies` — expiry resolves to denied. Fails under
  `ExpiryPolicy = "allow"`; catches the `setTimeout` that hides the card without
  resolving the ticket.
- **c** `NoDoubleSubmit` / `NoDoubleDecision` — the `Approving…` state actually
  gates re-entry. Fails under `ReentryGuard = "open"`, i.e. an in-place
  "Approving…" label with a live button behind it.
- **d** `BatchNeverDestructive` — no same-tier batch carries a destructive
  ticket.

### Finding: §7.2 contradicts itself

> Destructive tickets are always listed **alone**, never in a batch.
>
> `Approve all visible` requires typed confirmation **if the selection contains
> any `is_reversible = 0`** op or any `tainted_private = 1` session.

Both sentences sit in the *same paragraph* of
[`docs/engineering/frontend.md`](../../docs/engineering/frontend.md) §7.2, and they cannot both be
true. The first forbids destructive batches outright; the second explicitly
contemplates one, gated by typing. The model checks both readings rather than
silently picking one:

- `ApprovalGate.cfg` (`BatchPolicy = "exclude"`) satisfies both `(a)` and the
  narrow `DestructiveNeverBatched`;
- `ApprovalGate_TypedBatch.cfg` (`BatchPolicy = "typed"`) satisfies `(a)` but
  **violates** `DestructiveNeverBatched`.

TLA+ cannot decide which sentence is intended. What it can do — and did — is
make the ambiguity impossible to overlook. That is a documentation defect found
by modelling, and it is the single cheapest win in this directory.

---

## 3. Negative findings — what resisted modelling and why

These matter as much as the passes. Each is a case where the answer is "TLA+ is
the wrong tool for this claim", not "the model needs more work".

### 3.1 `followLive` is not a state-machine property (§4.2)

`followLive` is defined by scroll position: scrolling up flips it off, a "jump
to live" chip appears, token growth uses `overflow-anchor` and a `ResizeObserver`
bottom pin. The only protocol-shaped statement available is
"`pinnedSeq === max(seq)` implies autoscroll", which is a tautology about one
boolean. Everything that can actually go wrong — the view yanking, the chip
appearing a frame late, `overflow-anchor` fighting `ResizeObserver` — is a
layout-timing problem in a real browser, invisible to a state-transition model.
**No spec written.** This is a rendering/perception concern; the honest tool is
a Playwright test asserting scroll offset stability, not a finite-state model.

### 3.2 "no layout shift" is only approximated by "no token retracted"

`NoSilentLoss` says text the user has seen either stays on screen or is admitted
by a gap marker. That is a **proxy** for no-layout-shift, not the property. A
swap could satisfy it exactly and still move the page: same tokens, different
line wrapping, or the marker's own height pushing the block down. The proxy is
worth having (it catches the three real failure modes), but it should not be
reported as proving the visual claim. Pixel stability is not expressible here.

### 3.3 Two of §7's three defences are unmodellable

§7.2's defence against muscle memory is: *different colour*, *different dialog
shape*, *typed token*, plus "shape change breaks muscle memory". Only the third
is a state-machine property. Colour and shape are not state; "breaks muscle
memory" is a claim about human motor behaviour. The model can prove that the
typed path is the only route to `approved` — it cannot say anything about
whether a user reaches the red button by habit. The doc treats all three as
equivalent defences; they are not, and only one of them is auditable.

### 3.4 `CacheCoherence` mostly argues against itself

`CacheCoherence.tla` modelled cleanly mechanically, and its intended config
passes. But its most important result is a **negative** one about the design's
trust structure, plus a disproved prediction of mine (below). The property that
matters — "a snapId-keyed entry is never wrong" — is not a frontend property at
all. It is the `snapshots` append-only contract, already modelled by
`spec/Spec_Authority.tla` and the schema's triggers. Re-proving it here would
duplicate the backend owner's work.

### 3.5 The failed prediction — the interesting result

I expected to show that a *backend rebase* (an id silently re-bound to a
different tree) is invisible to client bookkeeping, while a *client mis-keying*
bug (a late response stored under the current head instead of the key it was
fetched with) leaves two bodies under one key and is therefore detectable. So I
wrote `StaleEntryIsAlwaysDoubleWritten` expecting it to fail under `rebase` and
**hold** under `store`.

It fails under **both**. The reasoning was wrong: under the mis-keying bug a key
also ends up holding exactly one body — one that was never fetched for it. From
the cache's own point of view, "one write, wrong content" is the same in both
cases. The trace shows it directly:

```
State 4: resp = s0 :> "T0", s1 :> "T1"          \* two fetches in flight
State 5: Store(s0) → cache = s1 :> "T0"         \* keyed under head (s1)
         stored  = s1 :> {"T0"}
State 6: Store(s1) → cache = s1 :> "T1"
         stored  = s1 :> {"T0", "T1"}           \* now double-written
```

The conclusion is stronger than the one I set out to prove: **no cache-local
invariant can distinguish these two causes.** `OneBodyPerKey` detects
double-writing, which is a strictly narrower bug than staleness. §5.1's
"permanently cacheable, never invalidated" therefore rests entirely on a backend
contract the frontend has no way to verify, and a violation of that contract
degrades silently — the client shows a confidently-rendered wrong tree under an
immutable-looking address. The mitigation is not client-side; it is that
`snapshots` must be genuinely append-only, which is the other agent's spec.

Two modelling defects the checker caught in my own specs are worth recording
because they mirror real bug classes:

- `ReentryGuard` was **dead code**: my `Live` predicate already required
  `pending`, so the knob could never fire and the "open" config passed. A safety
  guard that cannot fire is the same shape as a real dead guard.
- Expiry resolved tickets without recording provenance, tripping
  `ProvenanceRecorded` — an unrecorded resolution path, which is exactly the
  audit-trail hole §7.3 is trying to avoid.

---

## 4. Verdict: does TLA+ earn its keep for frontend work here?

**Conditionally yes — for the two specs with a real state machine, and no for
the rest.**

Earns its keep:

- **`StreamBuffer`.** Highest value. It converted a word in the doc ("atomically
  swapped") into three checkable obligations, proved that the literal reading
  (`eagerClear`) cannot satisfy honesty even in principle, and separated "the
  pixels flash" from "the evidence is destroyed" — a distinction nobody would
  have written down without being forced to. Directly actionable: retain the
  buffer past the notify, and compare against the body on arrival.
- **`ApprovalGate`.** Found a self-contradiction in §7.2 that no amount of
  code review would surface, because both sentences are individually reasonable
  and they sit in different paragraphs. Also converted four rhetorical defences
  into four predicates, and showed that one of the four (`Enter` ignoring
  destructive cards) is a single mis-placed `if` away from being bypassed.

Does not earn its keep:

- **Scroll, follow-live, layout stability, colour/shape.** Not state machines.
  `followLive` and `overflow-anchor` belong in browser tests; the visual half of
  §7's gate belongs in a design review with the invariant written in prose.
- **Cache immutability.** The interesting property is backend-side and already
  owned elsewhere. Keeping `CacheCoherence.tla` is defensible mainly as
  documentation of *why* the frontend is allowed to cache forever — the
  dependency is worth stating explicitly even though the proof lives in the
  backend spec.

The cost was one afternoon for roughly 1 300 lines of spec-plus-config, and the
yield is: three genuinely load-bearing design claims made explicit, one
documentation contradiction, one disproved assumption of mine, and a clear list
of what *not* to model. For the streaming and approval paths — the two places
where the UI owns a real distributed-protocol-shaped obligation — that is a good
trade. For the rest of the frontend, the honest answer is that the valuable
properties are perceptual, browser-timing, or backend-owned, and a state
machine has nothing to say about any of them.

## 5. Scope and non-goals

Nothing outside `spec/ui/` was modified. `spec/tools/tla2tools.jar` is used as a
shared binary and not copied; `spec/README.md` and the backend specs were read
only. The models use small finite domains (`2` blocks × `3` tokens, `3` tickets,
`3` snapshots × `3` trees) — enough to expose every property here, far too small
to establish anything about scale, which was never the question.
