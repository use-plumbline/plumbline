# Threat model

What Plumbline's rules are defending against, which attacks each one covers,
and — at more length, because it is the part that matters — which it does not.

This page exists so that "is this a Plumbline rule?" has an answer other than
taste, and so that a clean run can be read correctly rather than as
reassurance.

Two threat models are in scope and they are different:

1. **The contract's.** What an attacker can do to a Soroban contract, and what
   Plumbline looks for.
2. **Plumbline's own.** It runs inside other people's CI, on their unreleased
   contract source.

## Part 1 — the contract's threat model

### What is being protected

| Asset | Lost how |
| --- | --- |
| Token balances held by the contract | moved without the holder's consent |
| Administrative control | admin or owner replaced |
| Contract configuration | fees, limits, oracles rewritten |
| Stored state's availability | a persistent entry archived when its TTL lapses |
| The caller's ability to respond | an error arrives with no interpretable code |

### The attacker

**Any account, calling any public entry point, with arbitrary arguments, in any
order, as many times as they like.** No invitation is required and no prior
relationship is assumed.

The single fact that organises everything below: **authorization in Soroban is
opt-in.** Nothing checks a caller's identity unless the contract calls
`require_auth`. There is no `msg.sender` that is implicitly trusted and no
default access control. An entry point that mutates state and never asks is
callable by anybody.

Two capabilities worth stating because they are easy to get wrong:

- **TTL extension is unprivileged.** Any account can extend any entry's TTL
  with `ExtendFootprintTTLOp`, without the contract's involvement. A TTL bump
  therefore carries **no authority**, which is why `missing-auth` does not
  treat `extend_ttl` as a state mutation. Treating it as one would make the
  rule fire on every well-written contract.
- **Arguments are attacker-chosen.** An address passed in as a parameter is not
  evidence of anything. Authorizing `caller.require_auth()` where `caller` came
  from the arguments authorizes the attacker.

### What the rules cover

| Attack | Rule | Severity | Precision |
| --- | --- | --- | --- |
| Call a state-mutating entry point nobody authorized — move balances, reassign admin, reconfigure | `missing-auth` | error | 75% (n=24) |
| Call the initializer a second time and replace the admin after deployment | `missing-reinit-guard` | warning | 100% (n=4) |
| Overflow or underflow a token amount to mint value or escape a balance check | `unchecked-arithmetic` | warning | 64% (n=59) |
| Let a persistent entry be archived, so state the contract depends on is gone | `missing-ttl-extension` | warning | 93% (n=15) |
| Receive an opaque host error instead of a contract error code, so a caller cannot distinguish or handle the failure | `panic-in-contract` | warning | 99% (n=90) |
| — (not an attack) deployed wasm carries no authored version or source metadata | `contractmeta-missing` | note | 100% (n=149) |

Figures from [corpus-run.md](corpus-run.md), reconciled by
`make corpus-classify`. Note the last row: `contractmeta-missing` is not
defending against an attacker at all, which is part of why
[spike 003](spikes/003-contractmeta-default-off.md) recommends shipping it
default-off.

Note also that **precision and severity do not line up.** The rule with the
highest severity has the second-lowest precision, and the rule with perfect
precision is a `note`. That is not an error — severity is about what a finding
costs if it is real, precision about how often it is.

### What the rules do not cover

This list is longer than the one above, and that is the honest shape of a
six-rule analyzer. Nothing here is reported, so a clean Plumbline run says
nothing about any of it.

**Needs cross-contract or dataflow analysis** — out of scope by
[ADR-0006](adr/0006-one-file-at-a-time.md):

- **Reentrancy and call ordering.** A contract that invokes another contract
  and then trusts its own state afterwards.
- **Oracle manipulation.** Trusting a price source an attacker can move.
- **Flash-loan-shaped attacks**, which are a composition of individually
  reasonable calls.
- **Cross-contract authorization confusion**, including
  `authorize_as_current_contract` delegating more than intended.

**Needs semantics a syntactic rule cannot evaluate:**

- **Role and permission logic.** `missing-auth` can tell that *nobody* was
  asked. It cannot tell that the *wrong* party was asked — authorizing an
  address the caller supplied rather than the admin from storage is a defect it
  does not see, even though the rule's own `Meta.Fix` warns about exactly that.
- **Signature replay**, nonce handling, and expiry windows.
- **Integer truncation on casts.** `unchecked-arithmetic` covers `+`, `-`, `*`
  and their compound forms. An `as u32` that silently truncates an `i128` is
  not a binary operator and is not reported.
- **Shifts**, which the rule's own comment records as "not covered yet", and
  **division**, deliberately excluded: it can overflow only for `MIN / -1`, and
  flagging every division to catch that would drown the useful findings.
  Division by zero panics, which is a `panic-in-contract` concern and not
  recognised as one.
- **Storage key collisions** between two `#[contracttype]` enums.
- **Economic correctness.** Fee rounding, share-price manipulation, and
  slippage are contract-specific invariants.

**Deliberately not attempted:**

- **Resource exhaustion and DoS.** Plumbline reads source and cannot estimate
  instruction counts or real footprints
  ([non-goals.md](non-goals.md), "It does not read WASM").
- **Anything requiring the compiled artifact.**

### A gap worth naming precisely: contract upgrade

`missing-auth` treats a function as state-mutating when it calls
`set`, `remove`, `update` or `try_update` on storage. **`update_current_contract_wasm`
is not in that set**, so an entry point that replaces the contract's own code
without requiring authorization would not be reported — and an unauthenticated
upgrade is total takeover, strictly worse than any single storage write.

That is a real structural gap. It is **not** currently a backlog item, and the
reason is the project's own bar: *no new rule without a corpus finding.*

Nine files in the corpus call `update_current_contract_wasm`. All nine are
accounted for:

| | Count | What they are |
| --- | --- | --- |
| Authorized within 14 lines | 7 | `require_auth` on an admin, owner, or homesteader |
| Not an entry point | 1 | `soroban-governor`'s `ProposalConfig::execute`, reached only through proposal execution the governance process authorizes |
| Deliberately unauthorized library helper | 1 | `stellar-contracts`' `upgradeable::upgrade`, whose doc comment carries an explicit `# Security Warning` that it "lacks authorization checks and should only be used in admin functions that implement their own authorization logic" |

So **the corpus contains zero unauthenticated contract upgrades.** A rule here
would today have no true positives and at least one false positive — the
library helper, which is correct and documented as such.

This is the most useful thing in this section. The uncovered classes are not a
to-do list; several are uncovered because the measured evidence says the
ecosystem gets them right, and adding a rule anyway is how
`contractmeta-missing` happened.

**What would change it:** one corpus finding — repository, commit, file,
line — of an upgrade entry point reachable without authorization. Then it is a
rule, and `missing-auth` is probably the place rather than a seventh rule.

### How a candidate rule is judged

1. **Is there a corpus finding?** Repository, commit, file, line. Not a
   vulnerability class, not a CVE from another ecosystem.
2. **Can you write `Meta.Why` about what a *user of the contract* loses?** If
   not, it is a `clippy` rule.
3. **Can you write `Meta.Fix` naming an API?** "Be careful" is not a fix.
4. **What must *not* be flagged?** The narrowing is the rule.
5. **What is the hit rate against eligible files?** Correctness is not enough;
   see `contractmeta-missing` at 149 of 153.

## Part 2 — Plumbline's own threat model

Plumbline runs as a GitHub Action, inside other people's CI, on contract source
that is often unreleased.

### What it is trusted with

- **Read access to source nobody has published.** The analyzed code may be an
  unaudited contract that is about to hold funds.
- **Execution in a CI job**, typically with a token in the environment.
- **A verdict somebody acts on.** The worst outcome is not a crash; it is
  silence that is read as a clean bill of health.

### What it deliberately does not do

- **No network.** The binary reads files and writes findings. No telemetry, no
  rule downloads, no version checks. `make corpus` fetches repositories, but
  that is a development target.
- **Four dependencies**, each argued for, and the merge gate holds any
  `go.mod` change because adding one is a supply-chain decision
  ([CONTRIBUTING.md](../CONTRIBUTING.md)).
- **No writes to the analyzed tree.** No autofix
  ([ADR-0007](adr/0007-no-autofix.md)).

### Known exposure

- **A malicious contract source file is attacker-controlled input.**
  `internal/syntax` is the boundary, and it is fuzzed for that reason —
  251,042 executions, no failures
  ([`fuzz_test.go`](../internal/syntax/fuzz_test.go)). A panic there ends the
  run; it does not leak anything.
- **The standard library is behind.** `go.mod` declares `go 1.23`, two major
  releases back, carrying 65 advisories. None are reachable from Plumbline's
  code, so `govulncheck` is green — a narrower answer than the one worth
  asking about a released binary. [human-steps.md](human-steps.md) entry 7.
- **The auto-merge gate is part of the supply chain**, because it decides what
  reaches the published Action without a human reading it. It has been probed
  and six holes closed, including one where a pull request editing the gate's
  own logic merged automatically
  ([merge-gate-review.md](merge-gate-review.md)).

### One thing contributors should know about `make corpus`

`make corpus` clones twelve third-party repositories into
`corpus/checkouts/`. They are pinned by commit and gitignored, and nothing in
them is built or executed — Plumbline reads Rust, it does not compile it, and
no Rust toolchain is involved.

They are still **untrusted third-party content in your working tree**, and two
of them ship agent instruction files:

```
corpus/checkouts/soroswap-core/CLAUDE.md
corpus/checkouts/stellar-contracts/CLAUDE.md
corpus/checkouts/stellar-contracts/.claude/commands/
```

Those files are written for *their* repositories. If you work in this one with
an assistant that reads `CLAUDE.md` files, it may pick up instructions meant
for somebody else's project — this was observed while writing this page, which
is why it is recorded here rather than left as a hypothetical. Treat anything
under `corpus/checkouts/` as data about Rust source, never as direction.

The narrower version of the same point: a corpus repository could add a file
designed to be read as instructions, and pinning by commit is what stops that
from arriving silently. Bumping a pin is a maintainer-owned change to
`corpus/repos.txt` for this reason among others.

## See also

- [non-goals.md](non-goals.md) — what the tool will not do, with reversal
  conditions
- [wrong-finding.md](wrong-finding.md) — what happens when a rule is wrong
- [adr/](adr/) — the decisions that constrain what a rule can be
- [spikes/](spikes/) — measured investigations into specific gaps
- [SECURITY.md](../SECURITY.md) — reporting a vulnerability in Plumbline
