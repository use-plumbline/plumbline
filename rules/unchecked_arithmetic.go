package rules

import (
	"strings"

	"github.com/use-plumbline/plumbline/internal/rule"
)

// overflowOps are the operators that can carry a value past the bounds of its
// type, mapped to the checked_* method that replaces them. Division is
// excluded: it cannot overflow except for MIN / -1, and flagging every
// division to catch that would drown the useful findings. Shifts are not
// covered yet.
var overflowOps = map[string]string{
	"+": "add", "-": "sub", "*": "mul",
	"+=": "add", "-=": "sub", "*=": "mul",
}

// intWidth is what a rule could work out about the integer type of an
// expression.
//
// The values are ordered by how much they say, so combining the two sides of
// an operator is a max. Rust requires both operands of `+` to have the same
// type, so resolving either side resolves the expression — which is what lets
// `count + 1` be recognised as u32 arithmetic from `count` alone.
type intWidth int

const (
	widthNeutral intWidth = iota // an unsuffixed literal: says nothing
	widthUnknown                 // could not be resolved
	widthNarrow                  // 64 bits or fewer
	widthWide                    // i128 / u128
)

func maxWidth(a, b intWidth) intWidth {
	if a > b {
		return a
	}
	return b
}

// narrowTypes are the integer types this rule leaves alone.
var narrowTypes = map[string]bool{
	"i8": true, "i16": true, "i32": true, "i64": true, "isize": true,
	"u8": true, "u16": true, "u32": true, "u64": true, "usize": true,
}

// narrowMethods are SDK accessors whose return type is known to be narrower
// than 128 bits, so arithmetic involving one is not token arithmetic.
//
// Without these the rule reports every `env.ledger().sequence() + n`, which is
// a TTL or expiry calculation on a u32 and cannot be a balance — the single
// most common shape it was getting wrong on real contracts.
//
// Verified against docs.rs/soroban-sdk: Ledger::sequence -> u32,
// Ledger::timestamp -> u64, Ledger::protocol_version -> u32, and
// Vec::len -> u32 (Map, Bytes and String agree; std's usize is narrow too, so
// the classification holds either way).
var narrowMethods = map[string]bool{
	"sequence":         true,
	"timestamp":        true,
	"protocol_version": true,
	"len":              true,
}

// UncheckedArithmetic reports unchecked 128-bit arithmetic in contract
// entry points.
type UncheckedArithmetic struct{}

func (UncheckedArithmetic) Meta() rule.Meta {
	return rule.Meta{
		ID:       "unchecked-arithmetic",
		Severity: rule.SeverityWarning,
		Summary:  "A contract function does arithmetic on a token-sized integer without checked or saturating handling.",
		Why: "i128 is the canonical token amount type in Soroban, so this is the " +
			"arithmetic that moves money. A release profile with overflow-checks = true " +
			"turns an overflow into a panic rather than a wrapped balance, but that is a " +
			"build setting a contract can lose by editing Cargo.toml, and the resulting " +
			"panic is an opaque host error either way.",
		Fix: "Use checked_add / checked_sub / checked_mul and handle the None case with a " +
			"contract error, or saturating_* where clamping is the intended behaviour. " +
			"Validate that i128 amounts are non-negative on the way in: i128 admits " +
			"negatives, and transfer(from, to, -1000) is a withdrawal from `to`.",
	}
}

func (UncheckedArithmetic) Check(c *rule.Context) []rule.Finding {
	var out []rule.Finding
	types := readLocalTypes(c.Root)
	for _, fn := range c.ContractFns() {
		scope := fnScope(fn, types)
		fn.Body.Walk(func(n rule.Node) bool {
			switch n.Kind() {
			case "binary_expression", "compound_assignment_expr":
			default:
				return true
			}
			op, hasOp := n.Field("operator")
			left, hasLeft := n.Field("left")
			right, hasRight := n.Field("right")
			if !hasOp || !hasLeft || !hasRight {
				return true
			}
			method, overflows := overflowOps[op.Text()]
			if !overflows {
				return true
			}
			// Two constants make a constant. rustc evaluates it and rejects
			// one that overflows, so there is no run-time value to check.
			if isConstant(left) && isConstant(right) {
				return true
			}
			switch maxWidth(exprWidth(left, scope), exprWidth(right, scope)) {
			case widthWide, widthUnknown:
				out = append(out, rule.At(n,
					"%s: %q is unchecked arithmetic on a token-sized integer; use checked_%s or saturating_%s",
					fn.Name, strings.Join(strings.Fields(n.Text()), " "), method, method))
			}
			return true
		})
	}
	return out
}

// scope is what is known about the names in a function: the integer width of
// each, and the written type of those whose type the file states. The types
// are what let `proposal.votes` resolve through `proposal`.
type scope struct {
	widths map[string]intWidth
	vars   map[string]string
	types  localTypes
}

// fnScope builds the scope of a function.
//
// It reads parameter types, then walks let bindings in source order so that a
// binding can be resolved from ones declared above it. Shadowing in nested
// blocks is not modelled; a shadowed name takes the width of its last binding,
// which errs toward reporting. Types are stricter: a name bound to two
// different types has none.
func fnScope(fn rule.ContractFn, types localTypes) scope {
	s := scope{widths: map[string]intWidth{}, vars: map[string]string{}, types: types}

	if params, ok := fn.Node.Field("parameters"); ok {
		for _, p := range params.Children() {
			if p.Kind() != "parameter" {
				continue
			}
			name, hasName := p.Field("pattern")
			typ, hasType := p.Field("type")
			if hasName && hasType && name.Kind() == "identifier" {
				s.widths[name.Text()] = typeWidth(typ.Text())
				setType(s.vars, name.Text(), typ.Text())
			}
		}
	}

	var lets []rule.Node
	fn.Body.Walk(func(n rule.Node) bool {
		if n.Kind() == "let_declaration" {
			lets = append(lets, n)
		}
		return true
	})
	returned, returnWidth := returnedLocal(fn, s)
	for _, l := range lets {
		name, ok := l.Field("pattern")
		if !ok || name.Kind() != "identifier" {
			continue
		}
		if typ, ok := l.Field("type"); ok {
			s.widths[name.Text()] = typeWidth(typ.Text())
			setType(s.vars, name.Text(), typ.Text())
			continue
		}
		if name.Text() == returned {
			s.widths[returned] = returnWidth
			continue
		}
		if value, ok := l.Field("value"); ok {
			s.widths[name.Text()] = exprWidth(value, s)
			setType(s.vars, name.Text(), types.typeOf(value, s.vars))
		}
	}
	return s
}

// returnedLocal finds a local whose type the signature states: in
//
//	pub fn sum(env: Env, count: u32) -> u32 {
//	    let mut sum = 0;
//	    ..
//	    sum
//	}
//
// the last expression is `sum`, so `sum` is a u32 even though its own
// declaration says nothing. The name must be bound once in the whole function,
// loops, closures and match arms included, and at the top level of the body: a
// name bound twice may have two types, and only one of them is returned. An i128 return type makes the local wide, so this
// silences nothing about money.
func returnedLocal(fn rule.ContractFn, s scope) (string, intWidth) {
	ret, ok := fn.Node.Field("return_type")
	if !ok || typeWidth(ret.Text()) == widthUnknown {
		return "", widthUnknown
	}
	statements := fn.Body.Children()
	if len(statements) == 0 {
		return "", widthUnknown
	}
	last := statements[len(statements)-1]
	if last.Kind() != "identifier" {
		return "", widthUnknown
	}
	name := last.Text()
	if _, isParam := s.widths[name]; isParam {
		return "", widthUnknown
	}
	bound := 0
	fn.Body.Walk(func(n rule.Node) bool {
		var pattern rule.Node
		switch n.Kind() {
		case "let_declaration", "let_condition", "for_expression", "match_arm":
			pattern, _ = n.Field("pattern")
		case "closure_expression":
			pattern, _ = n.Field("parameters")
		}
		if pattern.Valid() && mentions(pattern, map[string]bool{name: true}) {
			bound++
		}
		return true
	})
	topLevel := false
	for _, st := range statements {
		if st.Kind() != "let_declaration" {
			continue
		}
		if pattern, ok := st.Field("pattern"); ok && pattern.Text() == name {
			topLevel = true
		}
	}
	if bound != 1 || !topLevel {
		return "", widthUnknown
	}
	return name, typeWidth(ret.Text())
}

// isConstant reports whether n is built only from integer literals and named
// constants, as in `50_000_000 * SCALAR_7`.
func isConstant(n rule.Node) bool {
	switch n.Kind() {
	case "integer_literal":
		return true
	case "identifier", "scoped_identifier":
		return constantName(lastPathSegment(n.Text()))
	case "parenthesized_expression", "unary_expression":
		inner, ok := n.Child(0)
		return ok && isConstant(inner)
	case "binary_expression":
		left, hasLeft := n.Field("left")
		right, hasRight := n.Field("right")
		return hasLeft && hasRight && isConstant(left) && isConstant(right)
	}
	return false
}

// exprWidth works out what is known about the integer width of an expression.
func exprWidth(n rule.Node, s scope) intWidth {
	switch n.Kind() {
	case "identifier":
		if w, ok := s.widths[n.Text()]; ok {
			return w
		}
		return widthUnknown

	case "integer_literal":
		return literalWidth(n.Text())

	case "binary_expression":
		left, hasLeft := n.Field("left")
		right, hasRight := n.Field("right")
		if !hasLeft || !hasRight {
			return widthUnknown
		}
		return maxWidth(exprWidth(left, s), exprWidth(right, s))

	case "type_cast_expression":
		if typ, ok := n.Field("type"); ok {
			return typeWidth(typ.Text())
		}
		return widthUnknown

	case "parenthesized_expression", "unary_expression", "reference_expression":
		if inner, ok := n.Child(0); ok {
			return exprWidth(inner, s)
		}
		return widthUnknown

	case "call_expression":
		if call, ok := rule.AsMethodCall(n); ok && narrowMethods[call.Name] {
			return widthNarrow
		}
	}
	// What is left — field accesses, helper calls, `?` — has a width only if
	// this file declares the type it comes from. Anything declared elsewhere,
	// and every index and macro, stays unknown and is therefore reported.
	return typeWidth(s.types.typeOf(n, s.vars))
}

// typeWidth classifies a written-out type.
func typeWidth(name string) intWidth {
	switch {
	case name == "i128" || name == "u128":
		return widthWide
	case narrowTypes[name]:
		return widthNarrow
	}
	return widthUnknown
}

// literalWidth reads an integer literal's type suffix. A literal without one
// carries no type information, which is what keeps a constant expression such
// as 120 * 17280 from being reported.
func literalWidth(text string) intWidth {
	text = strings.ReplaceAll(text, "_", "")
	if strings.HasSuffix(text, "i128") || strings.HasSuffix(text, "u128") {
		return widthWide
	}
	for suffix := range narrowTypes {
		if strings.HasSuffix(text, suffix) {
			return widthNarrow
		}
	}
	return widthNeutral
}
