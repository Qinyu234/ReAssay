# Destructive Update

Status: active design and implementation maintenance rule.

## Decision

When a function, component, type, or test changes semantically, delete and
rewrite the whole unit. Do not patch fragments or preserve obsolete behavior
with compatibility branches.

## Reason

Layered patches hide state transitions, duplicate authority, and make the UI
look newer while retaining old assumptions. Whole-unit rewrites keep hierarchy,
state, and interaction coherent with the current design contract.

## Execution

1. Identify the complete unit and every caller.
2. Rewrite the unit around the current contract.
3. Update callers, tests, and documentation in the same pass.
4. Delete obsolete branches, fallbacks, and visual states.
5. Audit the diff for mixed old/new behavior.

## Verification

A completed change has one authoritative implementation, no dead compatibility
path, and evidence that the rewritten unit satisfies the current desktop and
phone design gates.
