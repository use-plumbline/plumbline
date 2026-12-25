package rules

import (
	"strings"

	"github.com/use-plumbline/plumbline/internal/rule"
)

// localTypes is what one file says about its own types: the fields of the
// structs it declares, and what the functions it declares return.
//
// Everything here is read from a written declaration in the same file. Nothing
// is guessed, and a name that is declared twice with different types is
// dropped rather than resolved, because a wrong answer would silence a finding
// about real token arithmetic. "Could not tell" is always safe: the caller
// treats it as unknown, and unknown is reported.
type localTypes struct {
	fields  map[string]map[string]string // struct name -> field name -> type
	free    map[string]string            // top-level function -> return type
	methods map[string]string            // function in an impl block -> return type
}

// ambiguous marks a name declared more than once with different types. It is
// not valid Rust, so it can never match a real type name.
const ambiguous = "?"

func setType(m map[string]string, name, typ string) {
	if old, seen := m[name]; seen && old != typ {
		typ = ambiguous
	}
	m[name] = typ
}

// readLocalTypes collects the declarations at the top level of a file. Items
// inside a nested module are left out: a bare name in the contract does not
// refer to them, and may refer to an import that shares the name.
func readLocalTypes(root rule.Node) localTypes {
	t := localTypes{
		fields:  map[string]map[string]string{},
		free:    map[string]string{},
		methods: map[string]string{},
	}
	for _, item := range root.Children() {
		switch item.Kind() {
		case "struct_item":
			t.addStruct(item)
		case "function_item":
			addReturnType(t.free, item)
		case "impl_item":
			body, ok := item.Field("body")
			if !ok {
				continue
			}
			for _, member := range body.Children() {
				if member.Kind() == "function_item" {
					addReturnType(t.methods, member)
				}
			}
		}
	}
	return t
}

func (t localTypes) addStruct(item rule.Node) {
	name, hasName := item.Field("name")
	body, hasBody := item.Field("body")
	if !hasName || !hasBody {
		return
	}
	// A second struct of the same name (two cfg variants, say) merges into the
	// first, so a field the two disagree on becomes ambiguous.
	fields := t.fields[name.Text()]
	if fields == nil {
		fields = map[string]string{}
		t.fields[name.Text()] = fields
	}
	for _, f := range body.Children() {
		if f.Kind() != "field_declaration" {
			continue
		}
		fieldName, hasFieldName := f.Field("name")
		typ, hasType := f.Field("type")
		if hasFieldName && hasType {
			setType(fields, fieldName.Text(), typ.Text())
		}
	}
}

func addReturnType(m map[string]string, fn rule.Node) {
	name, ok := fn.Field("name")
	if !ok {
		return
	}
	typ := ""
	if ret, ok := fn.Field("return_type"); ok {
		typ = ret.Text()
	}
	setType(m, name.Text(), typ)
}

// typeOf returns the written type of an expression, or "" when the file does
// not say. vars holds the types of the names in scope.
func (t localTypes) typeOf(n rule.Node, vars map[string]string) string {
	switch n.Kind() {
	case "identifier":
		return known(vars[n.Text()])

	case "field_expression":
		value, hasValue := n.Field("value")
		field, hasField := n.Field("field")
		if !hasValue || !hasField {
			return ""
		}
		return known(t.fields[derefType(t.typeOf(value, vars))][field.Text()])

	case "try_expression", "parenthesized_expression":
		inner, ok := n.Child(0)
		if !ok {
			return ""
		}
		typ := t.typeOf(inner, vars)
		if n.Kind() == "try_expression" {
			return wrappedType(typ)
		}
		return typ

	case "reference_expression":
		if value, ok := n.Field("value"); ok {
			return t.typeOf(value, vars)
		}

	case "struct_expression":
		if name, ok := n.Field("name"); ok {
			return name.Text()
		}

	case "call_expression":
		if call, ok := rule.AsMethodCall(n); ok {
			switch call.Name {
			case "clone":
				return derefType(t.typeOf(call.Recv, vars))
			case "unwrap", "expect", "unwrap_or", "unwrap_or_else", "unwrap_or_default":
				return wrappedType(t.typeOf(call.Recv, vars))
			}
			return ""
		}
		return t.returnType(n)
	}
	return ""
}

// returnType resolves `helper(..)` to a top-level function and
// `Self::helper(..)` to one in an impl block. Any other path names something
// this file does not declare, even when the last segment matches.
func (t localTypes) returnType(call rule.Node) string {
	fn, ok := call.Field("function")
	if !ok {
		return ""
	}
	if fn.Kind() == "identifier" {
		return known(t.free[fn.Text()])
	}
	if name, isSelf := strings.CutPrefix(fn.Text(), "Self::"); isSelf {
		return known(t.methods[name])
	}
	return ""
}

func known(typ string) string {
	if typ == ambiguous {
		return ""
	}
	return typ
}

// derefType strips a leading reference, which field access and clone see
// through.
func derefType(typ string) string {
	typ = strings.TrimSpace(strings.TrimLeft(typ, "&"))
	return strings.TrimSpace(strings.TrimPrefix(typ, "mut "))
}

// wrappedType returns T for Option<T> and Result<T, E>, and "" for anything
// else.
func wrappedType(typ string) string {
	inner, ok := strings.CutPrefix(typ, "Option<")
	if !ok {
		if inner, ok = strings.CutPrefix(typ, "Result<"); !ok {
			return ""
		}
	}
	depth := 0
	for i, r := range inner {
		switch r {
		case '<', '(', '[':
			depth++
		case ')', ']':
			depth--
		case '>':
			if depth == 0 {
				return strings.TrimSpace(inner[:i])
			}
			depth--
		case ',':
			if depth == 0 {
				return strings.TrimSpace(inner[:i])
			}
		}
	}
	return ""
}
