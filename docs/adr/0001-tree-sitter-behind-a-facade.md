# ADR-0001 — tree-sitter lives behind `internal/syntax`

**Status:** accepted. **Date:** 2026-08 (recorded 2026-12-11).

## Context

Rules need a syntax tree. tree-sitter is the only practical way to parse Rust
without a Rust toolchain, and its Go bindings are cgo wrappers over C with
pointer-shaped node types whose lifetime is tied to a tree that must be closed.

A rule written against that API names the parser. Six rules written against it
name the parser six times, and the parser becomes unreplaceable.

## Decision

`internal/syntax` wraps tree-sitter and exposes `Node`, a **value** carrying
the source it was parsed from. `rule.Node` is a type alias for it, so a rule
imports one package. No other package imports tree-sitter, and
[`parser_confined_test.go`](../../internal/syntax/parser_confined_test.go)
walks every non-test `.go` file in the repository and fails if one does.

An absent node is the zero `Node`, which reports `false` from `Valid()` and on
which every accessor returns a zero value rather than panicking — so a rule can
chain lookups and check once at the end.

## Consequences

**Good.** A rule is reviewable by someone who has never heard of tree-sitter.
`Text()` needs no argument, so no caller can read a node against the wrong
buffer. Upgrading the grammar is a change to one package.

**Bad.** Every accessor a rule needs must be added to the facade first, and
that is a maintainer-owned path, so a contributor who needs one waits for a
review. This is a real cost and it is the right one: a subtly wrong `Node`
corrupts every rule's view of the tree at once.

**Cost paid once.** The facade is 170 lines and exposes nine accessors plus
`Walk`. It has not needed widening often.

## Alternatives

**Expose tree-sitter directly.** Rejected: it makes the parser permanent and
puts pointer lifetimes in front of contributors whose change is a 40-line rule.

**Write a Rust parser.** Rejected on effort, and it would be worse at error
recovery, which matters because half-written contracts must still parse into
something walkable.

**Use `rustc`/`syn`.** Rejected: it requires a Rust toolchain, which today
nobody needs in order to build or run Plumbline. See
[non-goals.md](../non-goals.md).

## Notes

[`internal/syntax/fuzz_test.go`](../../internal/syntax/fuzz_test.go) asserts
the facade's documented promises against arbitrary bytes, because this is the
one package whose input is genuinely hostile. 251,042 executions found nothing.
