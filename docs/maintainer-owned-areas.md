# Maintainer-owned areas

Some paths hold a pull request for a maintainer's review before it merges.
This page says which, and why each one.

**A hold is not a rejection.** It prints its reasons in the workflow log and a
maintainer picks it up. Plenty of good changes have to touch these paths; it
just means a person reads it first.

## The principle: blast radius, not gatekeeping

Plumbline's output is an assertion about someone else's contract.

A mistake in one rule is one wrong finding, in one place, caught by that rule's
own fixtures. A mistake in the engine, the parser boundary or the config schema
is silently wrong findings across *every* rule and *every* user at once — and
the quiet failure is the one that matters, because **a clean Plumbline run
reads as reassurance**. A wrong rule published under Plumbline's name is the
thing this project exists to avoid.

So the division is not by importance or by difficulty. It is by how far a
mistake travels.

## The list

<!-- maintainer-owned-paths:begin -->

| Path | Why |
| --- | --- |
| `internal/rule/` | The `Rule` interface, the registry, and the AST helpers every rule is built on |
| `internal/engine/` | File discovery, rule execution, and where severity is stamped onto findings |
| `internal/syntax/` | The parser boundary — a subtly wrong `Node` corrupts every rule's view of the tree |
| `internal/config/` | The `.plumbline.toml` schema, which is a compatibility promise ([RELEASING.md](../RELEASING.md)) |
| `internal/report/json.go` | The JSON wire format, also a compatibility promise ([json-output.md](json-output.md)). The rest of `internal/report` — text and GitHub output — is contributor surface |
| `action/` | The Action's runner script |
| `action.yml` | The Action's contract with every workflow that uses it |
| `.github/workflows/` | What CI checks |
| `.github/scripts/` | The merge gate's own decision logic |
| `.github/maintainer-owned-paths.txt` | This list. A list that does not protect itself can be shortened by the pull request it is judging |
| `.github/pull_request_template.md` | Its checkboxes are what the gate reads |
| `corpus/repos.txt` | What the corpus *is* — the pinned commits every published number is measured against |
| `corpus/baseline.txt` | What Plumbline currently reports on those 905 files |
| `corpus/run.sh` | How the corpus numbers are produced |
| `corpus/classify.sh` | How precision is reconciled against the hand verdicts |
| `.golangci.yml` | What "passing" means for everyone else |
| `Makefile` | Same |

<!-- maintainer-owned-paths:end -->

## Everything else is the contributor surface

Deliberately: **`rules/`**, **`testdata/`**, `cmd/plumbline/`, the rest of
`internal/report/`, `corpus/classification.tsv`, and all documentation.

A new rule is one file, one line in `all()`, and two fixtures — touching none
of the above. That is the shape the project is built around, and the gate is
set up so those contributions are not held up.

Two of those are worth calling out because the obvious guess is wrong:

- **`corpus/classification.tsv`** is open on purpose. It holds one reviewer's
  hand verdict on all 343 corpus findings, and there is no second opinion in
  the repository. The verdicts are checked in precisely so they can be argued
  with, and `make corpus-classify` catches an inconsistent one anyway.
- **`internal/report/`** is split. `json.go` defines a documented output
  format other people's tooling parses; the text and GitHub formatters are
  presentation, and a mistake there is visible immediately.

## One consequence worth knowing in advance

`corpus/baseline.txt` is on the list, so **a rule that moves the corpus
numbers always waits for a person.** That is not a new policy — CONTRIBUTING
has always said a change that alters what Plumbline reports across hundreds of
real contracts is "exactly what that check exists to put in front of a person"
— but until now the gate did not enforce it. Now it does.

If that is your pull request: update the baseline, say which rule moved and by
how much, update the tables in [corpus-run.md](corpus-run.md), and expect a
hold. The hold is the feature.

## How this list is kept honest

It used to live in three places — the gate's regex, `CONTRIBUTING.md`, and the
pull request template — "kept in sync by hand", in the gate's own words.

Now there is one copy, in
[`.github/maintainer-owned-paths.txt`](../.github/maintainer-owned-paths.txt).
The gate builds its match pattern from that file at runtime, reading the **base
branch's** copy, so a pull request cannot shorten the list that judges it.
`.github/scripts/owned-paths.test.sh` asserts that this page's table and the
pull request template's checkbox name exactly the same set, and CI runs it.

The gate's behaviour is pinned by 35 scenarios in
[`.github/scripts/merge-gate-scenarios/`](../.github/scripts/merge-gate-scenarios/),
run offline against stubbed API responses. Fourteen of them exist because a
probe found a real hole: before this was written, a pull request editing
`.github/scripts/merge-gate.sh` — the gate's own decision logic — **merged
automatically**, as did one editing `corpus/baseline.txt`. `.github/workflows/`
was protected but the script the workflow calls was not, which is protection in
name only.

Those were two of six holes. The other four, and the residual risks that were
accepted rather than fixed, are in [merge-gate-review.md](merge-gate-review.md).

## Working on a maintainer-owned path

Not discouraged. If your rule needs something from `internal/rule/` or
`internal/syntax/` that is not there yet, add it — a rule wanting a tree-sitter
API directly is the signal that `internal/syntax` is missing an accessor, and
that is the right fix.

Say in the pull request what you needed and why. That is the whole extra cost.

## See also

- [non-goals.md](non-goals.md) — what the tool will not do, as opposed to who
  reviews what
- [contributor-faq.md](contributor-faq.md)
- [adding-a-rule.md](adding-a-rule.md) §9, on getting a rule merged
