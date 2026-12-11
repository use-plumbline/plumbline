# Architecture decision records

Decisions that shape what a rule can be, written down after the fact so the
reasoning is arguable rather than folklore. Each one says what was decided,
what it costs, and what was rejected.

These are **records, not plans.** Every decision here is already in the code.

| | Decision | Cost worth knowing |
| --- | --- | --- |
| [0001](0001-tree-sitter-behind-a-facade.md) | tree-sitter lives behind `internal/syntax` | a new accessor is a maintainer-owned change |
| [0002](0002-check-returns-no-error.md) | `Check` returns no error | none; the failure mode does not exist |
| [0003](0003-severities-are-not-ranked.md) | severities are unordered where defined | the ranking lives in the CLI, once |
| [0004](0004-rules-are-an-explicit-list.md) | rules are an explicit list, not `init()` | an unregistered rule leaves the suite green |
| [0005](0005-the-corpus-is-pinned.md) | the corpus is pinned and its counts are required | a stale baseline looks like a failing build |
| [0006](0006-one-file-at-a-time.md) | rules see one file at a time | two measured blind spots, one of them fixable |
| [0007](0007-no-autofix.md) | Plumbline does not fix anything | `contractmeta-missing` would genuinely benefit |

## Related

- [../spikes/](../spikes/) — time-boxed investigations, each ending in a
  decision or an explicit refusal to decide
- [../non-goals.md](../non-goals.md) — what the tool will not do, with what
  would have to change
- [../architecture.md](../architecture.md) — how the pieces fit together now

## Writing one

An ADR is worth writing when someone would reasonably do it differently and the
reason not to is not obvious from the code. If the code makes the reason
obvious, the code is the record.

Keep the **Consequences** section honest: an ADR that lists only benefits is
advocacy, and it will be believed by somebody who then cannot work out why
their change is hard.
