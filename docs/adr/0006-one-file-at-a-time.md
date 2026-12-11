# ADR-0006 — rules see one file at a time

**Status:** accepted, with a measured cost. **Date:** 2026-08 (recorded
2026-12-11).

## Context

Soroban contracts are Rust crates, often several in a workspace, and they share
helpers. A rule that wants to know "is this storage write ever TTL-extended"
would like to look across the workspace.

## Decision

`rule.Context` is **one parsed source file**. A rule holds no state between
files and never sees another file's tree. The engine builds one `Context` per
file and hands the same value to every rule, so parsing happens once.

Where a rule needs to follow a call, it follows it **within the file**:
[`rule.LocalFns`](../../internal/rule/ast.go) gives every function in the file
by name, and `missing-auth` and `missing-reinit-guard` use it for a one-hop
lookup. One hop, not recursion — a guard that needs two hops to find its
storage read is far enough from the idiom that a human should look at it.

## Consequences

**Rules are independent and cheap.** Any order, any parallelism, one fixture
each. A rule is reviewable in isolation because its entire input is one file.

**One-hop call following is enough for real code.** It is what stops
`missing-reinit-guard` from reporting `scout-soroban-examples/governance` and
`payment-channel`, both of which guard with
`if Self::get_state(env).is_ok() { return Err(AlreadyInitialized) }` — and
CoinFabrik's audit of that codebase records the corresponding issue as
Resolved, so without the hop the rule would be contradicting a professional
audit that had already been satisfied.

**The cost is measured, not hypothetical.** Two blind spots, both recorded:

| Blind spot | Evidence |
| --- | --- |
| cross-crate TTL helper | 1 false positive in `missing-ttl-extension`; a naive fix costs 3 true positives ([spike 002](../spikes/002-cross-module-ttl.md)) |
| unresolved types from struct fields and function returns | 20 of 21 `unchecked-arithmetic` false positives ([spike 001](../spikes/001-unchecked-arithmetic-precision.md)) |

Spike 001 is the important one for this ADR, because it shows the second cost
is **not inherent to the decision.** Both the struct field and the local
function's return type are declared *in the same file*; the resolver simply
stops before reading them. That is fixable without crossing a file boundary.

So one of the two measured costs of this ADR is really a cost of an incomplete
implementation of it.

## Alternatives

**Workspace-wide analysis.** Rejected for now on measurement: see spike 002.
A cross-file pass that is wrong is worse than a single-file pass that is honest
about its scope, because the failure mode is silence and silence reads as
reassurance.

**Two passes — gather, then check.** Not rejected on principle, and it is the
shape a future cross-file rule would need. It is not justified by n=1.

## Revisiting this

[non-goals.md](../non-goals.md) states the condition: the trade reversing on a
larger corpus. That needs repositories added to `corpus/repos.txt` and the
ratio recounted, not an argument.
