# ADR-0004 — rules are registered in an explicit list

**Status:** accepted. **Date:** 2026-08 (recorded 2026-12-11).

## Context

Go's conventional plugin pattern is `init()` registration: each rule file calls
`register(MyRule{})` in an `init`, and the set assembles itself from whatever
is linked in. It means adding a rule touches exactly one file.

## Decision

```go
func all() []rule.Rule {
	return []rule.Rule{
		ContractmetaMissing{},
		MissingAuth{},
		...
	}
}
```

One function, one line per rule, in [`rules/rules.go`](../../rules/rules.go).
`Default()` builds a `Registry` from it and panics on an invalid set — a
duplicate ID or a rule missing `Summary`, `Why` or `Fix` is a build mistake,
not a runtime condition, and `TestDefaultRegistry` catches it first.

## Consequences

**Adding a rule is a diff a reviewer can read end to end.** The set of things
Plumbline will say about your contract is a list, in one file, in alphabetical
order. With `init()` registration the set is "whatever got linked", which is
not reviewable.

**It is the hook the test harness hangs off.** `TestRuleFixtures` iterates the
registry, so one line in `all()` is simultaneously what makes the engine run a
rule and what makes the harness demand its two fixtures. There is no way to
ship a registered rule without fixtures.

**The cost is a real trap**, and it is documented because it cannot be removed:
a rule that is written but not registered leaves `go test ./rules/` **green**.
Nothing warns you — the harness is registry-driven, so an unregistered rule
does not exist as far as the tests are concerned. This is called out in
[adding-a-rule.md](../adding-a-rule.md) §2, in its checklist, and at the top of
the [FAQ](../contributor-faq.md)'s rule section, with
`./bin/plumbline --list-rules` as the check.

`init()` registration would not have that trap. It would instead have the much
worse one of a rule shipping because a file was linked, which nobody reviewed.

## Alternatives

**`init()` side effects.** Rejected above.

**Reflection or code generation over `rules/`.** Rejected: it removes the trap
by making the rule set implicit again, and adds a build step to a repository
whose whole contributor pitch is "one file, one line, two fixtures".
