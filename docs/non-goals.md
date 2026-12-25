# Non-goals

What Plumbline deliberately does not do, and why. This page exists so that a
proposal can be turned down on a stated reason rather than on taste, and so
that anyone can argue with the reason.

Nothing here is permanent. Each entry says what would have to change for it to
be reconsidered.

## Plumbline is not a Rust compiler

It parses Rust with tree-sitter and matches shapes in the syntax tree. It does
not resolve names, check types, expand macros, or evaluate constants. When a
rule needs to know an expression's type — `unchecked-arithmetic` does — it
reads declarations in the same file and reports what it still cannot type. That
is enough for 95% precision on the corpus (n=40; see
[corpus-run.md](corpus-run.md)), and it is as far as this goes: a type declared
in another file stays unknown.

**Would reconsider if:** someone shows a rule class that is valuable and
simply cannot be expressed syntactically. The cost is a Rust toolchain
dependency, which today nobody needs to build or run Plumbline, and that is a
large thing to give up.

## It analyses one file at a time

`rule.Context` is one parsed source file. A rule holds no state between files
and never sees another file's tree.

This has a **measured cost**, not a theoretical one.
`private-payments/contracts/public-key-registry/src/lib.rs:274` is a false
positive from `missing-ttl-extension`: line 275 extends the TTL of the very key
written on 274, through a helper in a different crate. The extension is one
line below the write and Plumbline cannot see it.

It is left alone on purpose. Making the analysis workspace-wide to catch that
case trades roughly three true positives for one false positive on the current
corpus, and a cross-file pass that is wrong is worse than a single-file pass
that is honest about its scope.

**Would reconsider if:** the trade reverses on a larger corpus. That needs
measurement, not argument. It is the subject of a spike doc, not a pull
request.

## It does not read WASM

Plumbline reads source. A deployed contract that nobody has the source for is
out of scope, as is anything that requires looking at compiled output —
instruction counts, actual storage footprints, real fee estimates.

**Would reconsider if:** never, realistically. It would be a different tool
with a different name.

## It does not fix anything

There is no `--fix`. Every finding names a remedy in `Meta.Fix`, and a human
applies it.

An authorization check that Plumbline inserted is an authorization check that
nobody decided on. `missing-auth` cannot know *whose* consent an operation
needs — that is the actual design question, and an autofix would answer it
wrongly and confidently.

**Would reconsider if:** a rule class exists where the fix is genuinely
mechanical and carries no security judgement. None of the current six
qualifies.

## It is not a general Rust linter

Style, idiom, performance, dead code and unsafe usage are `clippy`'s job, and
clippy is better at them. Plumbline's rules are about **what goes wrong on
chain**: authorization, storage lifetime, reinitialization, arithmetic on
token-sized integers, error visibility to callers.

`Meta.Why` is the filter. If you cannot write a sentence about what a user of
the contract loses, it is not a Plumbline rule.

**Would reconsider if:** nothing to reconsider — propose it to clippy.

## It is not an audit, and does not imply one

A clean Plumbline run means six specific rules found nothing. It is not a
statement that a contract is safe, and the README does not make that claim.

This is the failure mode the project most tries to avoid, which is why the
sample contract must be **completely** clean in CI and why the corpus findings
are hand-classified and checked in: a tool whose silence is unearned is worse
than no tool, because silence reads as reassurance.

**Would reconsider if:** never.

## It will not grow a rule without corpus evidence

A new rule needs a real finding in a real contract — repository, commit, file,
line. Not a plausible vulnerability class, not a CVE in another ecosystem, not
a pattern from a blog post.

The reason is on the record. `contractmeta-missing` shipped in #27 reporting
**149 of 153** contract declarations in the corpus. Every finding is factually
correct and the rule is still wrong, because a rule that fires on 97% of
idiomatic contracts is not finding defects, it is disagreeing with the
ecosystem.

**Would reconsider if:** nothing. This one is the project.

## It will not rank severities in `internal/rule`

`SeverityError`, `SeverityWarning` and `SeverityNote` are deliberately
unordered where they are defined. A rule declares a default; which severities
fail a build is **policy**, and it lives in the CLI's `--fail-on` and in
`.plumbline.toml`.

**Would reconsider if:** someone finds a case where a rule must reason about
its own severity relative to another's. That would be a design smell worth
looking at directly.

## It does not talk to the network

The binary reads files and writes findings. No telemetry, no rule downloads,
no version checks. `make corpus` fetches third-party repositories, but that is
a development target, not something the tool does on a user's CI.

**Would reconsider if:** never. It runs in other people's CI on other people's
unreleased contract source.

## It is not multi-language

Soroban contracts in Rust. Not Solidity, not Move, not the Go or JavaScript
SDKs.

**Would reconsider if:** the rules themselves turn out to generalise. They
mostly encode Soroban host semantics — TTL, `require_auth`, contract error
codes — so they probably do not.

---

See also:

- [threat-model.md](threat-model.md) — what the rules cover and the longer list
  of what they do not, including why several gaps are *not* backlog items
- [adr/](adr/) — the decisions behind several of these entries, with their costs
- [spikes/](spikes/) — the measurements two of these entries rest on
- [maintainer-owned-areas.md](maintainer-owned-areas.md) — who reviews what,
  rather than what the tool does
