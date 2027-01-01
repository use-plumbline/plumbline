# When Plumbline is wrong

Plumbline's output is an assertion about someone else's contract. It will
sometimes be wrong. This page is what happens then: how a wrong finding is
reported, what evidence settles it, who decides, and what the fix has to
include.

It is written down because the handling of a wrong finding is the part of a
static analyzer most likely to be done badly, and the failure is not the wrong
finding itself — it is what the project does next.

## The two ways to be wrong, and which is worse

**A false positive** reports a defect that is not there. It costs the reader
time, and more importantly it teaches them to ignore the tool. A tool people
ignore protects nothing.

**A false negative** stays quiet about a real defect. This is **worse**, because
a clean Plumbline run reads as reassurance, and nobody goes looking for the
finding that was not printed.

That asymmetry is the reason narrowing a rule is never free, and the reason
every narrowing in this repository is recorded with what it cost.

## Reporting one

Use the issue forms — [False positive](../.github/ISSUE_TEMPLATE/1-false-positive.yml)
or [Missed detection](../.github/ISSUE_TEMPLATE/2-missed-detection.yml). Each
ends in an explicit "what has to be true to close this", so you can tell
whether a fix actually fixed your case.

The field that matters is **why the code is correct**. Not "this is fine" —
name the thing Plumbline cannot see:

- the authorization on a path it did not follow
- the helper in another module
- the type that makes the arithmetic safe
- the guard shape it does not recognise

A false positive report without that is a bug report nobody can build a fixture
from, and a fixture is the only thing that stops the finding coming back.

A false positive is **not a security vulnerability**, and neither is a missed
detection. Both are ordinary issues and both are welcome. The
[security policy](../SECURITY.md) is for a vulnerability in Plumbline itself.

## What evidence settles it

In order of weight:

1. **The source, reduced.** The smallest valid Rust that still fires. If it can
   be reduced to something self-contained it becomes a fixture almost verbatim.
2. **The SDK, checked today.** Claims about `soroban-sdk` are verified against
   [docs.rs](https://docs.rs/soroban-sdk), not recalled. `missing-auth` does not
   treat `extend_ttl` as a state mutation because any account can extend any
   entry's TTL with `ExtendFootprintTTLOp` without the contract's involvement —
   a TTL bump carries no authority. Getting that wrong would have made the rule
   fire on every well-written contract.
3. **The corpus.** Twelve pinned repositories, 905 files. If the shape appears
   there, the argument is about a number rather than an opinion.
4. **An external audit.** `missing-reinit-guard` does not report
   `scout-soroban-examples/governance` because CoinFabrik's review of that
   codebase records the corresponding issue (IS-17, unrestricted initialize) as
   **Resolved**. A rule that contradicts a professional audit which has already
   been satisfied is making a claim it cannot support.

What does *not* settle it: that a rule's logic looks reasonable, that a
vulnerability class is real in the abstract, or that another ecosystem's linter
reports the same thing.

## The three outcomes

Not every wrong finding gets fixed, and saying so is part of being honest about
the tool.

### 1. Fixed, and pinned by a fixture

The normal outcome. The case goes into `testdata/rules/<rule>/pass.rs` with a
comment saying why it is not a finding, and the rule stops reporting it.

**The pass fixture is where a rule's precision is documented.**
[`testdata/rules/missing-auth/pass.rs`](../testdata/rules/missing-auth/pass.rs)
contains a constructor, a read-only getter, auth reached through a helper,
`require_auth_for_args`, and a TTL extension — each one a real false positive
cut before v0.1.0, each one something a careless rewrite would reintroduce.
That file is the rule's real specification.

Then `make corpus` is re-run, and **any change in the counts is stated.**
Narrowing a rule can remove true positives as well, and that trade gets decided
explicitly rather than discovered later.

### 2. Recorded as a known limitation

When the fix costs more than the finding. This is a real outcome, not a
dodge — but it has to be *measured*, and it has to be *published*.

The cross-crate TTL blind spot is the worked example.
`private-payments/.../lib.rs:274` writes persistent storage and line **275**
extends the TTL of that very key, through a helper in another crate. Plumbline
reports the write. It looks indefensible.

It is left alone because the naive fix — searching the workspace for `extend` —
would turn **three true positives into silence to remove one false positive**,
since `soroban-utils` exports `extend_instance`, `extend_persistent` and
`extend_contract` and three other findings are genuine precisely because the
contract calls the wrong one. The measurement is in
[spike 002](spikes/002-cross-module-ttl.md); the limitation is published in
[non-goals.md](non-goals.md) with what would reopen it.

A limitation recorded this way must name the file and line, state the trade in
numbers, and say what would change the answer.

### 3. Reverted

When a rule turns out to be wrong in a way a fixture cannot patch.

`missing-reinit-guard` was reverted once — merged in **#28**, reverted in
**#30** — after a heuristic called `writesPrivilegedKey` fired on ordinary
setters like `set_admin` and `update_config`. The heuristic checked whether a
`.set()` call's source text contained "Admin", "Owner" or "Config": a substring
match on a key enum variant, not evidence the function is an initializer. A
function named `set_admin` that writes `Admin` storage is a setter, not a setup
function.

The revert is recorded in the rule's own doc comment, so the next person to
widen it reads why it was narrowed.

## Who decides

**You**, if the fix is inside `rules/` and `testdata/`. That is the contributor
surface and the merge gate is set up to land it without ceremony.

**A maintainer**, if the fix needs something from `internal/rule/`,
`internal/syntax/` or `internal/engine/`, or if it moves
`corpus/baseline.txt` — which a narrowing usually does. That is
[blast radius, not gatekeeping](maintainer-owned-areas.md), and a hold prints
its reasons.

**Nobody unilaterally**, when the decision is about defaults rather than
correctness. `contractmeta-missing` is correct on all 149 of its findings and
still wrong to ship on by default; that is a product decision and it is the
maintainer's ([spike 003](spikes/003-contractmeta-default-off.md)).

## The record so far

Four classes of false positive were found and fixed before v0.1.0, each now
pinned by a fixture:

| | Class | Findings | Root cause |
| --- | --- | --- | --- |
| 1 | test scaffolding | 44 | mocks are correct code; the engine now skips them |
| 2 | authorizing attribute macros | 6 | `#[only_owner]` expands into a `require_auth` |
| 3 | one-shot initializers | 2 | a `has(&k)` guard makes a function callable once |
| 4 | ledger arithmetic read as token arithmetic | 5 | `sequence() + n` is u32 TTL work, not a balance |

Three remain in the current corpus, hand-classified in
[`corpus/classification.tsv`](../corpus/classification.tsv):

| Rule | False positives | Cause |
| --- | --- | --- |
| `missing-auth` | 2 | test-only mocks in a directory named `mocks/`, which a project can [exclude](configuration.md#exclude) |
| `missing-ttl-extension` | 1 | the cross-crate helper, [spike 002](spikes/002-cross-module-ttl.md) |

Seven more were fixed on 2026-12-30, each pinned by a fixture: four one-shot
guards written as a read, a `u32` total typed only by its function's signature, a
product of two constants, and an `unwrap` on `.or(Some(..))`.

Three further findings are classified **undecidable** rather than forced into
true or false: one where execution is gated on confirmations gathered by
earlier authorized calls, and two where authorization may be established by a
Merkle proof. All are excluded from the precision denominator and counted
anyway, because a syntactic rule genuinely cannot evaluate them and pretending
otherwise would flatter the numbers.

**Class 4 is narrowed, not closed.** SDK accessors were fixed before v0.1.0, and
struct fields and local function returns on 2026-12-25, which removed 19 false
positives and no true ones. A `u32` whose type the file does not state is still
reported. A class of false positive can be narrowed without being eliminated,
and saying which is the point of keeping this list.

## One reviewer, no second opinion

All 318 corpus findings were classified by one person. There is no second
opinion in the repository, and the verdicts are checked in precisely so they
can be argued with.

[`corpus/classification.tsv`](../corpus/classification.tsv) is deliberately
**not** maintainer-owned. Disagreeing with a verdict is a welcome contribution,
and `make corpus-classify` catches an inconsistent one.
