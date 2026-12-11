# Spike 003 — what to do about `contractmeta-missing`

**Status:** open. **Recommendation: ship it default-off.** The decision is the
maintainer's — [issue #31](https://github.com/use-plumbline/plumbline/issues/31)
and [human-steps.md](../human-steps.md) entry 2.

## The question

`contractmeta-missing` reports **149 findings across 153 contract
declarations** in the corpus — 97%. Every one is factually correct: the
metadata really is absent.

It is also the rule most likely to make somebody uninstall Plumbline, and it
currently blocks a clean release, because `main` has six rules and `v0.1.0`
shipped three. Cutting `v0.2.0` ships this rule to everyone.

## Why a correct rule can still be wrong

The rule has **100% precision (n=149)** — the highest of any rule Plumbline
ships. That number is also meaningless here, and the reason is worth stating
plainly:

> A rule that fires on 97% of idiomatic contracts is not finding defects. It is
> disagreeing with the ecosystem.

Precision measures whether a finding is *true*. It does not measure whether a
finding is *worth reporting*. These are the only two rules in the repository
where the two come apart:

| Rule | Precision | Hit rate against eligible files | Useful? |
| --- | --- | --- | --- |
| `missing-auth` | 75% (n=24) | 26 findings / 905 files | yes |
| `contractmeta-missing` | 100% (n=149) | 149 / 153 declarations | no |

A user who runs Plumbline on their contract and sees one `missing-auth` finding
learns something. A user who sees a `contractmeta-missing` finding on every
contract they have ever written learns to pass `--fail-on error`, and then they
never see `missing-reinit-guard` either.

## The options

### 1. Delete the rule

Rejected. Authored `contractmeta!` is genuinely useful — it is how a deployed
contract carries its own version and repository — and the rule is correct. The
problem is the default, not the check.

### 2. Ship it default-off — recommended

Keep the rule, keep its severity at `note`, and have the default configuration
not enable it. A user who wants it opts in through `.plumbline.toml`.

This is the smallest change that resolves the tension. It also matches what the
severity already says: `note` is the lowest severity and does not fail a build
at the default `--fail-on error`. Default-off makes that explicit rather than
relying on the user's threshold.

**There is no default-off mechanism today**, and that is part of the work.
[`internal/config`](../../internal/config/config.go) has a `Disabled` set, but
it is populated only from the user's file — a project can already write

```toml
[rules]
contractmeta-missing = "off"
```

and nothing ships disabled. So this option means adding a default-disabled set
somewhere, and the place matters: putting it in `internal/config` keeps the
engine ignorant of policy, which is the existing division
([ADR-0003](../adr/0003-severities-are-not-ranked.md) is the same split for
severity). Removing the rule from `all()` would be the wrong way to do it,
because then `--list-rules` and `--explain` would stop knowing about a rule
that still exists.

**Cost:** `internal/config` is maintainer-owned and the default rule set is a
compatibility-adjacent decision. The corpus baseline moves by 149 findings,
which is a large diff and exactly the kind the corpus check exists to put in
front of a person.

### 3. Narrow it

Report only where the contract looks published — a `Cargo.toml` with a
`repository` field, say. Rejected for now: it is cross-file, which
[non-goals.md](../non-goals.md) rules out, and it would trade a clear rule for
a heuristic one.

### 4. Leave it and ship

Rejected. It makes the first impression of Plumbline a wall of findings about
metadata, on a tool whose entire argument is that it is quiet on correct code.

## Why this is the maintainer's call and not mine

Three reasons, and they are not about deference:

1. **It changes the default output for every user**, which is a product
   decision rather than a correctness one. There is no measurement that settles
   it; I have given the numbers and they do not decide it.
2. **It touches `internal/config`**, which is maintainer-owned because the
   schema is a compatibility promise.
3. **It gates the release.** Cutting `v0.2.0` without settling this ships the
   rule on by default to everyone who upgrades, and that is hard to walk back —
   a later default-off is itself a breaking change to someone's CI.

## What has to be true to close this

- The decision is recorded, in the issue or in an ADR
- If default-off: a default-disabled set exists, a test asserts
  `contractmeta-missing` is in it and that `--list-rules` still shows it, `corpus/baseline.txt` moves by 149
  findings with that stated in the pull request, and
  [corpus-run.md](../corpus-run.md) and [configuration.md](../configuration.md)
  both say how to turn it on
- Either way, `RELEASING.md` is followed and the release is verified by
  executing it
