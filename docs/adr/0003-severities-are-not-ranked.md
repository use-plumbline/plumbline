# ADR-0003 — severities are not ranked where they are defined

**Status:** accepted. **Date:** 2026-08 (recorded 2026-12-11).

## Context

Plumbline has three severities. Something has to decide which of them fails a
build. The tempting place is next to the constants, as an integer ordering or a
`Severity.AtLeast` method.

## Decision

```go
const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityNote    Severity = "note"
)
```

Strings, deliberately unordered, in `internal/rule`. A rule declares a
**default** severity in its `Meta`. Which severities fail a run is decided by
the CLI's `--fail-on` and by `.plumbline.toml`, and the engine stamps the final
severity onto each finding so configuration is consulted in one place rather
than by every rule.

## Consequences

**A rule cannot reason about its own importance relative to another's**, which
is the point. "Is this more serious than that" is a question about a project's
risk tolerance, not about a syntax tree, and a rule that answered it would be
encoding one user's policy for all of them.

**Severity is advice.** A rule must not assume its findings keep the severity
it declared — configuration may lower `missing-auth` to a note or raise
`panic-in-contract` to an error, and
[`docs/configuration.md`](../configuration.md) says so.

**The ranking does exist**, once, in the CLI, where `--fail-on` turns a
threshold into an exit code. That is the only place in the repository that
knows one severity is worse than another.

**Cost:** the mapping is duplicated conceptually between `--fail-on` and the
GitHub annotation levels in `internal/report`. Both are presentation, both are
tested, and neither is `internal/rule`.

## Alternatives

**An integer severity.** Rejected: ordering becomes arithmetic and every rule
can do it.

**A single `Severity.Blocking` bool.** Rejected: it bakes one project's
threshold into the rule and leaves no room for `note`.
