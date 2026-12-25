# Spikes

Time-boxed investigations into a specific question, each ending in a
recommendation — or in an explicit statement that the decision is not mine to
make.

A spike exists when a question keeps coming up and nobody has measured it. It
is closed when the measurement exists, whether or not anything changes as a
result.

| | Question | Outcome |
| --- | --- | --- |
| [001](001-unchecked-arithmetic-precision.md) | Why is `unchecked-arithmetic` at 64%? | **Closed.** 20 of 21 false positives are unresolved `u32`. The obvious fix costs 17 of 38 true positives; resolve two more type sources instead. Implemented 2026-12-25: 64% to 95%, no true positive lost |
| [002](002-cross-module-ttl.md) | Should the TTL rule look across crates? | **Closed. No** — the naive fix trades 3 true positives for 1 false positive |
| [003](003-contractmeta-default-off.md) | What to do about a rule that fires on 97% of contracts? | **Open.** Recommend default-off; the decision is the maintainer's |

## What a spike has to contain

- **A question somebody actually asked**, not a survey of an area
- **A measurement**, with the command that produced it
- **The cost of the obvious fix**, measured rather than estimated — spike 001
  exists because the obvious fix turned out to be the wrong one
- **A recommendation**, or a statement of why the decision belongs to someone
  else and what they need in order to make it

A spike that ends in "more investigation needed" has not been done.
