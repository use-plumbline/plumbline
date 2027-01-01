# The corpus run

Plumbline's rules are only worth running if they stay quiet on correct code. The
only way to know that is to point them at contracts written by people who have
never heard of Plumbline, read every finding, and treat anything the rules got
wrong as a defect in the rules.

This document records what that produced: what was scanned, what fired, what was
wrong, and what is still unknown. It is written so that someone who does not
trust it can re-run it and check.

**Everything here is reproducible except where it says it is not.** Where a
number could not be verified, it says so rather than being filled in.

```sh
make corpus
```

---

## What was scanned

### This run — 2026-12-08

Plumbline `v0.1.0-32-g6631140` — a commit on `main`, not the released tag.
**`v0.1.0` ships three of these six rules**, so these numbers describe `main`
and not what `@v0.1.0` does. Six rules. Corpus pinned by commit in
[`corpus/repos.txt`](../corpus/repos.txt).

The pins were resolved on 2026-11-13 and the run was repeated on 2026-12-08.
The ten repositories measured the first time report the same per-repository
totals three and a half weeks later, to the finding — which is the only thing
pinning by commit is for, and the first time this document has been able to
say it of itself rather than of the v0.1.0 run.

| Repository | Commit | Why it is here | Files linted | Files matching `#[contract]` | Not analysed |
| --- | --- | --- | --- | --- | --- |
| [stellar/soroban-examples](https://github.com/stellar/soroban-examples) | `a1bf52c` | Reference and teaching material | 79 | 42 | 0 |
| [OpenZeppelin/stellar-contracts](https://github.com/OpenZeppelin/stellar-contracts) | `6ea3075` | Audited reference library and examples | 240 | 53 | 0 |
| [CoinFabrik/scout-soroban-examples](https://github.com/CoinFabrik/scout-soroban-examples) | `d977f97` | Examples with an independent security review | 22 | 13 | 0 |
| [blend-capital/blend-contracts-v2](https://github.com/blend-capital/blend-contracts-v2) | `0bf9b74` | Production lending protocol | 77 | 6 | 0 |
| [soroswap/core](https://github.com/soroswap/core) | `6eade00` | Production AMM, factory and router | 39 | 6 | 0 |
| [axelarnetwork/axelar-amplifier-stellar](https://github.com/axelarnetwork/axelar-amplifier-stellar) | `6bcf034` | Production cross-chain gateway | 94 | 18 | 0 |
| [xycloo/xycloans](https://github.com/xycloo/xycloans) | `d9a7ae1` | Flash loans and one-shot initialisers | 19 | 4 | 0 |
| [private-payments](https://github.com/silence-laboratories/private-payments) | `8b16f82` | Production privacy pools: ZK verifiers, a shared TTL crate | 263 | 12 | 0 |
| [trustless-work](https://github.com/TrustlessWork/trustless-work) | `f0b706e` | Production escrow | 15 | 1 | 0 |
| [script3/soroban-governor](https://github.com/script3/soroban-governor) | `a2ac6de` | **Control** — no error or warning expected | 29 | 3 | 0 |
| [kalepail/KALE-sc](https://github.com/kalepail/KALE-sc) | `96a0241` | **Control** — production, written without Plumbline | 15 | 1 | 0 |
| [litemint/litemint-soroban-contracts](https://github.com/litemint/litemint-soroban-contracts) | `d3cca96` | **Control** — zero findings of any kind expected | 13 | 2 | 0 |
| **Total** | | | **905** | **161** | **0** |

"Files linted" is after Plumbline's own exclusions: build output, `tests/`,
`test/`, `test.rs` and `tests.rs` are skipped, because the mock contracts in
them are never compiled into a deployed wasm. "Not analysed" counts files the
parser rejected. **It is zero, and it is in the CI baseline** — a file nobody
parsed is not a file the rules cleared, and the difference used to be invisible.

**The tables below were re-measured on 2026-12-30**, on the same pins, after
three rule changes that removed seven false positives. The only rows that moved
are the seven described under [`missing-auth`](#missing-auth--23-findings-18-true-positives),
[`unchecked-arithmetic`](#unchecked-arithmetic--38-findings-all-true-positives) and
[`panic-in-contract`](#panic-in-contract--89-findings-all-true-positives). On
2027-01-01 a fourth change closed a false negative and added one `missing-auth`
finding, [`merkle_distribution`](#the-three-the-rule-cannot-decide).

**Read the precision figures with that in mind.** The rules were corrected
against these twelve repositories and then measured on the same twelve, so
100% here means "every mistake found on this code has been fixed". It does not
estimate how often the rules are wrong on code nobody has pointed them at yet.

The three controls are the point of the expansion. A rule that is quiet only on
code written to be a teaching example has not been tested; a rule that is quiet
on Script3's governor, a production farming contract and Litemint's contracts
has taken a real hit. Three repositories are not a large sample, but for a rule
that claims to earn its noise they are the difference between an assertion and a
guess.

The balance has shifted with the corpus: 341 of 905 files are the three
reference repositories, 507 are the six production ones and 57 are the
controls. What the production repositories add is less the file count than six
different ways of structuring a contract workspace — including, in
`private-payments`, a shared TTL crate that turned out to matter. That is still
a narrower sample than it sounds and is [named as a limitation](#limitations).

### The v0.1.0 run — 2026-08-15

Recorded in commit [`b904e11`][b904e11] and
[`docs/sessions/2026-08-15-session-3.md`](sessions/2026-08-15-session-3.md).
**Quoted here, not independently re-verified** — see [what remains
uncertain](#what-remains-uncertain).

| Repository | Commit | Files | Errors | Warnings |
| --- | --- | --- | --- | --- |
| stellar/soroban-examples | **not recorded** | 78 | 9 | 85 |
| OpenZeppelin/stellar-contracts | **not recorded** | 240 | 4 | 19 |
| Four private working workspaces | **unrecoverable** | 66 | 0 | 7 |

No commit was pinned at the time, which is exactly why `corpus/repos.txt` now
exists. The four workspaces are unnamed in git history and cannot be identified,
so that row cannot be reproduced by anyone, including us.

### Does the old claim hold up?

The two public repositories from the v0.1.0 run were re-linted at the revisions
that run used, and again for this one:

| | 2026-08-15 | re-checked 2026-09-05 | 2026-11-13 |
| --- | --- | --- | --- |
| soroban-examples | 78 files, 9 errors, 85 warnings | 79 files, 9 errors, 86 warnings | 79 files, 9 errors, 144 findings |
| stellar-contracts | 240 files, 4 errors, 19 warnings | 240 files, 4 errors, 19 warnings | 240 files, 4 errors, 76 findings |
| `missing-auth` total | 13 | 13 | 26 (across ten repositories) |

The first two columns reproduce: one upstream file was added between August and
September, carrying one warning, and nothing else moved. The third column is a
different corpus, not a regression: the same files now meet four more rules and
seven more repositories. `missing-auth` is still 13 across those two
repositories, which is the number that matters for the old claim.

---

## What fired

Reference repositories first, then production, then the three controls.

| Rule | Severity | examples | OZ | scout | blend | soroswap | axelar | xycloans | priv-pay | trustless | governor | KALE | litemint | **Total** |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `contractmeta-missing` | note | 41 | 50 | 13 | 6 | 5 | 14 | 4 | 11 | 1 | 3 | 1 | 0 | **149** |
| `missing-auth` | error | 10 | 4 | 6 | 2 | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | **23** |
| `missing-reinit-guard` | warning | 1 | 0 | 1 | 0 | 0 | 0 | 2 | 0 | 0 | 0 | 0 | 0 | **4** |
| `missing-ttl-extension` | warning | 7 | 3 | 1 | 0 | 0 | 0 | 0 | 4 | 0 | 0 | 0 | 0 | **15** |
| `panic-in-contract` | warning | 57 | 17 | 10 | 0 | 2 | 0 | 1 | 2 | 0 | 0 | 0 | 0 | **89** |
| `unchecked-arithmetic` | warning | 28 | 2 | 5 | 2 | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | **38** |
| **Total** | | **144** | **76** | **36** | **10** | **7** | **14** | **9** | **17** | **1** | **3** | **1** | **0** | **318** |

This table is printed by `./corpus/classify.sh`, which reads the same summary
the counts come from, so it can be diffed against the tool rather than trusted.

**The controls held.** Litemint reports nothing at all. The governor and KALE
report only `contractmeta-missing`; no error and no warning fires on any of the
three. That is the outcome a control is for, and none of them produced a
surprise.

Two of the production repositories are quieter than their size suggests.
`axelar-stellar` is 94 files and reports 14 findings, all of them
`contractmeta-missing`. `trustless-work` is 15 files and reports one. Neither
is evidence that those contracts are correct; it is evidence about what these
six rules look for, which is a much smaller claim.

---

## How the findings were classified

**Every finding in the table above was read against its source line.** There is
no sampling this run. The verdict for each one is in
[`corpus/classification.tsv`](../corpus/classification.tsv): 318 rows, one per
finding, with the repository, rule, file, line and a note for anything that is
not a true positive.

`make corpus-classify` checks that the file covers every finding the tool
reported and nothing else, and fails if it does not. That check exists because
this document has already fallen behind once: two pins were added, eighteen
findings appeared, the classification stayed at 325, and the published
precision was quietly being computed over a classification that no longer
covered the corpus.

| Verdict | Meaning |
| --- | --- |
| `tp` | The rule's claim about this code is correct. |
| `fp` | The rule is wrong about this code: the finding is not what the rule says it is. |
| `undecidable` | The claim is factually correct, but whether the absent check is a defect depends on a threat model a syntactic rule cannot see. |

Precision below is `tp / (tp + fp)`. Undecidable findings are reported
separately and **excluded from the denominator**, because counting them as
either answer would overstate what the measurement knows. Sample size is stated
for every rule; it is the number of findings read, not an estimate. These are
counts from one corpus, not confidence intervals, and they should be read as
"what happened on this code", not "what will happen on yours".

| Rule | Findings | True positive | False positive | Undecidable | Precision | Read |
| --- | --- | --- | --- | --- | --- | --- |
| `contractmeta-missing` | 149 | 149 | 0 | 0 | 100% (n=149) | 149 / 149 |
| `missing-auth` | 23 | 18 | 2 | 3 | 90% (n=20) | 23 / 23 |
| `missing-reinit-guard` | 4 | 4 | 0 | 0 | 100% (n=4) | 4 / 4 |
| `missing-ttl-extension` | 15 | 14 | 1 | 0 | 93% (n=15) | 15 / 15 |
| `panic-in-contract` | 89 | 89 | 0 | 0 | 100% (n=89) | 89 / 89 |
| `unchecked-arithmetic` | 38 | 38 | 0 | 0 | 100% (n=38) | 38 / 38 |

`n` is the denominator precision was computed over: true positives plus false
positives, excluding undecidable. "Read" is how many of the rule's findings
were read against source, which is all of them.

Two of these numbers deserve to be read sceptically. `missing-reinit-guard`'s
100% is over four findings — a sample that small says almost nothing, and it is
[the rule with the thinnest evidence](#limitations) behind it.
`contractmeta-missing`'s 100% is real and beside the point: it is factually
correct on all 149 findings and is still
[the rule most likely to make someone uninstall Plumbline](#contractmeta-missing--149-findings-and-a-hit-rate).
Precision measures whether a claim is true, not whether it is worth making.

---

## `missing-auth` — 23 findings, 18 true positives

| | |
| --- | --- |
| True positive | 18 |
| False positive | 2 |
| Undecidable | 3 |
| Precision | 90% (n=20) |

Every finding is a contract entry point that writes storage and calls no
`require_auth` on any path. Nine are teaching examples in `soroban-examples`
(`increment`, `errors`, `events`, `custom_types`, `other_custom_types`,
`increment_with_fuzz`, `increment_with_pause`, `pause`, `ttl`) where
authorization is deliberately outside what the example teaches. The rule is
right that no authorization exists; whether that matters in a file whose job is
to demonstrate TTL is a judgement it does not make.

Three would matter in production, and are worth naming:

- `stellar-contracts/examples/pausable/src/contract.rs:40` — `increment` is
  public and writes the counter with no authorization. It is a demo, but the
  finding is real: anyone can increment it.
- `stellar-contracts/examples/pausable/src/contract.rs:52` — `emergency_reset`
  carries `#[when_paused]` and nothing else. Anyone can reset the counter while
  the contract is paused. `#[when_paused]` is a state check, not an
  authorization check — a distinction pinned by fixture.
- `stellar-contracts/examples/upgradeable/lazy-v1/src/contract.rs:29` —
  `set_score(user, points)` writes `Score(user)` for an arbitrary address with
  no authorization, in a contract that has an admin.

`soroban-examples/pause/src/lib.rs:15` is the same shape: `set(paused)` lets any
caller pause the contract.

The `scout-soroban-examples` findings are the most interesting, because that
repository ships an independent check on this rule's work.

**An auditor found the same things.** `scout-soroban-examples` includes
[a security review](../corpus/checkouts/scout-soroban-examples/security-review/README.md)
written by one of CoinFabrik's senior auditors against contracts deliberately
written by developers new to Soroban. Two of its issues are missing
authorization, and Plumbline reports both without having been told:

| Audit issue | Auditor's finding | Plumbline |
| --- | --- | --- |
| **IS-10** | "No authorization has been implemented in any of the contracts in the `multi-contract-caller` directory… any value can be written by any actor in any instance of the storage contract" | Reports `caller/flip` and `storage/set` — the last being the auditor's sentence, exactly |
| **IS-12** | "Any account can cast a vote on behalf of any other account because the `vote_proposal` function has no authentication" | **No `missing-auth` finding** — and correctly so |

IS-12 is the useful half. It is marked **Resolved**: at the commit this corpus
pins, `vote_proposal` calls `voter.require_auth()` on line 160. The same rule
that reports the contracts the auditor flagged stays quiet on the one that was
fixed. That is a negative control the corpus supplied for free, and it is worth
more than another true positive.

The other scout true positives — `governance/propose_tx` (the whitelist is
checked, but nothing proves the caller controls the `caller` argument),
`governance/mock-contract/initialize`, `vesting/new_vesting` and
`xycloans/examples/simple/init` — are entry points that write storage with no
`require_auth` on any path.

### The two false positives

Both are in `blend-contracts-v2/mocks/` — `mock-pool` and `moderc3156`. They are
test scaffolding, not deployable code, and the engine's exclusions (`tests/`,
`test/`, `test.rs`, `tests.rs`) do not cover a workspace member called `mocks`.
This is the same class as the 44 findings from v0.1.0, in a directory layout the
first fix did not anticipate. They are classified as false positives rather than
solved here; widening discovery to skip every directory named `mocks` would be
speculation about other repositories' layouts. A project that has one can
[exclude it](configuration.md#exclude).

### The four that were fixed

Until 2026-12-30 there were six. The other four were one-shot initialisers,
which this rule exempts, guarded in a shape it did not recognise:

| Finding | Guard |
| --- | --- |
| `scout/amm/src/lib.rs:83` | `if !get(..).is_none() { return Err(AlreadyInitialized) }` |
| `scout/multi-contract-caller/caller/src/lib.rs:72` | the same negated-`is_none` shape |
| `scout/governance/governance/src/lib.rs:70` | `Self::get_state(env).is_ok()`, through a local |
| `scout/multisig/src/lib.rs:102` | `Self::get_multisig_state(env).is_ok()`, through a local |

`missing-reinit-guard` recognised all four and `missing-auth` did not. **Two
rules disagreeing about the same initialiser is a defect in one of them**, and
the corpus is what made it visible.

`missing-auth` does not simply share the other rule's check. That one only looks
at functions named like an initialiser, while this one looks at every entry
point, where "read something, return early" is ordinary code. So the read counts
only if the function also sets the key it read, nothing in the file removes that
key, and the key does not come from an argument. Each condition has a case in
[`fail.rs`](../testdata/rules/missing-auth/fail.rs) that must still be reported.

**The older `has(&key)` form has had the last of those conditions since
2027-01-01.** Before that it exempted any function that stops when a key exists,
even if the caller picks the key. A contract that let a stranger claim somebody
else's prize passed in silence:
[`auth-claim-once`](https://github.com/use-plumbline/plumbline-testbed/tree/main/cases/auth-claim-once)
shows it. On this corpus the change adds one finding and moves nothing else. The
other two conditions are still not applied to `has`.

### The three the rule cannot decide

- `soroban-examples/merkle_distribution/src/lib.rs:79` — `claim` marks an index
  as claimed and pays out without asking anyone. The Merkle proof fixes the
  receiver and the amount, so a stranger can only claim on the receiver's
  behalf. Whether that is acceptable depends on the contract.

- `stellar-contracts/examples/merkle-voting/src/contract.rs:57` — `vote` is
  gated by `Distributor::verify_and_set_claimed(e, vote_data, proof)`, a
  Merkle-proof check that Plumbline cannot see through. The proof establishes
  that the voter is in the allowlist and has not already voted; it does not
  establish that the caller controls that identity, so whether it is sufficient
  authorization is a question about the contract's threat model. It is
  reported, and this is the documented limit rather than a bug to be silenced.
- `scout/multisig/src/lib.rs:331` — `execute_transaction` writes storage and
  transfers tokens with no `require_auth`, but execution is gated on
  confirmations gathered by earlier authorized calls. Whether that delegation is
  sufficient is not something a rule reading one file can answer.

---

## `missing-reinit-guard` — 4 findings, all true positives

| | |
| --- | --- |
| True positive | 4 |
| False positive | 0 |
| Precision | 100% |

The four:

- `soroban-examples/ttl/src/lib.rs:18` — `setup()` writes persistent, instance
  and temporary storage with no guard of any kind.
- `scout/governance/mock-contract/src/lib.rs:19` — `initialize()` writes
  instance storage unguarded. Anyone can re-run it and replace
  `governance_auth`, which `increase_counter` then requires authorization from.
  That is a privilege takeover, not a style problem.
- `xycloans/examples/moderc3156/src/lib.rs:17` and
  `xycloans/examples/simple/src/lib.rs:72` — both `init` functions write their
  admin or configuration with no one-shot guard. The first calls
  `admin.require_auth()`, which is not the same protection: a second caller can
  pass *their own* address, authorize it, and replace the stored admin.

This rule has been wrong twice, and both times are still worth reading. It is
the most instructive thing in this document.

**The first time — shipped, reverted.** PR #28 added it with a
`writesPrivilegedKey` heuristic that fired on any function writing a storage
key whose *source text* contained "Admin", "Owner" or "Config". That is a
substring match on an enum variant, not evidence of an initializer, so a
perfectly ordinary `set_admin` was reported as an unguarded initializer — when
an admin transfer is *supposed* to be callable more than once. It was reverted
in PR #30.

It fired on Plumbline's own [`testdata/sample-contract`](../testdata/sample-contract/src/lib.rs),
whose `set_admin` is an authorized admin handover. CI has a job that requires
zero findings on that contract, which is exactly the check designed to catch
this — but CI was red at the time for an unrelated reason
(`TestJSONOutput`, fixed in `0f24bca`), so the signal was lost in the noise. A
red build does not just fail to tell you about the new thing; it hides the new
thing.

The rule was re-added with the heuristic deleted: it fires only on functions
*named* like an initializer (`initialize`, `init`, `setup`). `set_admin`,
`set_owner` and `update_config` are pinned in
[`pass.rs`](../testdata/rules/missing-reinit-guard/pass.rs), and the reverted
implementation reports three findings on that fixture — which is what makes it
a regression test rather than a comment.

**The second time — caught by this corpus run.** Of the four findings the
re-added rule produced in September, two were false positives, and an earlier
version of this document called all four true. Both `governance` and
`payment-channel` in `scout-soroban-examples` guard their initializers like
this:

```rust
let state = Self::get_state(env.clone());
if state.is_ok() {
    return Err(GovError::GovernanceAlreadyInitialized);
}
```

`get_state` reads instance storage and maps absence to `Err`, so `is_ok()` asks
exactly what `get(&k).is_some()` asks. Those contracts are protected. The rule
could not see through the helper and reported them anyway. An independent
auditor says the same: the review files unrestricted `initialize` as **IS-17**
and records it as **Resolved**. Fixed by taking one hop through a same-file
helper, recognising `is_ok` alongside `is_some`, and resolving a `let`-bound
receiver.

The lesson was in *how* that fix went. The first attempt handled only the
inlined form, and the fixture written alongside it used that shape — so the
fixture passed while both real contracts still reported. The corpus caught a
fixture that did not represent the code it was standing in for. Both shapes are
pinned now.

Still not recognised: a guard whose storage read is two or more helper hops
away, or one in another module. Single-file analysis is the boundary, and this
is where it sits.

---

## `missing-ttl-extension` — 15 findings, 14 true positives

| | |
| --- | --- |
| True positive | 14 |
| False positive | 1 |
| Precision | 93% (n=15) |

Eleven findings are in the reference repositories and four are in
`private-payments`. The earlier version of this document said no production
repository produced a finding and wondered whether that meant the rule was
scoped too narrowly. Adding `private-payments` answered it: the rule does fire
on production code, and one of the four times it was wrong.

**The false positive, and why it is the interesting one.**
`private-payments/contracts/public-key-registry/src/lib.rs:274` writes a
persistent entry. Line 275 — the next line — extends it:

```rust
env.storage().persistent().set(&key, &next);
soroban_utils::extend_persistent(&env, &key);
```

Same key, adjacent lines, and the rule reports it anyway, because
`extend_persistent` lives in another crate and single-file analysis cannot
follow a call across a module boundary. This is the blind spot the rule was
shipped with, written down at the time as a thing that had not yet cost
anything. It has now cost something, and this is the measurement that says so.

The other three in that repository are genuine, and the reason they are genuine
is the same crate. `soroban-utils` exports `extend_instance`,
`extend_persistent` and `extend_contract`, so being able to say which one a
contract calls is the whole question. `pool/src/pool.rs` and
`pool-gvk/src/pool_gvk.rs` call `extend_contract` and `extend_instance` and
never `extend_persistent`; `asp-non-membership` calls only `extend_instance`.
Their persistent entries really are never extended. A cross-module fix that
simply looked for the string `extend` anywhere in the workspace would turn
three true positives into silence to remove one false positive, which is the
wrong trade and the reason this is recorded rather than patched in the same
sitting.

**This rule came out of reading the corpus rather than out of a list of ideas**,
which is the only reason it is here. Persistent entries are rented. The SDK is
explicit about what happens when the rent runs out — an expired entry *"can be
restored and cannot be recreated"* — so the contract cannot simply write the key
again. Until somebody pays to restore it, every read of that key fails, on a
contract that passed every test it had.

The one worth naming is `soroban-examples/mint-lock`, because it is what
decided the rule's shape. It *does* call `extend_ttl` — on `temporary()`
storage, while its `Minter` config goes to `persistent()`. A check asking "does
this file mention `extend_ttl`" passes it. Requiring the extension to be on a
persistent receiver is what catches it.

Two scoping decisions, both argued by
[`pass.rs`](../testdata/rules/missing-ttl-extension/pass.rs):

- **The whole file is searched for the extension, not the writing function.**
  The idiomatic shape puts the write and the extension together in a helper
  that entry points call — `write_balance` in Plumbline's own sample contract
  is exactly that, and a function-scoped search would report the contract this
  project ships as its example of good Soroban.
- **Only files with contract entry points are considered.** A library module
  that writes persistent storage on a caller's behalf is not where the TTL
  decision belongs. Without that scope, `stellar-contracts`' `contract-utils`
  package is reported for an extension its own crate performs elsewhere.

One finding per file: the absent extension is a property of the contract, not
of each write.

**The honest caveat.** All 14 true positives are factually correct: there is no
`persistent().extend_ttl` anywhere in the crate. But whether a contract *should*
extend its own TTL, or expects an off-chain keeper to pay for rent, is an
operational decision the rule cannot see. It is classified as a true positive
because the claim it makes is true; it is not classified as a defect in the
contract.

**Known blind spot, measured and deliberately not fixed.** A storage handle
bound to a local —

```rust
let store = env.storage().persistent();
store.set(&key, &value);
```

— is not recognised as a persistent write, so a contract written that way is
not reported even with no extension anywhere. That shape appears in no contract
file in the pinned corpus; the only occurrences are fuzz harnesses. Fixing it
would be speculation, so it is written down instead.

The turbofish bug found in the previous run is still worth recording, because it
is a defect no fixture caught. Every call in the pass fixture was a plain method
call, so the fixture proved nothing about a contract that writes
`extend_ttl::<DataKey>(..)`. A turbofish call parses as a `generic_function`
wrapping the field expression, `rule.AsMethodCall` required a
`field_expression`, and **no rule in Plumbline could see a turbofish call at
all**. A contract correctly extending its TTL was reported as never extending
it. The corpus contains 81 such calls. Fixed in `internal/rule/ast.go` so every
rule benefits, and pinned by a turbofish case in the pass fixture.

State the effect precisely: **the corpus counts did not move.** Of those calls,
104 occurrences are `.get::<` reads and exactly one is a `.set::<` write, in
`mint-lock` — a file this rule already reports once. So it was a latent defect
fixed and demonstrated by fixture, not a measured improvement to these numbers.

---

## `unchecked-arithmetic` — 38 findings, all true positives

| | |
| --- | --- |
| True positive | 38 |
| False positive | 0 |
| Precision | 100% (n=38) |

Until 2026-12-25 this was the weakest rule in the corpus: 59 findings, 21 of
them false, 64%. The rule reports an operand it cannot type, and it could not
type a struct field or the result of a helper, so a `u32` proposal counter and
an `i128` balance looked identical to it. It now reads both from their
declarations in the same file, which is what
[spike 001](spikes/001-unchecked-arithmetic-precision.md) recommended.

| | Findings | TP | FP | Precision |
| --- | --- | --- | --- | --- |
| Before | 59 | 38 | 21 | 64% (n=59) |
| After, 2026-12-25 | 40 | 38 | 2 | 95% (n=40) |
| After, 2026-12-30 | 38 | 38 | 0 | 100% (n=38) |

Nineteen findings went away in the first change. All nineteen had been classified as false
positives, no true positive was lost, and nothing new was reported. They were
in one repository, `scout-soroban-examples`: seven in `governance`, one in its
`mock-contract` and eleven in `multisig`. So that was a measured gain on one
team's code, not evidence of the same precision on yours.

Twenty-five of the thirty-eight true positives are in
`soroban-examples/liquidity_pool` — reserve and share arithmetic on `i128`,
which is exactly the arithmetic the rule exists for. The rest are token amounts
in `fuzzing`, `mint-lock`, `payment-channel`, `merkle-voting`, `xycloans` and
Blend's backstop. `eth_abi` is a true positive of a different shape:
`input.b + input.c` on Solidity `uint256`, decoded through `alloy`, which
overflows the same way.

### The two that were fixed last

**A `u32` accumulator.** `soroban-examples/alloc/src/lib.rs:18` has `sum += i`
inside `pub fn sum(_env: Env, count: u32) -> u32`. Nothing about the local says
`u32` except the function returning it, so the rule now reads a returned local's
type from the signature ([issue #33](https://github.com/use-plumbline/plumbline/issues/33)).
A function returning `i128` makes its local wide, and it is still reported. The
25 `liquidity_pool` findings did not move.

**A compile-time constant.** `blend-contracts-v2/backstop/src/contract.rs:192`
has `50_000_000 * SCALAR_7`, a product of two constants, where overflow is a
compile error rather than a silently wrapped balance. The finding beside it on
the same line, `drop_total + MAX_BACKFILLED_EMISSIONS`, is a true positive and
is still reported: `drop_total` is run-time data. A constant is recognised by
its `SCREAMING_CASE` name, because its declaration is usually in another file.

What the rule still cannot type, it still reports: a struct or helper declared
in another file, a name declared twice with different types, and anything that
comes out of a macro.

---

## `panic-in-contract` — 89 findings, all true positives

| | |
| --- | --- |
| True positive | 89 |
| False positive | 0 |
| Precision | 100% (n=89) |

Every reported line was read this run, not sampled. The verdict turns on one
question: can the reported expression abort? If yes, the rule's claim is
correct. Panics on invariant checks, constructor-set storage and user input are
all true positives by that test, and by the rule's own fixture, which marks
`get(&Admin).expect("not initialized")` in a getter as a finding.

**There was one false positive**, fixed on 2026-12-30:
`scout-soroban-examples/multi-contract-caller/storage/src/lib.rs:20`,
`get(&DataKey::Data).or(Some(0_i64)).unwrap()`. The `.or(Some(0))` makes the
`unwrap` infallible. The rule now skips an `unwrap` or `expect` directly on
`.or(Some(..))` or `.or(Ok(..))`, and still reports `.or(fallback)`, which can
be absent.

Two things are worth stating plainly about this rule:

- **It is mostly a style rule, not a defect rule.** A panic on a
  constructor-established invariant is idiomatic; returning a typed error from
  a path that cannot be reached from user input is not obviously better. The
  rule's `Why` argues that clients cannot match an opaque host error, which is
  true. But 89 findings — 28% of everything Plumbline says — is a lot of
  annotations for a rule arguing about error shape.
- **It does not follow calls into helpers.** The fixture says so. A panic inside
  a helper called from an entry point is invisible, so the count is a floor.

No finding came from a path Plumbline is supposed to skip, which confirms the
test-scaffolding exclusion still holds on a corpus four months newer than the
one it was written against.

---

## `contractmeta-missing` — 149 findings and a hit rate

| | |
| --- | --- |
| True positive, factually | 149 |
| False positive | 0 |
| Precision | 100% (n=149) |
| Contract declarations without authored metadata | 149 of 153 |

161 files match `#[contract]` as text. Eight of those matches are inside doc
comments rather than source — the `stellar-axelar-std-derive` macro
documentation, `stellar-axelar-std/error.rs`, three `stellar-contracts`
packages, and `private-payments/pool-core/src/lib.rs`, whose module comment
says "Nothing here may declare `#[contract]`". The rule walks the syntax tree
rather than the text, so it does not report any of them, which is worth stating
because it is the kind of thing a grep-based check would get wrong.

That leaves 153 real contract declarations:

- **Four author `contractmeta!`** — `soroban-examples/liquidity_pool`,
  `soroswap-core`'s pair contract, and both Litemint contracts.
- **The other 149 are reported.** Every finding is factually correct: the
  metadata really is absent.

So this is not a false positive in the sense the two mock contracts are — the
rule is not wrong about the code. The problem is that 149 of 153 is
not a defect rate, it is a rule disagreeing with the ecosystem's convention. One
of the three controls, Litemint, is the only repository that authors metadata
everywhere, which is exactly why it is in the corpus.

Two things limit the damage today: the severity is `note`, the lowest, so it
does not fail a build at the default `--fail-on error`; and it can be switched
off in `.plumbline.toml`. Neither changes the annotation count on a pull request
using the default `github` format.

**No decision is taken here.** This document reports the measurement; the
decision — default-off, narrower scope, or accepted as-is — is
[issue #31](https://github.com/use-plumbline/plumbline/issues/31), with these
numbers attached. What this does establish is that the corpus run pays for
itself: the rule passed CI, its own fixtures, and code review, and the first
thing that caught the rate was pointing it at real contracts.

---

## Limitations

**The weakest rule is `missing-auth`.** 90% precision over the 20 findings that
could be decided; both false positives are mock contracts. It is also the only
rule that reports at `error`, so its mistakes fail builds. It stood at 75% until
it learned to recognise one-shot guards written as a read.

**The weakest signal is `contractmeta-missing`.** 100% precision, 149 of 161
contract-declaring files reported — 93%. It is factually right and practically
noise. Issue #31 is the decision.

**The thinnest evidence is `missing-reinit-guard`'s.** Four findings in 905
files. Its 100% is arithmetic over a sample too small to carry an inference, and
it is the rule with the most eventful history here: shipped, reverted for
reporting ordinary setters, re-added, then found to be reporting two contracts
that were correctly guarded through a helper. Four clean findings after that is
reassuring and is not a precision measurement.

**A rule can be precise and still be unhelpful, and this document measures the
first, not the second.** The two are not the same and the table should not be
read as a quality ranking.

**The corpus excludes test scaffolding, and that exclusion is too narrow.**
`blend-contracts-v2/mocks/` produced two `missing-auth` false positives. The
engine skips `tests/`, `test/`, `test.rs` and `tests.rs`, not arbitrary `mocks/`
directories. Widening it is a decision about other people's layouts, not an
obvious fix.

**Helper-following is one frame deep and only within a file.**
`missing-auth` follows same-file calls up to four frames when it looks for an
authorization check; its one-shot exemption and `missing-reinit-guard` both
follow one. A guard or an authorization check whose
storage read sits two or more hops away, or in another module, is not seen. Both
rules have been wrong in exactly this way before, and both times the corpus is
what found it.

**The analysis is syntactic and single-file.** Plumbline sees names and shapes,
not resolved types, and reads one file at a time. Every arithmetic false
positive this corpus has produced came from that, and each was fixed by reading
one more declaration in the same file, not by resolving types. A rule cannot follow a helper into another module, and `missing-auth`
cannot see authorization performed by a mechanism it does not have a name for —
the Merkle-proof case is the example in this corpus.

**`missing-ttl-extension`'s findings are claims about rent, not defects.**
Whether a contract should extend its own TTL or leave it to a keeper is outside
what the rule can see. The factual claim — no in-crate persistent extension —
holds for all fourteen true positives. The fifteenth is the cross-module false
positive above, and it is the clearest evidence in this document that
single-file analysis has a price: the write and its extension were adjacent
lines.

**`panic-in-contract` is a style rule with 89 findings and no helper
following.** A clean run says nothing about panics inside helpers, and the
finding count is a floor.

**The corpus is still reference-heavy.** 341 of 905 files are teaching or
reference material, and one production repository (Blend) supplies most of the
real token arithmetic. A rule that is quiet here is not proven quiet on a large
confidential-token or RWA codebase; the OZ packages contain some, but the corpus
does not isolate them.

**One reviewer classified all 318 findings.** The verdicts are checked into the
repository precisely so they can be argued with. There is no second opinion in
this repository.

**Zero files failed to parse, which is a measurement, not a guarantee.** The
engine records every file it skips, the baseline now carries the count, and CI
fails if it changes. On this corpus it was zero.

---

## What remains uncertain

**The v0.1.0 numbers are quoted, not re-measured.** No commit was pinned when
that run happened, so the 174-findings figure and the four per-class counts
(44 / 6 / 2 / 5) cannot be independently reproduced. They are cited from
[`b904e11`][b904e11] as a record of what was observed, and this document does not
re-assert them as current fact. The figures that *were* re-checked — per-repository
totals and the 13 `missing-auth` errors — reproduce.

**One third of the original corpus is gone.** The four private working
workspaces (66 files, 0 errors, 7 warnings) are unnamed in git history. Nobody
can reproduce that row. Whatever those contracts exercised that the public
repositories do not is no longer covered.

**Is 905 files enough?** It is nearly three times the previous corpus and
includes six production codebases. It is still twelve repositories, not a
sample of the ecosystem. The three controls are the strongest part; the
production group is the part most likely to be unrepresentative in ways this
document cannot see.

**Known blind spots per rule** are in the
[v0.1.0 release notes](https://github.com/use-plumbline/plumbline/releases/tag/v0.1.0)
for the three rules that tag contains. The three rules added on `main` have no
release notes yet — see the tag-versus-`main` note in the [README](../README.md).

---

## Reproducing this

```sh
git clone https://github.com/use-plumbline/plumbline
cd plumbline
make corpus
```

`make corpus` fetches each repository in [`corpus/repos.txt`](../corpus/repos.txt)
at its pinned commit and prints the per-rule table above. It needs network access
on first run; afterwards the checkouts are reused. Cold run: about 40 seconds for
ten repositories.

Full findings are written to `corpus/checkouts/.<repo>.findings`. To read them
the way this document did:

```sh
# every error, with the function and the line it writes on
grep 'error:' corpus/checkouts/.*.findings

# one rule at a time
grep '\[unchecked-arithmetic\]' corpus/checkouts/.scout-soroban-examples.findings

# confirm no finding comes from a path that should have been skipped
grep -E '/(tests?)/|/tests?\.rs:' corpus/checkouts/.*.findings   # expect no output

# the per-finding verdicts behind the precision table
awk -F'\t' '$5 != "tp"' corpus/classification.tsv

# one rule's blank rows: verdict, file and line, for checking against source
awk -F'\t' '$2 == "missing-auth" {print $5, $3 ":" $4, $6}' corpus/classification.tsv
```

### CI holds these numbers to account

The corpus is pinned by commit, so the counts are deterministic: they only move
when Plumbline moves. [`corpus/baseline.txt`](../corpus/baseline.txt) records
them — files, unparsed files and per-rule counts — and CI runs
`make corpus-check`, which fails on any difference.

That means a change altering what Plumbline says about 905 files of real
contracts cannot land without someone noticing. Had it existed in August,
`contractmeta-missing`'s first corpus run would have arrived as a red check on
[PR #27][pr27] rather than as a discovery three weeks later.

Updating the baseline is a normal part of a change that intends to move it:

```sh
make corpus && cp corpus/checkouts/.summary corpus/baseline.txt
```

The pull request should then say which rule moved and why, and this document's
tables updated in the same change.

**An `unparsed` row moving is never normal.** It means the parser or the engine
stopped reading a file it used to read. That is a regression regardless of what
the finding counts did, and it should be fixed rather than baselined.

To advance a pin, change the commit in `corpus/repos.txt`, re-run, read every new
finding, and update both the baseline and the numbers here. They must move
together: this document is only worth something if it matches what the tool
actually prints.

---

## The four false positives v0.1.0 found and fixed

These are the most valuable paragraphs in the history of this document. They are
what it looks like when the tool meets real code and loses the argument.
Reproduced from [`b904e11`][b904e11]; each is now pinned by a fixture, so
`make test` fails if it comes back.

### 1. Test scaffolding — 44 findings

> Mock contracts in `src/test.rs`, `tests/` and `test/`, and in `#[cfg(test)] mod`
> blocks, are written to exercise one path and are never compiled into a deployed
> wasm. They accounted for 44 of the findings on their own. Walking now skips
> those files and directories, and a contract declared inside `#[cfg(test)]` is
> not an entry point. Naming a file on the command line still lints it, so
> `plumbline src/test.rs` does what it says.

The single largest source of noise in a real workspace: a mock with no
`require_auth` and an `.unwrap()` in it is *correct code* that every rule would
otherwise report.

**Pinned by** [`internal/engine/engine_test.go`](../internal/engine/engine_test.go)
— `TestDiscoverRust` asserts `src/test.rs`, `src/tests.rs`, `tests/integration.rs`
and `src/test/helpers.rs` are all skipped; `TestDiscoverRustTakesNamedFilesAsGiven`
asserts naming one explicitly still lints it. Also
[`testdata/rules/missing-auth/pass.rs`](../testdata/rules/missing-auth/pass.rs),
whose `#[cfg(test)] mod tests` block contains a deliberately unauthorized mock.

### 2. Authorizing attribute macros — 6 findings

> OpenZeppelin's `#[only_owner]`, `#[only_admin]`, `#[only_role]` and
> `#[only_any_role]` expand into a require_auth before the body runs, so the
> authorization is real even though no require_auth is visible. `has_role` and
> `has_any_role` are deliberately not in the set: they check that an address
> holds a role without requiring it to have authorized the call. `when_paused`
> and `when_not_paused` are not authorization at all, and a fail fixture pins
> that.

The distinction is the whole fix. Treating every `stellar-macros` attribute as
authorization would have silenced real findings — and this run confirms it, since
`pausable/emergency_reset` is reported *because* `#[when_paused]` is correctly
not counted.

**Pinned by** [`testdata/rules/missing-auth/pass.rs`](../testdata/rules/missing-auth/pass.rs)
— `set_owner_fee` (`#[only_owner]`) and `set_operator_fee` (`#[only_role]`
stacked above `#[when_not_paused]`, so the authorizing attribute is found when it
is not the one nearest the function) — and by
[`fail.rs`](../testdata/rules/missing-auth/fail.rs), where `set_fee` carries
`#[when_not_paused]` alone and **must** still be reported.

### 3. One-shot initializers — 2 findings

> `if env.storage()...has(&k) { return Err(..) }` makes a function callable
> exactly once, which is the same argument that already exempts `__constructor` —
> contracts predating constructor support use it for exactly that job. The match
> requires the condition to be the `has` call itself, so the opposite guard,
> `if !has(&k) { panic!() }`, is not mistaken for it; that one asserts the
> contract is initialized and authorizes nothing.

**Pinned by** [`pass.rs`](../testdata/rules/missing-auth/pass.rs) — `init`
(returns `Err`) and `init_panicking` (panics) — and by
[`fail.rs`](../testdata/rules/missing-auth/fail.rs), where `reconfigure` uses the
negated guard and must still be reported.

This exemption is deliberately over-broad and is a known false *negative*: it
matches the guard anywhere in the body, so a function that guards a one-shot key
and separately needs authorization is not reported. Recorded in the v0.1.0
release notes rather than discovered later. **This corpus found the opposite defect
in the same function**: four initializers were guarded in shapes the exemption
did not match, so they were reported until 2026-12-30. See
[the four that were fixed](#the-four-that-were-fixed). Since 2027-01-01 the
exemption no longer applies when the caller supplies the key.

### 4. Ledger arithmetic read as token arithmetic — 5 findings

> `env.ledger().sequence() + window` is TTL and expiry work on a u32, not a
> balance, but every operand resolved to "unknown" and the rule reports unknown.
> `Ledger::sequence`, `Ledger::timestamp`, `Ledger::protocol_version` and
> `Vec::len` have known narrow return types, verified on docs.rs, and one
> resolved operand resolves the expression.

One resolved operand is enough because Rust requires both sides of an arithmetic
operator to share a type — the surgical fix that avoided making the rule quieter
about money.

**Pinned by** [`testdata/rules/unchecked-arithmetic/pass.rs`](../testdata/rules/unchecked-arithmetic/pass.rs)
— `expiry` (`sequence() + window`, `timestamp() + 3600`), `epoch_end`
(`sequence() / config.epoch_length`, where the *other* operand is unresolvable),
and `next_index` (`entries.len() + 1`).

This run shows the same class of false positive in a shape that fix does not
cover: a `u32` **struct field**, rather than a `u32` **method return**. The
lesson is not that the fix was wrong, but that "known narrow type" keeps having
more shapes than the current list.

[b904e11]: https://github.com/use-plumbline/plumbline/commit/b904e112057d0bd7cffa4323a9c93cd7d6c0ea10
[pr27]: https://github.com/use-plumbline/plumbline/pull/27
