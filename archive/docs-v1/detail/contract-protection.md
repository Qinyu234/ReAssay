# Kernel contract · FS/SQL default protection and git integration

Updated 2026-11-16. Split out of [`../contract.md`](../contract.md) §9; the entry remains the contract index. This document is not a decision and does not schedule. Open items in [`../open-questions.md`](open-questions.md).

## 1. Protection installed

Source: user, 2026-11-15, "the default protection of FS/SQL—at least install the git integration (gitignore / attribute)". **Installed** repo-root `.gitattributes` / `.gitignore`; no code changed, no git commit.

| Surface | Location | Rule | Why |
|---|---|---|---|
| **Record chain** | `.gitattributes` | `**/events.jsonl binary -eol` (= `-text -diff -merge -eol`) | `seq` / `prev_hash` / `hash` are computed over **bytes on disk**; CRLF→LF normalization, textual diff, and three-way merge all rewrite bytes, and append-only history cannot be repaired. The original `* text=auto eol=lf` would treat the chain as text |
| **Scripts / tool definitions / instruction lists** | `.gitattributes` + `.gitignore` | source and scripts explicitly `text eol=lf`; `!scripts/**`, `!data/commands.json`, `!data/fs/tools/**` | the premise of "bring all scripts under FS/SQL protection" is that scripts are auditable and inside the protection domain; they must not be swallowed by ignore, nor drift to binary via auto detection |
| **Runtime state root (chain + protected content)** | `.gitignore` | `user/`, `.reassay/`, `*.reassay/`, `go/.world-*/` etc. are not committed | the chain and protected content are **runtime truth**, not source assets; git not touching them is the protection. Committing them "for backup" would make checkout / merge a second truth |

**Division of labor in one sentence**: git is only responsible for "**not rewriting the chain**" and "**not swallowing scripts**"; protected content is arbitrary `(path, bytes)` and cannot be enumerated by extension—excluding it via `.gitignore` and keeping it out of git's management is **not an omission**. Chain integrity / appendonly is still decided by `verify_chain` and [`F01`](../features/F01-event-store.md); git does not carry truth decisions.

## 2. task registration three checks (design, to be developed)

Whether full-chain checkpoints exist as declared, appendonly protection, and whether all scripts are inside the FS/SQL protection domain — falsifiable criteria in [`F15`](../features/F15-task-registry.md), undecided mechanism in `open-questions.md` group G. **The git rules in this section are not those three checks**: git is repository-level default protection, F15 is the gate check at the registration entry; the two do not replace each other.

The carrier and format of the checkpoint declaration (G1), granularity (G2), and the all-scripts definition (G3) are all undecided ⇒ do not smuggle in wire. User direction 2026-11-17: a checkpoint is a macro that is started after one round of checking by X, its result lands in a file, and it wakes the person working; reference LangGraph's state/node/checkpoint/interrupt.

## 3. C/C++ (forbidden)

User 2026-11-16: the codebase is not allowed to contain cpp. Do not connect the toolchain, do not reserve interfaces, do not change the `(path, bytes)` model. Registered in `open-questions.md` group H.
