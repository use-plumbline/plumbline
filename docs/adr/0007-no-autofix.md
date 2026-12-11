# ADR-0007 — Plumbline does not fix anything

**Status:** accepted. **Date:** 2026-08 (recorded 2026-12-11).

## Context

Linters commonly offer `--fix`. Plumbline's findings often have an obvious
textual remedy: wrap an expression in `checked_add`, add a `require_auth` call,
add a `contractmeta!`.

## Decision

There is no `--fix` and no autofix mode. Every finding names a remedy in
`Meta.Fix`, and a person applies it.

## Consequences

**An authorization check Plumbline inserted is an authorization check nobody
decided on.** `missing-auth` can tell that a state-mutating entry point has no
auth on any path. It cannot tell *whose* consent the operation needs — the
admin loaded from storage, the `from` argument, a specific signer set. That is
the actual design question, and the rule's own `Meta.Fix` says to authorize
"the admin from storage, not an address the caller supplied", which is advice a
tool cannot safely apply on someone's behalf.

An autofix that answered it wrongly would do so **confidently and silently**,
in a contract that holds funds. The worst outcome is not an unfixed defect; it
is a fix that looks like a fix.

**`unchecked-arithmetic` is the clearest case.** `checked_sub` returns an
`Option`, so the fix is not textual at all — it forces a decision about what
happens on overflow: return a contract error, saturate, or panic. Three
different correct answers with different on-chain consequences.

**The cost is real.** For a project with 149 `contractmeta-missing` findings,
`--fix` would genuinely save time, and that is the one rule where the remedy
carries no security judgement. It is not enough to build the machinery for, and
building it for one rule would create pressure to extend it to the others.

## Alternatives

**Autofix for the mechanical rules only.** Not rejected forever —
[non-goals.md](../non-goals.md) records the condition: a rule class where the
fix is genuinely mechanical and carries no security judgement. None of the
current six qualifies, `contractmeta-missing` being the only near miss and the
one that may ship default-off anyway ([spike 003](../spikes/003-contractmeta-default-off.md)).

**Print a suggested patch without applying it.** Plausible and still open. The
GitHub annotation format supports suggestions. It was not done because
`Meta.Fix` already carries the remedy in prose, and prose can say "whose
consent" where a patch cannot.
