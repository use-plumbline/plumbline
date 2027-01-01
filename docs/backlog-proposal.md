# Backlog proposal

Five proposed issues, taken from the hand verdicts in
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
- The `u32` accumulator in `alloc` (issue #33), a product of two constants, the four one-shot guard shapes and
  `.or(Some(0)).unwrap()`: fixed on 2026-12-30.
- A TTL extension in another crate: [spike 002](spikes/002-cross-module-ttl.md) and [`docs/non-goals.md`](non-goals.md).

## Rule precision

### 1. `missing-auth`: mock contracts deployed only by tests
Labels: `false-positive`, `docs`, `good-first-issue`. Difficulty: easy.
`mocks/mock-pool/src/lib.rs:31` and `mocks/moderc3156/src/lib.rs:15` (`blend-contracts-v2` pin) are mocks deployed only by
tests. `exclude` already exists in `.plumbline.toml` ([`docs/configuration.md`](configuration.md)). Done when:
`docs/configuration.md` shows a mocks example, and a test shows an excluded path produces no finding.

## Undecidable findings

### 2. `missing-auth`: Merkle-proof authorization
Labels: `design`, `docs`. Difficulty: medium.
`examples/merkle-voting/src/contract.rs:57` (`stellar-contracts` pin) and
`merkle_distribution/src/lib.rs:79` (`soroban-examples` pin): authorization may be established by the Merkle
proof, which a syntactic rule cannot evaluate. Done when: a short decision record says whether Plumbline reports,
stays silent, or asks for an explicit suppression, and `docs/wrong-finding.md` links to it.

### 3. `missing-auth`: delegated confirmation
Labels: `design`, `docs`. Difficulty: medium.
`multisig/src/lib.rs:331` (`scout-soroban-examples` pin): execution is gated on confirmations gathered by earlier
authorized calls. Done when: the same decision record as the previous issue covers it, with the finding's classification note
updated to point to it.

## Contributor surface

### 4. Show per-rule precision in the README
Labels: `docs`, `good-first-issue`. Difficulty: easy.
The README does not show the table above; only `docs/corpus-run.md` does. Done when: the README links to the table and
states the corpus size and pin, and `make corpus-classify` still passes.

### 5. A fixture for every classified false positive
Labels: `testing`, `needs-fixture`. Difficulty: medium.
Check which classified false positives already have a fixture under `testdata/rules/` and list the rest in the
issue. Done when: every false positive that a rule fix addresses has a fixture, and the list of those that do not is
in the issue with a reason each.

## Maintainer decisions, not contributor issues
- Which release carries the six rules. `v0.1.0` ships three; `main` has six.
- How the rule fixes here are released. Each makes a rule report fewer findings, which
  [`RELEASING.md`](../RELEASING.md) counts as a patch, but the six rules themselves need a minor release first.
