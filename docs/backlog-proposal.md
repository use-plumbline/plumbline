# Backlog proposal

Eight proposed issues, taken from the hand verdicts in
[`corpus/classification.tsv`](../corpus/classification.tsv) rather than invented. Each names the finding it comes from.
Nothing here is filed yet; a maintainer reads each one again before filing it.

How to work any of these: follow [`docs/wrong-finding.md`](wrong-finding.md) and [`docs/adding-a-rule.md`](adding-a-rule.md).
A fix to a rule is only done when it adds a fixture under `testdata/rules/`, shows the corpus numbers before and after
(`make corpus`, `make corpus-classify`), and says what the narrowing could now miss. Files under the maintainer-owned
paths ([`docs/maintainer-owned-areas.md`](maintainer-owned-areas.md)) are changed by a maintainer.

Current per-rule numbers are in [`docs/corpus-run.md`](corpus-run.md), and are not copied here so they cannot go stale.

Left out on purpose, because the repository already answers them:

- `u32` struct fields in `unchecked-arithmetic`: [spike 001](spikes/001-unchecked-arithmetic-precision.md), done in
  pull request 36.
- The `u32` accumulator in `alloc`: already issue #33.
- A product of two constants: spike 001 says it is not worth the machinery.
- A TTL extension in another crate: [spike 002](spikes/002-cross-module-ttl.md) and [`docs/non-goals.md`](non-goals.md).

## Rule precision

### 1. `missing-auth`: recognise `!x.get(..).is_none()` as a one-shot guard
Labels: `rule-fix`, `false-positive`, `needs-fixture`. Difficulty: medium.
`amm/src/lib.rs:83` and `multi-contract-caller/caller/src/lib.rs:72` (`scout-soroban-examples` pin) guard initialization with
`!get(..).is_none()`, which the rule does not recognise as a guard. Done when: both shapes are fixtures that report
nothing, and a function with no guard still reports.

### 2. `missing-auth`: follow a `helper().is_ok()` guard
Labels: `rule-fix`, `false-positive`, `needs-fixture`. Difficulty: hard.
`governance/governance/src/lib.rs:70` and `multisig/src/lib.rs:102` gate on `helper().is_ok()`, which the rule does not
follow. The rule reads one file at a time (ADR 0006), so decide how far it may follow a helper in the same file. Done
when: the decision is written in the issue, with a fixture for the same-file helper and one that proves a helper in
another file is still not followed.

### 3. `missing-auth`: mock contracts deployed only by tests
Labels: `false-positive`, `docs`, `good-first-issue`. Difficulty: easy.
`mocks/mock-pool/src/lib.rs:31` and `mocks/moderc3156/src/lib.rs:15` (`blend-contracts-v2` pin) are mocks deployed only by
tests. `exclude` already exists in `.plumbline.toml` ([`docs/configuration.md`](configuration.md)). Done when:
`docs/configuration.md` shows a mocks example, and a test shows an excluded path produces no finding.

### 4. `panic-in-contract`: `.or(Some(0)).unwrap()` cannot abort
Labels: `rule-fix`, `false-positive`, `good-first-issue`. Difficulty: easy.
`multi-contract-caller/storage/src/lib.rs:20` (`scout-soroban-examples` pin). Done when: a fixture for that shape reports
nothing and a bare `.unwrap()` on an `Option` still reports.

## Undecidable findings

### 5. `missing-auth`: Merkle-proof authorization
Labels: `design`, `docs`. Difficulty: medium.
`examples/merkle-voting/src/contract.rs:57` (`stellar-contracts` pin): authorization may be established by the Merkle
proof, which a syntactic rule cannot evaluate. Done when: a short decision record says whether Plumbline reports,
stays silent, or asks for an explicit suppression, and `docs/wrong-finding.md` links to it.

### 6. `missing-auth`: delegated confirmation
Labels: `design`, `docs`. Difficulty: medium.
`multisig/src/lib.rs:331` (`scout-soroban-examples` pin): execution is gated on confirmations gathered by earlier
authorized calls. Done when: the same decision record as the previous issue covers it, with the finding's classification note
updated to point to it.

## Contributor surface

### 7. Show per-rule precision in the README
Labels: `docs`, `good-first-issue`. Difficulty: easy.
The README does not show the table above; only `docs/corpus-run.md` does. Done when: the README links to the table and
states the corpus size and pin, and `make corpus-classify` still passes.

### 8. A fixture for every classified false positive
Labels: `testing`, `needs-fixture`. Difficulty: medium.
Check which classified false positives already have a fixture under `testdata/rules/` and list the rest in the
issue. Done when: every false positive that a rule fix addresses has a fixture, and the list of those that do not is
in the issue with a reason each.

## Maintainer decisions, not contributor issues
- Which release carries the six rules. `v0.1.0` ships three; `main` has six.
- How the rule fixes here are released. Each makes a rule report fewer findings, which
  [`RELEASING.md`](../RELEASING.md) counts as a patch, but the six rules themselves need a minor release first.
