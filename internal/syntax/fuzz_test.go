package syntax

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// FuzzParse feeds arbitrary bytes through the parser facade and asserts the
// contract every rule depends on.
//
// This package is the one place in Plumbline where the input is genuinely
// hostile: it is somebody else's contract source, it may be half-written or
// machine-generated, and a panic here takes down the whole run rather than
// producing a wrong finding. Rules are tested against fixtures somebody wrote
// on purpose; nothing else tests what happens when the bytes are not Rust at
// all.
//
// The invariants are the ones the facade's own documentation promises, so a
// failure here means either the facade or its documentation is wrong:
//
//   - Parse returns a tree or an error, never neither.
//   - A node reached by Walk is Valid, has a non-empty Kind, and reports a
//     1-indexed Line and Column.
//   - Text never spans more bytes than the source it came from.
//   - Every child of Children is Valid — a nil from the grammar's NamedChild
//     within NamedChildCount would be a real bug, not something to tolerate.
//   - An absent field, an out-of-range child, and the zero Node are all safe
//     and report absence rather than panicking.
//   - Parsing the same bytes twice gives the same tree.
//
// Not a finding, checked separately: Walk recurses without a depth limit, and
// 100,000 nested parentheses parse and walk fine. Go grows goroutine stacks,
// so nesting is not the way to break this.
func FuzzParse(f *testing.F) {
	seeds := []string{
		"",
		"\x00",
		"fn f() {}",
		"#[contractimpl]\nimpl C { pub fn f(env: Env) {} }",
		// A turbofish call, the shape that once resolved differently in two
		// rules: get::<K, V>(&k) parses as a generic_function.
		"fn f(e: Env) { e.storage().persistent().get::<K, V>(&k); }",
		// Attributes are preceding siblings, which is the facade's reason to
		// expose PrevSibling at all.
		"#[contract]\n#[derive(Clone)]\npub struct S;",
		// Deliberately broken Rust: the engine skips files that do not parse,
		// but the facade still has to hand back a walkable tree.
		"fn f( {",
		"impl",
		"/* unterminated",
		"\"unterminated",
		"fn f() { let x = ((((((((((1)))))))))); }",
		// Invalid UTF-8 in the middle of source.
		"fn f() { let s = \"\xff\xfe\"; }",
		// A very long single token.
		"fn f() { let x = " + strings.Repeat("9", 4096) + "; }",
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}

	f.Fuzz(func(t *testing.T, src []byte) {
		p, err := NewParser()
		if err != nil {
			// A grammar that will not load is an environment problem, not a
			// property of this input.
			t.Skipf("parser unavailable: %v", err)
		}
		defer p.Close()

		tree, err := p.Parse(src)
		if err != nil {
			if tree != nil {
				t.Fatal("Parse returned both a tree and an error")
			}
			return
		}
		if tree == nil {
			t.Fatal("Parse returned neither a tree nor an error")
		}
		defer tree.Close()

		root := tree.Root()
		if !root.Valid() {
			t.Fatal("the root of a successfully parsed tree is not Valid")
		}
		if _, ok := root.PrevSibling(); ok {
			t.Error("the root reports a previous sibling")
		}

		shape := walkAndCheck(t, root, src)

		// Same bytes, same tree. Cheap to check and the thing most likely to
		// break quietly if the facade ever caches or reuses state.
		p2, err := NewParser()
		if err != nil {
			return
		}
		defer p2.Close()
		tree2, err := p2.Parse(src)
		if err != nil || tree2 == nil {
			t.Fatalf("a second parse of identical bytes failed: %v", err)
		}
		defer tree2.Close()
		if got := walkAndCheck(t, tree2.Root(), src); got != shape {
			t.Error("parsing the same bytes twice produced different trees")
		}
	})
}

// walkAndCheck asserts the per-node invariants and returns a compact
// description of the tree, for comparing one parse against another.
func walkAndCheck(t *testing.T, root Node, src []byte) string {
	t.Helper()

	var b strings.Builder
	root.Walk(func(n Node) bool {
		if !n.Valid() {
			t.Error("Walk visited a node that is not Valid")
			return false
		}
		if n.Kind() == "" {
			t.Error("a valid node has an empty Kind")
		}
		if n.Line() < 1 {
			t.Errorf("node %q reports line %d, want >= 1", n.Kind(), n.Line())
		}
		if n.Column() < 1 {
			t.Errorf("node %q reports column %d, want >= 1", n.Kind(), n.Column())
		}
		if got := len(n.Text()); got > len(src) {
			t.Errorf("node %q spans %d bytes of a %d-byte source", n.Kind(), got, len(src))
		}
		if _, ok := n.Field("definitely-not-a-grammar-field"); ok {
			t.Errorf("node %q claims an absent field exists", n.Kind())
		}

		kids := n.Children()
		for i, c := range kids {
			if !c.Valid() {
				t.Errorf("node %q has an invalid child at %d of %d", n.Kind(), i, len(kids))
			}
		}
		if _, ok := n.Child(-1); ok {
			t.Error("Child(-1) reported a child")
		}
		if _, ok := n.Child(len(kids)); ok {
			t.Error("Child(len) reported a child past the end")
		}

		b.WriteString(n.Kind())
		b.WriteByte(':')
		return true
	})
	return b.String()
}

// TestParseInvalidUTF8 is the case most likely to be mishandled by a facade
// that slices source by byte offsets taken from a C library. Text must not
// panic and must stay within the source.
func TestParseInvalidUTF8(t *testing.T) {
	src := []byte("fn f() { let s = \"\xff\xfe\x80\"; }")
	if utf8.Valid(src) {
		t.Fatal("this fixture is supposed to be invalid UTF-8")
	}

	p, err := NewParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	tree, err := p.Parse(src)
	if err != nil {
		t.Fatalf("parsing invalid UTF-8 failed outright: %v", err)
	}
	defer tree.Close()

	tree.Root().Walk(func(n Node) bool {
		if len(n.Text()) > len(src) {
			t.Errorf("node %q spans more bytes than the source", n.Kind())
		}
		return true
	})
}
