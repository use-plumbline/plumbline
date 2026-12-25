# Backlog proposal

Proposed issues for contributors, taken from the corpus classification rather than invented. Every number below comes from
[`corpus/classification.tsv`](../corpus/classification.tsv) (343 findings, each read against its source line) and the
per-rule table in [`docs/corpus-run.md`](corpus-run.md). Nothing here is filed yet; a maintainer files each one with the
labels shown after reading it again.

How to work any of these: follow [`docs/wrong-finding.md`](wrong-finding.md) and [`docs/adding-a-rule.md`](adding-a-rule.md).
A fix to a rule is only done when it adds a fixture under `testdata/rules/`, shows the corpus numbers before and after
(`make corpus`, `make corpus-classify`), and says what the narrowing could now miss. Files under the maintainer-owned
paths ([`docs/maintainer-owned-areas.md`](maintainer-owned-areas.md)) are changed by a maintainer.

Where the rules sit today, from `docs/corpus-run.md`:

| Rule | Findings | tp | fp | undecidable | Precision |
|---|---|---|---|---|---|
| `contractmeta-missing` | 149 | 149 | 0 | 0 | 100% (n=149) |
| `missing-auth` | 26 | 18 | 6 | 2 | 75% (n=24) |
| `missing-reinit-guard` | 4 | 4 | 0 | 0 | 100% (n=4) |
| `missing-ttl-extension` | 15 | 14 | 1 | 0 | 93% (n=15) |
| `panic-in-contract` | 90 | 89 | 1 | 0 | 99% (n=90) |
| `unchecked-arithmetic` | 59 | 38 | 21 | 0 | 64% (n=59) |

`unchecked-arithmetic` holds 21 of the 29 false positives, so issues 1 to 3 matter most.

## Rule precision

### 1. `unchecked-arithmetic`: do not flag `u32` counters and ids
Labels: `rule-fix`, `false-positive`, `needs-fixture`. Difficulty: medium.
The rule flags arithmetic on integers it takes to be token amounts. In the corpus, 19 findings are `u32` counters or ids
that cannot be token amounts: `multisig/src/lib.rs` lines 161, 173, 229, 241, 284, 315, 380, 386, 395, 409, 424;
`governance/governance/src/lib.rs` lines 124, 177, 179, 194, 197, 205 (twice); `governance/mock-contract/src/lib.rs`
line 31 (all in the `scout-soroban-examples` pin). Make the rule use the declared type where it is visible.
Done when: a fixture for a `u32` counter reports nothing, a fixture for an `i128` balance still reports, and the
corpus table shows the 19 findings gone with no true positive lost.

### 2. `unchecked-arithmetic`: type inferred from the return type
Labels: `rule-fix`, `false-positive`, `needs-fixture`. Difficulty: hard.
`alloc/src/lib.rs:18` (`soroban-examples` pin) is a `u32` accumulator whose type comes from the function's return type, not
from a visible annotation. Decide whether the rule can read it from the signature, or document that it cannot.
Done when: either a fixture proves the finding disappears, or `docs/non-goals.md` records why it stays and the
classification note links to it.

### 3. `unchecked-arithmetic`: product of two constants
Labels: `rule-fix`, `false-positive`, `good-first-issue`. Difficulty: easy.
`backstop/src/contract.rs:192` (`blend-contracts-v2` pin) multiplies two compile-time constants and cannot overflow at run
time. Done when: a fixture with two constants reports nothing and one with a runtime operand still reports.

### 4. `missing-auth`: recognise `!x.get(..).is_none()` as a one-shot guard
Labels: `rule-fix`, `false-positive`, `needs-fixture`. Difficulty: medium.
`amm/src/lib.rs:83` and `multi-contract-caller/caller/src/lib.rs:72` (`scout-soroban-examples` pin) guard initialization with
`!get(..).is_none()`, which the rule does not recognise as a guard. Done when: both shapes are fixtures that report
nothing, and a function with no guard still reports.

### 5. `missing-auth`: follow a `helper().is_ok()` guard
Labels: `rule-fix`, `false-positive`, `needs-fixture`. Difficulty: hard.
`governance/governance/src/lib.rs:70` and `multisig/src/lib.rs:102` gate on `helper().is_ok()`, which the rule does not
follow. The rule reads one file at a time (ADR 0006), so decide how far it may follow a helper in the same file. Done
when: the decision is written in the issue, with a fixture for the same-file helper and one that proves a helper in
another file is still not followed.

### 6. `missing-auth`: mock contracts deployed only by tests
Labels: `false-positive`, `docs`, `good-first-issue`. Difficulty: easy.
`mocks/mock-pool/src/lib.rs:31` and `mocks/moderc3156/src/lib.rs:15` (`blend-contracts-v2` pin) are mocks deployed only by
tests. `exclude` already exists in `.plumbline.toml` ([`docs/configuration.md`](configuration.md)). Done when:
`docs/configuration.md` shows a mocks example, and a test shows an excluded path produces no finding.

### 7. `panic-in-contract`: `.or(Some(0)).unwrap()` cannot abort
Labels: `rule-fix`, `false-positive`, `good-first-issue`. Difficulty: easy.
`multi-contract-caller/storage/src/lib.rs:20` (`scout-soroban-examples` pin). Done when: a fixture for that shape reports
nothing and a bare `.unwrap()` on an `Option` still reports.

### 8. `missing-ttl-extension`: extension in another crate
Labels: `docs`, `known-limitation`. Difficulty: easy.
`contracts/public-key-registry/src/lib.rs:274` (`private-payments` pin): line 275 calls
`soroban_utils::extend_persistent` on the same key, but in another crate, which the single-file analysis cannot see. Done
when: `docs/non-goals.md` or the rule's docs name this limit and show the `exclude` or suppression pattern that fits.

## Undecidable findings

### 9. `missing-auth`: Merkle-proof authorization
Labels: `design`, `docs`. Difficulty: medium.
`examples/merkle-voting/src/contract.rs:57` (`stellar-contracts` pin): authorization may be established by the Merkle
proof, which a syntactic rule cannot evaluate. Done when: a short decision record says whether Plumbline reports,
stays silent, or asks for an explicit suppression, and `docs/wrong-finding.md` links to it.

### 10. `missing-auth`: delegated confirmation
Labels: `design`, `docs`. Difficulty: medium.
`multisig/src/lib.rs:331` (`scout-soroban-examples` pin): execution is gated on confirmations gathered by earlier
authorized calls. Done when: the same decision record as issue 9 covers it, with the finding's classification note
updated to point to it.

## Contributor surface

### 11. Show per-rule precision in the README
Labels: `docs`, `good-first-issue`. Difficulty: easy.
The README does not show the table above; only `docs/corpus-run.md` does. Done when: the README links to the table and
states the corpus size and pin, and `make corpus-classify` still passes.

### 12. A fixture for every classified false positive
Labels: `testing`, `needs-fixture`. Difficulty: medium.
Of the 29 classified false positives, check which already have a fixture under `testdata/rules/` and list the rest in the
issue. Done when: every false positive that a rule fix addresses has a fixture, and the list of those that do not is
in the issue with a reason each.

## Maintainer decisions, not contributor issues
- Which release carries the six rules. `v0.1.0` ships three; `main` has six.
- How the rule fixes in issues 1 to 5 and 7 are released. Each makes a rule report fewer findings, which
  [`RELEASING.md`](../RELEASING.md) counts as a patch, but the six rules themselves need a minor release first.
