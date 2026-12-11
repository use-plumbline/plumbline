# ADR-0002 — `Check` returns no error

**Status:** accepted. **Date:** 2026-08 (recorded 2026-12-11).

## Context

The obvious signature for a lint check is
`Check(*Context) ([]Finding, error)`. Nearly every Go interface that does work
returns an error, and omitting one invites the question of what happens when a
rule cannot do its job.

## Decision

```go
type Rule interface {
	Meta() Meta
	Check(*Context) []Finding
}
```

`Check` receives one **already-parsed** file and returns what it found. It does
no I/O, holds no state between files, and never sees another rule.

## Consequences

A rule inspecting an in-memory tree has nothing to fail at. There is no file to
open, no network call, no allocation it is expected to handle. An `error` return
would be permanently `nil` in every implementation, and a permanently-nil error
is worse than none: it implies a failure mode that does not exist, and the first
rule to return something there would be inventing a contract the engine has no
policy for.

Parse and I/O failures are the **engine's** problem, and the engine does not
swallow them: a file that does not parse appears in `Result.Skipped` with a
reason, and the JSON output emits it. A run that skipped the contract it was
pointed at is not a clean run.

The three properties that follow are what the rest of the design leans on:
rules run in any order, a rule is testable one at a time against a fixture, and
a new rule arrives as a self-contained pull request touching one file plus one
line of a list.

## Alternatives

**Return an error.** Rejected above.

**Let a rule panic to signal trouble.** Rejected: a panic in one rule would
end the run for all of them, and the engine would have to recover and
attribute it — more machinery than the non-existent failure mode earns.

**Give `Check` the raw bytes as well as the tree.** Rejected: `Node.Text()`
already carries the source, which is what removes the class of bug where a node
is read against the wrong buffer.
