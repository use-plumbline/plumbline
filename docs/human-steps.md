# Steps that need the maintainer

Things that cannot be done from a working directory: anything touching GitHub
settings, issues, releases, or a push to a protected or default branch. Each
entry says what to run or click, and what it is for.

Checked against the repository on 2026-12-10.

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

## 3. Set required status checks on `main`

As of 2026-12-10 `main` has **no branch protection and no rulesets**:

```sh
gh api repos/use-plumbline/plumbline/branches/main/protection   # 404, "Branch not protected"
gh api repos/use-plumbline/plumbline/rulesets                   # []
```

CI and the auto-merge gate are therefore both advisory. This has cost real
breakage three times: pull requests #27, #28 and #29 all merged onto a red
`main`, and after #29 `main` did not compile at all. In #29's case the gate
correctly held the pull request — "no checklist", "no check runs reported yet" —
and it was merged by hand anyway, because nothing stopped that.

The four check names to require, exactly as they appear:

| Check |
| --- |
| `Go` |
| `Corpus` |
| `Sample contract` |
| `GitHub Action` |

```sh
gh api -X PUT repos/use-plumbline/plumbline/branches/main/protection \
  -H 'Accept: application/vnd.github+json' \
  -f 'required_status_checks[strict]=true' \
  -f 'required_status_checks[contexts][]=Go' \
  -f 'required_status_checks[contexts][]=Corpus' \
  -f 'required_status_checks[contexts][]=Sample contract' \
  -f 'required_status_checks[contexts][]=GitHub Action' \
  -F 'enforce_admins=false' \
  -F 'required_pull_request_reviews=null' \
  -F 'restrictions=null'
```

`enforce_admins=false` leaves your own pushes and merges unblocked. Note what
that means given the history: all three bad merges were admin merges, so only
`enforce_admins=true` would have prevented them. That is a trade about your own
workflow and it is yours to make.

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
