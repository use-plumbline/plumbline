# Spike 001 — why `unchecked-arithmetic` is at 64%

**Status:** closed, with a recommendation. Implemented on 2026-12-25 in
[`rules/local_types.go`](../../rules/local_types.go): 59 findings became 40, 19
of the 20 `u32` false positives went away, and no true positive was lost. The
one left is a `u32` typed by its function's own return type, issue #33. The
text below is the spike as written, before the change.
**Measured:** 2026-12-11, against the twelve-repository corpus at
[`corpus/repos.txt`](../../corpus/repos.txt).

## The question

`unchecked-arithmetic` is the weakest rule Plumbline ships: **64% precision
over 59 findings**, against 93–100% for every other rule
([corpus-run.md](../corpus-run.md)). It is named as the weakest rule in that
document's Limitations section, and nothing said *why*.

Two hypotheses were worth separating:

1. The rule's idea is wrong, and token-sized arithmetic cannot be recognised
   syntactically at a useful precision.
2. The rule's idea is right and its **type resolution is too shallow**.

## What the 21 false positives are

Hand verdicts in [`corpus/classification.tsv`](../../corpus/classification.tsv),
grouped by their recorded reason:

| Reason | Count |
| --- | --- |
| `u32` vote counter, not a token amount | 6 |
| `u32` proposal id, not a token amount | 6 |
| `u32` confirmation counter, not a token amount | 4 |
| `u32` transaction id / proposal counter / counter / accumulator | 4 |
| multiplication of two compile-time constants | 1 |

**Twenty of twenty-one are `u32` values that are not token amounts.** That is
not a rule whose idea is wrong. It is a rule that cannot see a type.

## The mechanism

The rule has a three-valued width model —
`widthNarrow` (≤64 bits), `widthWide` (`i128`/`u128`), `widthUnknown` — and
reports on:

```go
switch maxWidth(exprWidth(left, scope), exprWidth(right, scope)) {
case widthWide, widthUnknown:
```

`widthUnknown` fires. That is a deliberate fail-loud choice, and it is where
every one of the 20 `u32` false positives comes from: the values are `u32`, the
rule simply cannot tell, and it reports anyway.

Confirmed in source. `scout-soroban-examples/governance` line 205:

```rust
if proposal.positive_votes * 100 >= (total_votes * percentage) {
```

`positive_votes` is declared eleven lines earlier in the same file:

```rust
pub positive_votes: u32,
```

A **struct field**. `fnScope` resolves parameters and `let` bindings; it does
not resolve field types, so the expression is `widthUnknown`.

## What the obvious fix costs — measured, not estimated

The blunt version is to stop firing on `widthUnknown`. I built that variant and
ran the corpus:

```sh
# case widthWide, widthUnknown:  ->  case widthWide:
make corpus
```

| | Findings | TP | FP | Precision |
| --- | --- | --- | --- | --- |
| Today | 59 | 38 | 21 | **64%** (n=59) |
| Firing only on `widthWide` | 21 | 21 | 0 | **100%** (n=21) |

**It costs 17 of the 38 true positives — nearly half the rule's recall** — to
remove 21 false positives. A trade of 1.24 false positives removed per true
positive lost.

So the obvious fix is the wrong fix, and that is the result of this spike. A
rule that reports 21 of a possible 38 real defects at perfect precision is not
obviously better than one that reports all 38 at 64%, and nothing in the
project's stated standard decides it either way.

### What the 17 lost true positives are

They are not marginal. `soroban-examples/liquidity_pool` line 202:

```rust
let (balance_a, balance_b) = (get_balance_a(&e), get_balance_b(&e));
let total_shares = get_total_shares(&e);
...
let shares_a = (balance_a * total_shares) / reserve_a;
```

`get_balance_a` returns `i128`. This is real token arithmetic in an AMM — the
most consequential class the rule exists to find — and it is `widthUnknown`
because the value came from a **local function's return type**.

`scout-soroban-examples/payment-channel` line 119:

```rust
let amount_to_withdraw = state.allowance - state.withdrawn;
```

A **struct field** again, this time `i128`.

## The recommendation

**Resolve two more type sources, and leave `widthUnknown` firing.**

The false positives and the lost true positives have *the same two shapes*:

| Shape | Appears as a false positive | Appears as a true positive |
| --- | --- | --- |
| struct field (`proposal.positive_votes`) | `u32` counters | `state.allowance`, `i128` |
| local function return (`get_balance_a(&e)`) | `u32` accumulators | AMM balances, `i128` |

That symmetry is the finding. These are not competing concerns to be traded
off — **resolving either shape moves findings in both directions at once**: the
`u32` ones become `widthNarrow` and stop firing, the `i128` ones become
`widthWide` and keep firing. There is no precision-versus-recall choice here,
only a resolver that stops too early.

Both are reachable without leaving the file:

- **Struct fields.** A `#[contracttype]` struct's field types are declared in
  the same file the rule is already looking at.
- **Local function returns.** [`rule.LocalFns`](../../internal/rule/ast.go)
  already exists and already does the one-hop lookup that `missing-auth` and
  `missing-reinit-guard` use; the return type is on the `function_item`.

### What I am not claiming

I did not build the resolver, so I have not measured what it achieves. The
upper bound is clear — 20 of 21 false positives are attributable to these two
shapes — but how many it actually resolves depends on how often the declaring
struct is in the same file, which I have not counted.

The honest estimate is therefore a range, not a number, and the first task of
the implementing change is to produce the real one with `make corpus`.

### Not worth doing

- **Excluding `u32` by name.** The types are not visible at the expression;
  that is the whole problem.
- **Dropping the rule.** It found 38 real defects across twelve third-party
  repositories, including unchecked AMM share arithmetic.
- **The remaining 1 false positive** — a multiplication of two compile-time
  constants — needs constant folding, which is a disproportionate amount of
  machinery for one finding.
  *Later, 2026-12-30:* fixed without folding. The value does not matter, only
  that both sides are constants, and their names say so.

## Reproducing this

```sh
cat corpus/checkouts/.*.findings | grep unchecked-arithmetic \
  | sed 's|^.*/corpus/checkouts/||' | awk -F: '{print $1"\t"$2}' | sed 's|/|\t|' > before.tsv
# edit rules/unchecked_arithmetic.go: case widthWide, widthUnknown: -> case widthWide:
make corpus
# ...same again into after.tsv, then join against corpus/classification.tsv
```

Two locations in the corpus carry two classified findings on one line, so a
join keyed on `(repo, file, line)` must compare multisets rather than sets.
Keying on sets undercounts the drop as 33 rather than 38, which is how this
measurement was first wrong.
