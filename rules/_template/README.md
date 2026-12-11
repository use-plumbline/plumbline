# Rule template

A compiling starting point for a new rule. Nothing here is registered in
`all()`, and the directory name begins with an underscore so the Go tool's
`./...` patterns skip it — so none of this can reach a user.

## Use it

Replace `your-rule` with your rule's ID throughout. The ID is kebab-case, the
file name is the same ID with underscores.

```sh
ID=your-rule
FILE=$(echo "$ID" | tr - _)

cp rules/_template/rule.go  "rules/$FILE.go"
mkdir -p "testdata/rules/$ID"
cp rules/_template/pass.rs "testdata/rules/$ID/pass.rs"
cp rules/_template/fail.rs "testdata/rules/$ID/fail.rs"
```

Then:

1. In `rules/$FILE.go`, rename `YourRule` and `yourRuleMatches`, set the `ID`
   in `Meta`, and write the real condition.
2. Add one line — `YourRule{},` — to `all()` in
   [`rules/rules.go`](../rules.go). Until you do, the fixture harness does not
   know your rule exists and will not run it.
3. Delete the template's header comments from your copies. They are
   instructions to you, not documentation of your rule.

```sh
go test ./rules/ -run "TestRuleFixtures/$ID" -v
```

## Why `package rules` in a directory that is not the `rules` package

So that `cp` is the whole first step. Go requires the package clause to match
the other files in its directory, not the directory's name, so
`rules/_template/rule.go` compiles as a package of its own *and* drops into
`rules/` unedited.

## Why it is checked separately

`go build ./...`, `go vet ./...` and `golangci-lint run` all expand `./...`,
and that expansion **silently skips** any directory whose name starts with `_`
or `.`. A template that does not compile would therefore pass every check in
CI and only break for the contributor who copied it — the worst possible
person to hand the failure to.

`make template-check` names the directory explicitly, which does compile it,
and `make lint` depends on it so CI runs it too.

What covers this directory, and what does not:

| Check | Covers `_template`? | How |
| --- | --- | --- |
| `gofmt` | yes | `make lint` points gofmt at tracked files, not at `./...` |
| `go build` | yes | `make template-check`, naming the directory explicitly |
| `go vet` | yes | same |
| `golangci-lint` | **no** | it loads packages through `go/packages`, which applies the same `_` exclusion, so even `golangci-lint run ./rules/_template/...` reports "no go files to analyze" |

The last row is a real gap and not worth closing by renaming the directory:
dropping the underscore would put the template into `./...`, which is what
keeps a half-finished template from reaching the rest of the build in the
first place.
