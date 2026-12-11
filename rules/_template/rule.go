// This file is a starting point for a new rule, not a rule Plumbline ships.
//
// It declares `package rules` so that copying it into rules/ needs no edit to
// the package line, and it lives in a directory whose name begins with an
// underscore so the Go tool's `./...` patterns skip it. Nothing here is
// registered in all(), so none of it can reach a user.
//
// See rules/_template/README.md for the three commands that turn this into a
// rule, and docs/adding-a-rule.md for everything else.
package rules

import "github.com/use-plumbline/plumbline/internal/rule"

// YourRule reports <the thing it reports>.
//
// Say here what the rule looks for and — more usefully — what it deliberately
// does not look for. Every shipped rule carries that second paragraph, because
// the narrowing is the part a later reader is most likely to undo by accident.
// rules/missing_reinit_guard.go is the clearest example: it records the revert
// that followed when its scope was once too wide.
type YourRule struct{}

// Meta is the rule's static identity. All five fields are required; the
// registry rejects a rule missing Summary, Why or Fix, so an undocumented rule
// fails the build rather than shipping.
func (YourRule) Meta() rule.Meta {
	return rule.Meta{
		// Stable, kebab-case, and matching this file's name
		// (your-rule -> rules/your_rule.go). It appears in output and in
		// .plumbline.toml, so it must not change once the rule has shipped.
		ID: "your-rule",

		// A DEFAULT. Configuration may override it, so Check must not
		// assume its findings keep this value.
		Severity: rule.SeverityWarning,

		// One line, in the present tense, stating what was found.
		Summary: "A contract entry point does the thing this rule reports.",

		// What goes wrong ON CHAIN if the finding is ignored. Not a
		// restatement of Summary: this is the argument that the finding is
		// worth someone's attention.
		Why: "Explain the consequence a contract author actually cares " +
			"about — funds movable without consent, state rewritable " +
			"after deployment, an error the caller cannot interpret.",

		// The concrete remedy, naming the API to call. "Be careful" is not
		// a fix; "call require_auth() on the admin address loaded from
		// storage" is.
		Fix: "Name the specific change that resolves the finding.",
	}
}

// Check receives one already-parsed file and returns what it found.
//
// It returns no error by design: a rule inspecting an in-memory tree has
// nothing to fail at, and I/O and parse failures are the engine's problem. It
// also does no I/O, holds no state between files, and never sees another rule.
func (YourRule) Check(c *rule.Context) []rule.Finding {
	var out []rule.Finding

	// ContractFns() is the contract's externally callable entry points: every
	// `pub fn` inside an `impl` block annotated #[contractimpl]. Start here
	// rather than at c.Root — it is computed once and cached, it handles the
	// awkward part of Rust's grammar where the attribute is a preceding
	// sibling of the impl block rather than a child, and it excludes
	// #[cfg(test)] modules for free. Test code is not contract code.
	for _, fn := range c.ContractFns() {
		if !yourRuleMatches(fn.Body) {
			continue
		}

		// Anchor the finding at the function's name, not at fn.Node: an
		// item node starts at its first attribute, which puts the
		// annotation several lines above the thing you mean.
		name, ok := fn.Node.Field("name")
		if !ok {
			continue
		}

		out = append(out, rule.At(name,
			"%s does the thing this rule reports", fn.Name))
	}

	return out
}

// yourRuleMatches reports whether body contains whatever the rule is looking
// for.
//
// Walk visits every node beneath body. Returning false from the callback skips
// that node's children, which is both how you prune and how you stop early
// once the answer is known.
func yourRuleMatches(body rule.Node) bool {
	found := false

	body.Walk(func(n rule.Node) bool {
		if found {
			return false
		}

		// AsMethodCall recognises `receiver.name(args)` and hands back the
		// method name, the receiver, and the name node itself. It unwraps
		// turbofish calls such as get::<K, V>(&k), which is the kind of
		// detail worth taking from the helper rather than rediscovering.
		//
		// Replace this condition with the rule's actual question. The other
		// helpers in internal/rule/ast.go are AsPlainCall, MacroName,
		// LocalFns and HasAttribute.
		if call, ok := rule.AsMethodCall(n); ok && call.Name == "replace_me" {
			found = true
			return false
		}

		return true
	})

	return found
}
