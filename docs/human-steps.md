# Steps that need the maintainer

Things that cannot be done from a working directory: anything touching GitHub
settings, issues, releases, or a push to a protected or default branch. Each
entry says what to run or click, and what it is for.

Checked against the repository on 2026-12-10; entry 3 acted on 2026-12-11.

---

## 1. Name a branch, or say that `main` is fine — **settled 2026-12-10**

The maintainer chose `main`. Session 5 pushed `51c7794..d01d40a`, seven
commits, and CI passed on all four jobs
([run 48543713961](https://github.com/use-plumbline/plumbline/actions/runs/48543713961)).

**The question is still open for future sittings**, because the standard still
asks for a named branch. If the answer stays `main`, that is worth writing into
`CONTRIBUTING.md` rather than re-asking every sitting. The original entry
follows, for the record.

---

The working standard for this repository now says to work on a feature branch
the maintainer names and never to push `main`, `master`, the default branch or
any `automation/*` branch. No branch was named for this sitting, and the
existing history is all on `main` — including commit `6631140`, which was
already unpushed when the sitting started.

So the commits are local and the protocol's instruction in that case is to stop
at the push, record it, and say so. That is this entry.

Either:

```sh
# (a) keep working on main, as every previous sitting did
git -C <clone> push origin main
```

or:

```sh
# (b) move the sitting onto a branch and push that instead
git -C <clone> switch -c <branch-you-name>
git -C <clone> push -u origin <branch-you-name>
```

Option (b) is the one the standard asks for. It needs a name from you, because
inventing one defeats the point of the rule.

## 2. Decide whether to cut a release

`v0.1.0` is the only published tag and it contains **three** rules:
`missing-auth`, `panic-in-contract`, `unchecked-arithmetic`. `main` has six —
those three plus `contractmeta-missing`, `missing-reinit-guard` and
`missing-ttl-extension`.

Anyone following the README's own instruction to pin `@v0.1.0` gets three
rules. The README says so explicitly, so nothing is currently misleading, but
the evidence in [corpus-run.md](corpus-run.md) is measured on `main` and
describes a Plumbline nobody can install.

Three options, in the order I would take them:

1. **Cut `v0.2.0` from `main`.** Under [RELEASING.md](../RELEASING.md) a new
   rule is at least a minor, and three new rules certainly are. It makes the
   evidence document describe the artifact. `contractmeta-missing` would ship
   reporting 149 of 153 contract declarations, which is the thing
   [issue #31](https://github.com/use-plumbline/plumbline/issues/31) exists to
   decide, so I would settle #31 first — most likely by defaulting that rule
   off.
2. **Settle #31, then cut.** Slower, and the better order.
3. **Do not cut.** Then keep the tag-versus-main wording in README,
   `corpus-run.md` and `adding-a-rule.md` exactly as it is. It is correct
   today and it is load-bearing.

I have not cut anything: releases are yours.

## 3. Set required status checks on `main` — **done 2026-12-11**

`main` is now a protected branch. Four CI jobs are required and the branch is
up-to-date-before-merge:

```sh
gh api repos/use-plumbline/plumbline/branches/main/protection
# strict:         true
# contexts:       Go, Corpus, Sample contract, GitHub Action
# checks pinned:  app_id 15368 (GitHub Actions)
# enforce_admins: false
# force pushes:   false
# deletions:      false
```

Each required context is pinned to the GitHub Actions app, so a status posted
by any other app or a personal token cannot satisfy it.

`check the merge gates` is deliberately **not** required. It is the auto-merge
gate's own job, and it runs on `pull_request_target` and `workflow_run` rather
than on each commit, so requiring it would both make the gate a precondition
for the merge it controls and leave the context absent on direct pushes.

### What is still yours

`enforce_admins=false` leaves your own pushes and merges unblocked, which is
what keeps the "work on `main`" answer from entry 1 workable. Given the
history, that is also the part that does not bite: pull requests #27, #28 and
#29 all merged onto a red `main`, and all three were admin merges, so only
`enforce_admins=true` would have stopped them. The protection added today
stops a *non-admin* contributor from merging a red pull request. It does not
stop you.

Flipping it is one call, and it would then also block your direct pushes to
`main`:

```sh
gh api -X POST repos/use-plumbline/plumbline/branches/main/protection/enforce_admins
# and to undo:
gh api -X DELETE repos/use-plumbline/plumbline/branches/main/protection/enforce_admins
```

The admin bypass is confirmed against the live rule. Pushing `bb294b5` to
`main` after the protection was in place printed

```
remote: - 4 of 4 required status checks are expected.
```

and completed anyway. The rule is being evaluated; `enforce_admins=false` is
what lets the push past it.
## 4. Issues

27 are open. I do not open, label or close issues.

Nothing from this sitting needs a new issue. Two existing ones are worth
reading in light of the current evidence:

- **#31**, the `contractmeta-missing` rate. Now measured at 149 of 153
  contract declarations (97%) across twelve repositories. It is the decision
  that gates a clean release.
- **#32**, corpus expansion. Largely satisfied: the corpus is twelve
  repositories and 905 files, with three controls. Worth re-scoping or closing
  rather than leaving as written.

## 7. Decide whether to raise the `go` directive

`go.mod` declares `go 1.23` and carries no `toolchain` line, so CI's
`go-version-file: go.mod` resolves the newest 1.23 patch, 1.23.12.

`govulncheck` is green — nothing Plumbline *calls* is affected — but the same
scan reports **65 advisories in the standard library it builds against**, and
every one of them is stdlib rather than one of Plumbline's four dependencies:

```
make vulncheck                      # green: 0 called
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 -show verbose ./... \
  | grep -oE 'Found in: [^ ]+@[^ ]+' | sed 's/Found in: //; s/@.*//' \
  | sort | uniq -c | sort -rn
#   61 stdlib
#    3 os
#    1 internal/syscall/unix
```

Go 1.23 is two major releases behind and no longer gets fixes, so patching
further within 1.23 will not clear them.

The trade is yours because it is a contributor-facing decision: raising the
directive raises the Go version every contributor must install, and
[first-15-minutes.md](first-15-minutes.md) already documents that Ubuntu 24.04
ships 1.22.2 and that the resulting error looks like a network fault.

```sh
# in go.mod, then: go mod tidy && make test && make lint
go 1.25
```

There is already a second, smaller symptom. The pinned scanner cannot be
**built** with the project's Go. `setup-go` sets `GOTOOLCHAIN=local`, and
`govulncheck` v1.10.0 declares `go >= 1.26.0`, so the first run of the Deep
checks workflow failed with:

```
golang.org/x/vuln@v1.10.0 requires go >= 1.26.0
(running go 1.23.12; GOTOOLCHAIN=local)
```

That is worked around by setting `GOTOOLCHAIN=auto` for the install step alone,
so the scanner is built with a newer toolchain while the *scan* still runs
against the project's Go — otherwise the 65 advisories would vanish from the
report without anything having been fixed. The workaround is correct but it is
a workaround, and tooling requiring a newer Go will keep happening.

My reading: raise it. Nothing in the codebase needs 1.23 specifically, the
released binary is the artifact other people run in their CI, and "none of the
65 are reachable from our code" is a narrower claim than it sounds — it is true
of today's call graph, not of the next rule somebody adds.

## 6. Enable "Allow update branch"

Required status checks were set on 2026-12-11 with **`strict: true`** —
branches must be up to date before merging. The repository has
`allow_update_branch: false`, so there is no "Update branch" button on a pull
request.

The combination means a pull request that falls behind `main` sits with
auto-merge armed and never merges until its author rebases, with nothing
saying so. Before protection, `--auto` merged immediately.

```sh
gh api -X PATCH repos/use-plumbline/plumbline -F allow_update_branch=true
```

The alternative is dropping `strict`:

```sh
# keeps the four required checks, stops requiring branches to be current
gh api -X PATCH repos/use-plumbline/plumbline/branches/main/protection/required_status_checks \
  -F strict=false
```

I would enable the button rather than drop `strict`. `strict` is what stops
two individually-green pull requests from merging into a broken `main`, which
is a failure this repository has already had three times. Context in
[merge-gate-review.md](merge-gate-review.md).

## 5. Two labels the new issue forms would use

The four forms in
[`.github/ISSUE_TEMPLATE/`](../.github/ISSUE_TEMPLATE/) reference only labels
that already exist, so they work as they are. Two more would classify the
incoming reports better, and creating labels is a repository change:

```sh
gh label create false-positive \
  --description "A rule fired on correct code" --color fbca04
gh label create missed-detection \
  --description "A real defect no rule reported" --color d4c5f9
```

Then add them to the `labels:` list in `1-false-positive.yml` and
`2-missed-detection.yml`. A form naming a label that does not exist loses the
label silently, which is why they are not referenced yet.
