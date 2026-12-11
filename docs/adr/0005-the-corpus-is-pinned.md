# ADR-0005 — the corpus is pinned by commit and its counts are a required check

**Status:** accepted. **Date:** 2026-09, extended 2026-12 (recorded
2026-12-11).

## Context

Plumbline's central claim is that its rules stay quiet on correct code.
Fixtures cannot establish that: a fixture proves a rule fires on code written
to make it fire, and says nothing about code written by people who have never
heard of Plumbline.

`contractmeta-missing` shipped in #27 firing on 96% of real contracts. Nothing
in CI could have told anyone that at the time.

## Decision

Three parts, and the third is what makes the first two load-bearing.

1. **Twelve third-party repositories pinned by commit** in
   [`corpus/repos.txt`](../../corpus/repos.txt), fetched single-revision. 905
   files, three of the repositories chosen because they are expected to be
   clean.
2. **A recorded baseline.** [`corpus/baseline.txt`](../../corpus/baseline.txt)
   holds the per-rule counts. Because the corpus is pinned, **the numbers move
   only when Plumbline moves.**
3. **`make corpus-check` is a required status check.** A difference against the
   baseline fails CI, so a change that alters what Plumbline says about 905
   files of real contracts arrives as a diff rather than as a surprise after
   release.

Every finding is additionally hand-classified in
[`corpus/classification.tsv`](../../corpus/classification.tsv), and
`make corpus-classify` reconciles the published precision figures against those
verdicts so the two cannot drift.

## Consequences

**Every number in [corpus-run.md](../corpus-run.md) comes from a recorded
command.** That is the property the document is for.

**A rule that adds findings cannot ship quietly.** The author must update the
baseline, say which rule moved and why, and update the published tables.
`corpus/baseline.txt` is maintainer-owned, so such a change is also held for
review — which CONTRIBUTING always said was the intent, though the merge gate
did not enforce it until 2026-12-11.

**It is cheap.** The corpus job runs in about 40 seconds in CI, because pinning
means fetching single commits rather than cloning branches. Corpus breadth is
close to free.

**The cost is that the baseline can be stale rather than wrong**, and a stale
baseline looks like a failing build to whoever next opens a pull request. This
has happened. `make corpus-classify` was added after the classification fell 18
findings behind the tool and the published precision was computed over the wrong
set.

**It does not measure recall.** The corpus tells us what Plumbline says about
real contracts. It cannot tell us what Plumbline missed, and no amount of
pinning fixes that. [corpus-run.md](../corpus-run.md) says so.

## Alternatives

**Vendor the corpus.** Rejected: hundreds of megabytes in the repository, and
licence questions for twelve third-party codebases.

**Track branch tips.** Rejected: the counts would move when somebody else's
repository moved, which makes the baseline diff meaningless — the signal
Plumbline changed would be indistinguishable from noise.

**Advisory rather than required.** Rejected. It was advisory, and three pull
requests merged onto a red `main`.
