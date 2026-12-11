package report

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/use-plumbline/plumbline/internal/engine"
	"github.com/use-plumbline/plumbline/internal/rule"
)

// The JSON output is a documented compatibility promise: other people's
// tooling parses it, and internal/report/json.go is maintainer-owned for that
// reason. These tests pin the two ways that promise breaks without anyone
// noticing — the bytes changing between runs, and a field quietly being
// renamed, retyped or dropped.

// sampleResult is deliberately awkward: several severities out of severity
// order, two findings on the same line of the same file, a skipped file, and a
// message containing characters a naive encoder would mangle.
func sampleResult() *engine.Result {
	return &engine.Result{
		Linted: 3,
		Findings: []rule.Finding{
			{Path: "src/b.rs", RuleID: "panic-in-contract", Severity: rule.SeverityWarning,
				Message: `calls panic!, "opaque" <host> error & co`, Line: 9, Column: 3},
			{Path: "src/a.rs", RuleID: "missing-auth", Severity: rule.SeverityError,
				Message: "set_admin writes storage", Line: 12, Column: 5},
			{Path: "src/a.rs", RuleID: "unchecked-arithmetic", Severity: rule.SeverityWarning,
				Message: `"balance - amount" is unchecked`, Line: 12, Column: 40},
			{Path: "src/a.rs", RuleID: "contractmeta-missing", Severity: rule.SeverityNote,
				Message: "no authored contractmeta! entry", Line: 1, Column: 1},
		},
		Skipped: []engine.Skipped{
			{Path: "src/broken.rs", Reason: "the file did not parse"},
		},
	}
}

// TestJSONIsByteIdentical asserts that encoding the same result repeatedly
// produces the same bytes.
//
// Go randomises map iteration order on purpose, so a report assembled through
// a map rather than a slice would pass a field-by-field test and still emit a
// different byte sequence on every run. That breaks golden files, makes diffs
// in CI logs unreadable, and is invisible to every other test in this package.
func TestJSONIsByteIdentical(t *testing.T) {
	var first []byte
	for i := 0; i < 50; i++ {
		var buf bytes.Buffer
		if err := Write(&buf, sampleResult(), FormatJSON); err != nil {
			t.Fatalf("write: %v", err)
		}
		if i == 0 {
			first = buf.Bytes()
			continue
		}
		if !bytes.Equal(first, buf.Bytes()) {
			t.Fatalf("encoding %d differs from the first:\n--- first ---\n%s\n--- got ---\n%s",
				i, first, buf.Bytes())
		}
	}
}

// TestJSONPreservesFindingOrder asserts the output keeps the engine's order
// rather than sorting or grouping it.
//
// The engine's order is deterministic — files in discovery order, rules in the
// registry's sorted order — and a consumer diffing two runs relies on that. If
// a future change wants to sort the output, this test is where that decision
// gets made explicitly instead of arriving as a surprise in somebody's diff.
func TestJSONPreservesFindingOrder(t *testing.T) {
	res := sampleResult()

	var buf bytes.Buffer
	if err := Write(&buf, res, FormatJSON); err != nil {
		t.Fatalf("write: %v", err)
	}
	var out struct {
		Findings []struct {
			Rule string `json:"rule"`
			File string `json:"file"`
			Line int    `json:"line"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	if len(out.Findings) != len(res.Findings) {
		t.Fatalf("got %d findings, want %d", len(out.Findings), len(res.Findings))
	}
	for i, f := range out.Findings {
		want := res.Findings[i]
		if f.Rule != want.RuleID || f.File != want.Path || f.Line != want.Line {
			t.Errorf("finding %d is %s at %s:%d, want %s at %s:%d",
				i, f.Rule, f.File, f.Line, want.RuleID, want.Path, want.Line)
		}
	}
}

// TestJSONHTMLEscapingIsLossless pins a wart the golden file made visible.
//
// encoding/json escapes <, > and & as \u003c, \u003e and \u0026 unless
// SetEscapeHTML(false) is called, and writeJSON does not call it. So a finding
// message mentioning a generic type or an ampersand — `Vec<Val>`, `&self`,
// both of which appear in real rule messages — lands in the output escaped,
// which looks wrong in a CI log.
//
// It is cosmetic, not lossy, and this test is the proof: the escaped form
// decodes back to the exact bytes the rule produced. Turning escaping off
// would change a documented output format for an aesthetic gain, so it is
// recorded here rather than quietly fixed.
func TestJSONHTMLEscapingIsLossless(t *testing.T) {
	const message = `require_auth_for_args(Vec<Val>) & "quotes" > here`
	res := &engine.Result{
		Linted: 1,
		Findings: []rule.Finding{{
			Path: "src/a.rs", RuleID: "missing-auth", Severity: rule.SeverityError,
			Message: message, Line: 1, Column: 1,
		}},
	}

	var buf bytes.Buffer
	if err := Write(&buf, res, FormatJSON); err != nil {
		t.Fatalf("write: %v", err)
	}

	// The wart: the raw bytes do not contain the characters as written.
	if bytes.Contains(buf.Bytes(), []byte("Vec<Val>")) {
		t.Error("escaping appears to have been turned off; update docs/json-output.md " +
			"and this test together, since the output format is a compatibility promise")
	}

	// What matters: it round-trips exactly.
	var out struct {
		Findings []struct {
			Message string `json:"message"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if len(out.Findings) != 1 {
		t.Fatalf("got %d findings, want 1", len(out.Findings))
	}
	if out.Findings[0].Message != message {
		t.Errorf("message round-tripped as %q, want %q", out.Findings[0].Message, message)
	}
}

// goldenPath is the recorded output the schema is compared against.
const goldenPath = "testdata/schema-v1.json"

// TestJSONMatchesGolden compares the output against a checked-in file.
//
// Every other test in this package asserts on fields it names, so it can only
// catch a field changing, never one appearing or disappearing. The golden file
// catches both, and more importantly it makes the change visible in the diff
// of a pull request — which is the point, because docs/json-output.md and
// SchemaVersion both have to move with it.
//
// Regenerate deliberately, never reflexively:
//
//	go test ./internal/report/ -run TestJSONMatchesGolden -update
func TestJSONMatchesGolden(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, sampleResult(), FormatJSON); err != nil {
		t.Fatalf("write: %v", err)
	}
	got := buf.Bytes()

	if *update {
		if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
			t.Fatalf("creating testdata: %v", err)
		}
		if err := os.WriteFile(goldenPath, got, 0o644); err != nil {
			t.Fatalf("writing golden file: %v", err)
		}
		t.Logf("updated %s", goldenPath)
		return
	}

	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("reading %s: %v (run with -update to create it)", goldenPath, err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf(`the JSON output no longer matches %s.

If this change is intended, it is a change to a documented output format:
  - update docs/json-output.md to match
  - decide whether SchemaVersion must be incremented (it moves only when an
    existing field changes meaning or disappears, not when one is added)
  - then re-run with -update

--- want ---
%s
--- got ---
%s`, goldenPath, want, got)
	}
}

// TestSchemaVersionIsDocumented keeps the constant and the document that
// describes it from drifting apart.
func TestSchemaVersionIsDocumented(t *testing.T) {
	doc, err := os.ReadFile("../../docs/json-output.md")
	if err != nil {
		t.Skipf("cannot read the JSON output document: %v", err)
	}
	want := "schemaVersion"
	if !strings.Contains(string(doc), want) {
		t.Errorf("docs/json-output.md does not mention %q", want)
	}
}
