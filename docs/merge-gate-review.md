# Merge gate review

A review of [`.github/scripts/merge-gate.sh`](../.github/scripts/merge-gate.sh),
the script that decides whether to merge somebody's pull request without a
human reading it.

Reviewed 2026-12-11 against `main`. **Six holes were found and closed.** The
method and the residual risks are both below, because a review whose findings
you cannot reproduce is not worth much.

## Method

Not by reading. Every finding here came from the gate's own offline harness,
[`merge-gate.test.sh`](../.github/scripts/merge-gate.test.sh), which stubs `gh`
and feeds canned API responses.

The probe is always the same shape: copy `01-clean-rule-pr` — the scenario
known to merge — change **one** thing, and see whether it still merges. A
scenario that merges when it should not is a hole; one that holds when it
should not is a false hold, which is milder but still costs somebody a day.

```sh
.github/scripts/merge-gate.test.sh     # 35 scenarios
```

It needs no network, verified by running it inside `unshare -rn`. It does need
`jq` and `awk`, and it **exits 2 without them** rather than reporting passes:
a gate that crashes holds by construction, so 15 of the original 21 scenarios
once went green on a machine with no `jq`.

## Gate by gate

| | Checks | Probed with | Verdict |
| --- | --- | --- | --- |
| 1 | No maintainer-owned path touched | 8 scenarios, one per path class | **2 holes, fixed** |
| 2 | No `go.mod`/`go.sum` change | `06-new-dependency` | sound |
| 3 | The template's checklist is ticked | fabricated checklist; boxes in a code fence | **1 hole + 1 false hold, both fixed** |
| 4 | Every other check finished and passed | pending, failing, self-check, all-skipped | **1 hole, fixed** |
| 5 | No outstanding request for changes | 5 scenarios incl. multi-reviewer and ordering | sound |
| 6 | CodeRabbit's verdict, where there is one | absent, clean, actionable, unparseable, impostor | **1 hole, fixed** |

## What was wrong

### Gate 1 — the gate did not protect itself

A pull request touching **`.github/scripts/merge-gate.sh`**, the gate's own
decision logic, merged automatically. `.github/workflows/` was on the protected
list; the script the workflow calls was not. So was `corpus/baseline.txt`, the
file that records what Plumbline reports about 905 real files.

Fixed by moving the list to
[`.github/maintainer-owned-paths.txt`](../.github/maintainer-owned-paths.txt),
read at runtime from the **base branch's** checkout — which
`pull_request_target` guarantees — so a pull request cannot shorten the list
that judges it. Writing it that way exposed a third hole immediately, caught by
a scenario rather than by thought: **the list did not protect itself.**

Scenarios 22–27. Full list and rationale in
[maintainer-owned-areas.md](maintainer-owned-areas.md).

### Gate 3 — any one ticked box was enough

The gate counted the boxes **in the body** and held if any were unticked. A
body whose checklist had been deleted and replaced with

```markdown
- [x] looks good to me
```

has zero unticked boxes, and merged.

Fixed by taking the required count from `pull_request_template.md` itself, read
from the base branch. The template is maintainer-owned, so a pull request
cannot shrink the number of boxes it has to tick. Scenario 28.

The same change fixed a **false hold** in the other direction: boxes inside a
fenced code block were counted, so a documentation change that quoted the
checklist — entirely plausible here — was held by an unticked box in an
example. Fences are now stripped before counting. Scenario 29.

### Gate 4 — a run where everything was skipped read as verified

`skipped` and `neutral` were tolerated per check so that a conditional job
would not block a merge. Tolerating them one at a time meant that **all four
CI jobs being skipped** satisfied the gate. Nothing had actually run.

Fixed: at least one check must have concluded `success`. Scenario 30.

### Gate 6 — the bot's identity was a substring match

The CodeRabbit verdict was found with `test("coderabbit"; "i")` against the
commenter's login, and the **newest** matching comment won. So any account
whose name merely *contains* "coderabbit" could post after the real bot and
overwrite its verdict:

```json
[{"user": {"login": "coderabbitai[bot]"}, "body": "Actionable comments posted: 3"},
 {"user": {"login": "coderabbit-fan"},    "body": "Actionable comments posted: 0"}]
```

That merged. Anyone can register such a name.

Fixed by matching the login exactly against the bot's known accounts. Scenarios
31 and 35 cover both the comments path and the reviews path.

CodeRabbit is not installed on this repository today, so the hole was latent —
but gate 6 exists precisely for when it is, and a latent bypass in the
authorization path is still a bypass.

## What it gets right

Worth recording, so a later change does not "simplify" these away.

- **It never checks out pull request code.** `pull_request_target` carries a
  write token and runs the base branch's workflow. The gate inspects metadata
  through the API only, and the workflow carries a comment saying not to add a
  `ref:`.
- **It excludes its own check run from the pending count.** The gate's check is
  necessarily `in_progress` while it evaluates, so counting it would make it
  wait for itself forever. Two scenarios pin this and the test file says never
  to delete them.
- **It fails closed.** A missing `pull_request_template.md`, a missing path
  list, or a list that parses to nothing all exit 1 rather than proceeding.
  Verified by removing each file and measuring the status, not by reading the
  branch.
- **Gate 5 is right about reviews**, which is easy to get wrong. An approval
  from a *different* reviewer does not clear an outstanding request; a plain
  `COMMENTED` review is not a withdrawal; and approve-then-request-changes
  leaves the request standing. Scenarios 32–34.
- **A hold is not a rejection**, and it prints its specific reasons. The script
  exits 0 on a hold, so a held pull request is not a red check.

## Residual risks, accepted

Stated rather than fixed, with the reason.

1. **Gate 3 counts boxes; it does not match each box's text.** A deliberately
   fabricated six-box checklist passes. Accepted because gates 1, 2 and 4 are
   mechanical and independent of anything the author claims — the checklist
   only ever covered attestations, such as "SDK claims verified". Matching text
   would hold every pull request that reworded a line.
2. **Adding a box to the template holds every open pull request** until each
   author re-copies the checklist. Correct behaviour, but worth doing when
   little is in flight.
3. **`SELF_CHECK` is excluded by exact name.** An app posting a check run named
   `check the merge gates` would be excluded from the pending and failing
   counts. Requires installing an app and naming a check deliberately.
4. **A CodeRabbit *review* verdict is preferred over a newer *comment*
   verdict.** Both come from the real bot now, but the review could be the
   staler of the two.
5. **Gate 4 reads check runs, not legacy commit statuses.** Everything here is
   GitHub Actions, so nothing posts a commit status today.
6. **The gate does not check which branch the pull request targets.** A
   fully-green pull request into a non-default branch would auto-merge into it.

## One interaction introduced on 2026-12-11

Branch protection now requires the four CI contexts with **`strict: true`** —
branches must be up to date before merging — while the repository has
`allow_update_branch: false`, so there is no "Update branch" button.

A pull request that falls behind `main` will therefore sit with auto-merge
armed and never merge until its author rebases. Before protection, `--auto`
merged immediately. This is not a bug in the gate, and nothing in it needs
changing, but it is a new way for a correct pull request to stall quietly.

Enabling `allow_update_branch` is the cheap fix and is a repository setting —
[human-steps.md](human-steps.md) entry 6.

## Probing it yourself

```sh
S=.github/scripts/merge-gate-scenarios
cp -r $S/01-clean-rule-pr $S/99-my-probe
printf 'MERGE' > $S/99-my-probe/expect     # assert what you BELIEVE
# change exactly one of pr.json / files.json / check-runs.json /
# reviews.json / comments.json
.github/scripts/merge-gate.test.sh
```

Set `expect` to what you believe will happen, not to what you want. Five of
this review's findings are scenarios where the belief was `MERGE`, the result
was `MERGE`, and the belief was wrong.
