# Your first fifteen minutes

The goal of this page is narrow: get Plumbline built, see it find a real
defect, and leave you at the point where adding a rule is the obvious next
step. Everything here was executed in a clean clone, and the outputs below are
copied from that run rather than written from memory.

Total command time on the machine this was checked on: **about one minute**.
The rest of the fifteen is reading.

## What you need first

| | | |
| --- | --- | --- |
| **Go 1.23 or newer** | required | see the note below — your distribution's Go may be too old |
| **A C compiler** (`gcc` or `clang`) | required | the Rust grammar is linked through cgo |
| **`golangci-lint`** | only for `make lint` | `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2` |
| **A Rust toolchain** | **not needed** | Plumbline *reads* Rust, it does not compile it |
| `shellcheck` | only to change the shell scripts | |

### The Go version trap

`go.mod` says `go 1.23` and carries no `toolchain` line. Ubuntu 24.04 ships Go
1.22.2. With `GOTOOLCHAIN=auto` — the default — Go 1.22 will silently download
1.23 for you and everything works. On a machine that cannot reach
`go.dev/dl`, you instead get this, from *every* `go` command run inside the
repository, including `go version`:

```
go: downloading go1.23 (linux/amd64)
go: download go1.23: golang.org/toolchain@v0.0.1-go1.23.linux-amd64:
    Get "https://go.dev/dl/mod/golang.org/toolchain/@v/...": dial tcp ...: i/o timeout
```

It reads like a network fault and it is really a version fault. Check with
`go version` run from **outside** the repository, where no `go.mod` is in
scope. If it is below 1.23, install a newer Go rather than debugging the
download.

## 1. Clone and build

```sh
git clone https://github.com/use-plumbline/plumbline.git
cd plumbline
make build
```

The clone is small — 1.3 MB, of which 492 KB is `.git` — because the corpus is
pinned by commit rather than vendored. First build is slow once, then cached:

```
go build -ldflags "-X main.version=v0.1.0-41-g23e6da0" -o bin/plumbline ./cmd/plumbline
```

`15.6 s` cold. If this fails, it is almost always the C compiler or the Go
version, in that order.

## 2. See it stay quiet

```sh
make run
```

```
./bin/plumbline testdata/sample-contract

No findings in 1 file.
```

That is the result to understand first. `testdata/sample-contract` is a real,
compiling Soroban vault, and **CI fails if any rule reports anything at all on
it**. A static analyzer's hard problem is silence on correct code, so this is
the check that most of Plumbline's design is in service of.

## 3. See it fire

```sh
./bin/plumbline testdata/rules/missing-auth/fail.rs
```

```
testdata/rules/missing-auth/fail.rs:29:12: error: [missing-auth] set_admin writes storage but no path through it calls require_auth (write at line 30)
testdata/rules/missing-auth/fail.rs:42:14: warning: [missing-ttl-extension] this contract writes persistent storage but never extends a persistent TTL
testdata/rules/missing-auth/fail.rs:42:45: warning: [unchecked-arithmetic] withdraw: "balance - amount" is unchecked arithmetic on a token-sized integer; use checked_sub or saturating_sub
testdata/rules/missing-auth/fail.rs:61:13: warning: [panic-in-contract] reconfigure calls panic!, which reaches the caller as an opaque host error with no contract error code

6 errors, 3 warnings, 1 note in 1 file.
```

(Trimmed — the real run reports ten findings.) Exit status is **1**, because
`--fail-on` defaults to `error`.

Note the shape of a good message: it names the function, the evidence, and the
line the evidence is on. `set_admin writes storage but no path through it calls
require_auth (write at line 30)` is checkable by the person reading it. That
standard is the main thing asked of a new rule.

## 4. Ask a rule to explain itself

```sh
./bin/plumbline --explain missing-auth
```

```
missing-auth (error)

A contract function writes storage without requiring authorization.

Why it matters
  Authorization in Soroban is opt-in: nothing checks a caller's identity
  unless the contract calls require_auth. A state-mutating entry point with no
  auth check on any path is callable by anyone, so any account can move
  balances, reassign an admin, or reconfigure the contract.

How to fix it
  Call require_auth() on the address whose consent the operation needs — for
  privileged paths, load the admin from storage and authorize that, not an
  address the caller supplied. Use require_auth_for_args when the signed
  payload should cover only some of the arguments.
```

This is `Meta.Why` and `Meta.Fix` from the rule's source. The registry refuses
a rule that leaves either blank, so an undocumented rule fails the build.

`./bin/plumbline --list-rules` prints all six.

## 5. Run the checks

```sh
make test   # 29.8 s — the suite, with the race detector
make lint   # 6.5 s  — template-check, gofmt, go vet, golangci-lint
```

Both should be green on a fresh clone. If `make lint` cannot find
`golangci-lint`, install it with the command in the table above.

One wrinkle worth knowing before it bites you: CI pins `golangci-lint` to
**v2.12.2**, and a different local version can disagree with it. If lint is
green locally and red in CI, compare versions before you compare code.

## Checkpoint

You are set up if all of these are true:

- [ ] `make build` produced `bin/plumbline`
- [ ] `make run` prints `No findings in 1 file.`
- [ ] `./bin/plumbline testdata/rules/missing-auth/fail.rs` reports findings and exits 1
- [ ] `make test` and `make lint` are green

## What is deliberately not in this page

**`make fuzz` and `make vulncheck`.** Neither is needed to contribute, and
neither is on the pull request checklist. They run weekly in
[`deep-checks.yml`](../.github/workflows/deep-checks.yml).

**`make corpus`.** It fetches twelve third-party repositories pinned by commit
and lints 905 files. It needs network and about 240 MB on disk, and it is the
check that matters most for a *rule* — but it is not needed to get set up, and
starting with it means waiting without having seen anything work yet. It is
step 8 of [adding-a-rule.md](adding-a-rule.md), which is where it belongs.

## Next

- Writing a rule: [adding-a-rule.md](adding-a-rule.md), and
  [`rules/_template/`](../rules/_template/) to copy from.
- Questions that come up at this point:
  [contributor-faq.md](contributor-faq.md).
- What Plumbline will not do, before you propose it:
  [non-goals.md](non-goals.md).
- What needs a maintainer's review and why:
  [maintainer-owned-areas.md](maintainer-owned-areas.md).
- What the rules actually do to real contracts:
  [corpus-run.md](corpus-run.md).
