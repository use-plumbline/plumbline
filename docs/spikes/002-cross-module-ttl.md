# Spike 002 — the cross-module TTL blind spot

**Status:** closed. **Recommendation: do not fix it yet**, and say so in
`non-goals.md` instead.
**Measured:** against the twelve-repository corpus; the finding itself dates
from the session-5 classification pass.

## The question

`missing-ttl-extension` has one false positive in 15 findings — 93% precision.
The false positive is
`private-payments/contracts/public-key-registry/src/lib.rs:274`, and its
recorded verdict is specific:

> line 275 calls `soroban_utils::extend_persistent` on the same key; the
> extension is one line below the write but in another crate, so the
> single-file analysis cannot see it

A write on line 274, its TTL extension on line 275, and Plumbline reports the
write as unextended. It is the most embarrassing-looking false positive in the
corpus. The question is whether that justifies cross-file analysis.

## Why the obvious fix is wrong

`soroban-utils` exports three functions:

```
extend_instance    extend_persistent    extend_contract
```

They are not interchangeable. **Being able to say which one a contract calls is
the entire question**, and a fix that searched the workspace for the substring
`extend` would not be able to.

Three other findings in the same repository are genuine *because* of that
distinction:

| File | Calls | Verdict |
| --- | --- | --- |
| `pool/src/pool.rs` | `extend_contract`, `extend_instance` | true positive |
| `pool-gvk/src/pool_gvk.rs` | `extend_contract`, `extend_instance` | true positive |
| `asp-non-membership` | `extend_instance` only | true positive |

None of them calls `extend_persistent`. Their persistent entries really are
never extended, which is exactly what the rule says.

So the naive cross-module fix **turns three true positives into silence to
remove one false positive.** That is the measured trade, and it is the wrong
direction.

## What a correct fix would need

Not "does the workspace mention `extend`" but:

1. Resolve `soroban_utils::extend_persistent` to a definition in another
   crate — a path the single-file analysis has no way to follow.
2. Determine that the *storage class* it extends is persistent, not instance
   or contract.
3. Determine that the *key* it extends is the key that was written.

Step 3 is the one that makes this expensive. Without it, a contract that
extends key A and writes key B reads as covered. With it, this stops being a
syntactic rule and becomes dataflow across crate boundaries, which is the thing
[non-goals.md](../non-goals.md) says Plumbline is not.

## The recommendation

**Leave it. Report it honestly instead.**

Three reasons, in order of weight:

1. **The trade is measured and negative.** One false positive removed, three
   true positives lost, on the only corpus evidence that exists. A cross-file
   pass that is wrong is worse than a single-file pass that is honest about its
   scope, because the failure mode is silence and silence reads as
   reassurance.
2. **n=1.** One false positive in one repository is not enough evidence to
   justify a change to the engine's analysis model. It is enough to justify
   writing it down.
3. **It is already written down.** [non-goals.md](../non-goals.md) names this
   finding, by file and line, under "It analyses one file at a time", with what
   would have to change to reconsider.

## What would reopen this

The trade reversing on a larger corpus — that is, cross-crate TTL helpers
appearing often enough that the false positives outnumber the true positives
the naive fix would cost. That needs **measurement, not argument**:

- Add repositories that use a shared TTL helper crate to
  [`corpus/repos.txt`](../../corpus/repos.txt).
- Count how many `missing-ttl-extension` findings are cross-module false
  positives versus genuine.
- Reopen when the ratio inverts.

Note that `corpus/repos.txt` is maintainer-owned, so that expansion is a
deliberate act rather than something that happens by accident — which is the
right shape for a change that would move a published precision figure.

## A cheaper partial fix, rejected

Reporting the finding with lower confidence when the file imports a module
whose name contains `ttl` or `extend` was considered and rejected. It would
suppress the one false positive and also suppress the three true positives,
since all four files import the same crate. It only looks cheaper because it
does not distinguish the three functions either.
