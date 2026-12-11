# Contributor FAQ

Questions that come up in the first hour, with the commands that answer them.
Each answer here was checked against the repository rather than recalled.

New here? Start with [first-15-minutes.md](first-15-minutes.md).

## Setup

### Do I need a Rust toolchain?

**No.** Plumbline *reads* Rust; it does not compile it. The grammar is
tree-sitter, linked through cgo.

You need Go 1.23+ and a C compiler. A Rust toolchain is needed only to run
`cargo test` on `testdata/sample-contract`, which CI does for you.

### Every `go` command prints a toolchain download error

```
go: downloading go1.23 (linux/amd64)
go: download go1.23: ... dial tcp ...: i/o timeout
```

Your Go is older than `go.mod`'s `go 1.23`, and Go is trying to fetch a newer
toolchain for you. Ubuntu 24.04 ships 1.22.2, so this is common.

It reads like a network problem and it is a version problem. Confirm by running
`go version` from **outside** the repository, where no `go.mod` is in scope.
Then install Go 1.23 or newer.

### `make lint` cannot find golangci-lint

It is not a dependency of anything else, so install it separately — at the
version CI pins:

```sh
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2
```

### Lint is green locally and red in CI

Compare versions before comparing code. CI pins **v2.12.2**; a newer binary can
enforce rules nobody here decided to adopt, and the config is written against
the v2 schema, which a v1 binary rejects outright.

## Writing a rule

### Where do I start?

Copy [`rules/_template/`](../rules/_template/) — `rule.go` plus both fixtures,
with the three commands in its README. It declares `package rules`, so `cp` is
the whole first step.

Then read [adding-a-rule.md](adding-a-rule.md), and
[`rules/missing_auth.go`](../rules/missing_auth.go) as the most complete worked
example.

### My rule compiles and the tests pass, but it never runs

**You forgot `all()`.** This is the single most common wasted hour, and nothing
warns you: `go test ./rules/` is **green** with a complete, untested rule
sitting in the package, because the fixture harness is driven off the registry.
A rule that is not registered does not exist as far as the tests are concerned.

Add one line to `all()` in [`rules/rules.go`](../rules/rules.go). Confirm with:

```sh
./bin/plumbline --list-rules
```

### How do I know what node kinds to match?

Print the tree. Do not guess — field names and node kinds are not what you
would predict, and `#[contractimpl]` is a *preceding sibling* of the impl block
rather than a child.

[adding-a-rule.md §5](adding-a-rule.md#5-seeing-the-ast-you-are-matching) has a
`TestDumpTree` you can paste in, run, and delete.

### My finding's line number is a few lines off

You anchored it at the wrong node. In `env.storage().persistent().set(k, v)`
the call expression starts back at `env`, so `call.Node` points at the start of
the chain. Report at `call.Field` — the method name.

For a function, use the `name` field rather than the function item, which
starts at its first attribute.

### The fail fixture says "no markers"

```
no //~ <rule-id> markers; a fail fixture must say where it expects findings
```

Each expected finding needs a marker comment naming your rule ID, on the line
the finding is reported at. Two related traps:

- The harness scans **every** line, prose included. A marker written inside an
  explanatory comment is read as a real expectation.
- The marker must name *your* rule. A copied, unedited one is a failure rather
  than a silent pass.

### Can I change a rule's ID later?

No. It appears in output and in users' `.plumbline.toml`, so it is a
compatibility promise once shipped. Get it right before it merges.

### Why does `Check` return no error?

A rule inspecting an in-memory tree has nothing to fail at. I/O and parse
failures are the engine's problem, and a file that does not parse is *skipped
and reported as skipped* — never silently passed.

### Why can't my rule import tree-sitter?

So that changing or replacing the parser does not touch a single rule. Rules
see `rule.Node`, and a test asserts tree-sitter stays confined to
`internal/syntax`.

If you want a tree-sitter API in a rule, that is the signal `internal/syntax`
is missing an accessor. Add it there — that path is
[maintainer-owned](maintainer-owned-areas.md), which means a person reads it,
not that you should work around it.

### Why aren't severities ranked?

`SeverityError`, `SeverityWarning` and `SeverityNote` are deliberately
unordered where they are defined. A rule declares a default; which severities
fail a build is **policy** and lives in `--fail-on` and `.plumbline.toml`. See
[non-goals.md](non-goals.md).

## The corpus

### How long does `make corpus` take, and what does it cost?

Twelve repositories pinned by commit, 905 files. About **40 seconds** in CI and
roughly **240 MB** on disk once fetched. It needs network the first time.

### `make corpus-check` is red and I did not touch a rule

Two likely causes. Your branch genuinely changed what Plumbline reports — which
is the point of the check — or the baseline was already stale. Compare:

```sh
make corpus
diff corpus/baseline.txt corpus/checkouts/.summary
```

### My rule adds findings. What now?

Not a problem by itself; it is the thing to look at deliberately.

```sh
make corpus && cp corpus/checkouts/.summary corpus/baseline.txt
```

Then **read the findings, not the count** — they are in
`corpus/checkouts/.<repo>.findings`. Every one is a claim about somebody's real
contract. Say in the pull request which rule moved and by how much, and update
the tables in [corpus-run.md](corpus-run.md).

Expect a hold: `corpus/baseline.txt` is maintainer-owned, so a change that
moves the corpus numbers always waits for a person. That is deliberate.

### What counts as a bad hit rate?

There is no fixed threshold, but there is a worked example.
`contractmeta-missing` reports **149 of 153** contract declarations in the
corpus. Every finding is factually correct and the rule is still wrong. If your
rule looks like that, narrow it and say what you narrowed it to.

## Getting it merged

### Why did my pull request not merge automatically?

The gate holds rather than rejects, and it prints its reasons in the workflow
log. Six things must hold: no maintainer-owned path touched, no `go.mod`/
`go.sum` change, every box in the template ticked, every other check green, no
outstanding request for changes, and — where a review exists — a clean
CodeRabbit verdict.

A hold is a normal outcome, not a failure.

### Which paths are maintainer-owned?

[maintainer-owned-areas.md](maintainer-owned-areas.md), with the reason for
each. The single source of truth is
[`.github/maintainer-owned-paths.txt`](../.github/maintainer-owned-paths.txt),
which the gate reads at runtime.

### Can I add a dependency?

Ask first, in an issue. Plumbline has four, each argued for, and it runs inside
other people's CI on their unreleased contract source — so a new one is a
supply-chain decision and never automatic. The gate holds any `go.mod` change.

### The README says `@v0.1.0` but `main` has six rules

Both are true. `v0.1.0` is the only published tag and contains three rules;
`main` has six. The README says so explicitly rather than implying otherwise.
Whether to cut a release is an open maintainer decision —
[human-steps.md](human-steps.md) entry 2.

Fixtures and the corpus always describe `main`.

### Is a false positive a security vulnerability?

No, and neither is a missed detection. Both are ordinary issues and both are
welcome — there are issue forms for each. The
[security policy](../SECURITY.md) is for a vulnerability in Plumbline itself.

---

Something missing or wrong here is worth an issue. A question you had to answer
by reading the source is a documentation bug.
