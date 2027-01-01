package rules

import (
	"strings"

	"github.com/use-plumbline/plumbline/internal/rule"
)

// storageMutators are the Storage methods that change ledger state, verified
// against soroban-sdk 27 (soroban_sdk::storage::{Instance,Persistent,Temporary}).
//
// extend_ttl and extend_ttl_with_limits are deliberately absent. Any account
// can extend any entry's TTL with ExtendFootprintTTLOp without the contract
// being involved at all, so a TTL bump is not authority-bearing state change
// and requiring auth for it would be a false positive.
var storageMutators = map[string]bool{
	"set":        true,
	"remove":     true,
	"update":     true,
	"try_update": true,
}

// authCalls are the only two ways a contract asks the host to verify that an
// address consented (soroban_sdk::Address).
var authCalls = map[string]bool{
	"require_auth":          true,
	"require_auth_for_args": true,
}

// authAttrs are attribute macros that expand into an authorization check
// before the function body runs, so a function carrying one is authorized even
// though no require_auth is visible in its source.
//
// Verified against docs.rs/stellar-macros 0.7.2, the proc-macro crate of
// OpenZeppelin's stellar-contracts: only_owner and only_admin "require
// authorization from the owner/admin before executing the function body", and
// only_role / only_any_role check the role "and require authorization".
//
// has_role and has_any_role are deliberately absent — they check that an
// address holds a role but do not require it to have authorized the call, so a
// function whose only gate is has_role really is missing an auth check.
// when_paused and when_not_paused are pause-state checks, not authorization.
var authAttrs = []string{
	"only_owner",
	"only_admin",
	"only_role",
	"only_any_role",
}

// maxAuthDepth bounds how far the search follows helper calls looking for an
// authorization check. Four frames covers the idiomatic
// `entry -> require_admin -> admin.require_auth()` shape with room to spare;
// anything deeper is worth a human reading it anyway.
const maxAuthDepth = 4

// MissingAuth reports contract entry points that write storage without
// requiring authorization.
type MissingAuth struct{}

func (MissingAuth) Meta() rule.Meta {
	return rule.Meta{
		ID:       "missing-auth",
		Severity: rule.SeverityError,
		Summary:  "A contract function writes storage without requiring authorization.",
		Why: "Authorization in Soroban is opt-in: nothing checks a caller's identity " +
			"unless the contract calls require_auth. A state-mutating entry point with " +
			"no auth check on any path is callable by anyone, so any account can move " +
			"balances, reassign an admin, or reconfigure the contract.",
		Fix: "Call require_auth() on the address whose consent the operation needs — " +
			"for privileged paths, load the admin from storage and authorize that, " +
			"not an address the caller supplied. Use require_auth_for_args when the " +
			"signed payload should cover only some of the arguments.",
	}
}

func (MissingAuth) Check(c *rule.Context) []rule.Finding {
	fns := c.ContractFns()
	if len(fns) == 0 {
		return nil
	}
	locals := rule.LocalFns(c.Root)

	var out []rule.Finding
	for _, fn := range fns {
		// __constructor runs once, atomically, at deploy time. Whoever
		// deploys the contract already controls that invocation, so the
		// canonical constructor sets the admin with no auth check and is
		// not a finding.
		if fn.Name == "__constructor" {
			continue
		}
		if hasAuthAttribute(fn.Node) {
			continue
		}
		// A one-shot initializer is the other shape that is authorized
		// without an auth check, for the same reason a constructor is:
		// it can only ever succeed once, so there is no ongoing authority
		// to protect.
		if hasOneShotGuard(fn) || hasOneShotRead(fn, locals) {
			continue
		}
		write, writes := findStorageMutation(fn.Body)
		if !writes {
			continue
		}
		if hasAuth(fn.Body, locals, map[string]bool{fn.Name: true}, maxAuthDepth) {
			continue
		}
		name, _ := fn.Node.Field("name")
		out = append(out, rule.At(name,
			"%s writes storage but no path through it calls require_auth (write at line %d)",
			fn.Name, write.Line()))
	}
	return out
}

// hasAuthAttribute reports whether fn is guarded by an authorizing attribute
// macro. The check is on the attribute's name, so it holds whether the macro
// is written bare or path-qualified, and whether or not it takes arguments.
func hasAuthAttribute(fn rule.Node) bool {
	for _, attr := range authAttrs {
		if rule.HasAttribute(fn, attr) {
			return true
		}
	}
	return false
}

// hasOneShotGuard reports whether fn opens with the canonical Soroban
// "initialize once" check:
//
//	if env.storage().instance().has(&DataKey::Admin) {
//	    return Err(Error::AlreadyInitialized);
//	}
//
// A function shaped like that cannot be called a second time, so it carries no
// standing authority for an auth check to protect — the same argument that
// exempts __constructor. Contracts that predate constructor support use it for
// exactly that job, and flagging it would fire on most of the ecosystem.
//
// The match is deliberately narrow. The condition must be the storage `has`
// call itself, so the opposite guard — `if !...has(&k) { return Err(NotInit) }`,
// which asserts the contract *is* initialized and authorizes nothing — is not
// mistaken for it. Nor may the key depend on an argument: a check on
// `Claimed(user)` runs once per user, and the caller picks the user.
func hasOneShotGuard(fn rule.ContractFn) bool {
	fromCaller := callerNames(fn)
	found := false
	fn.Body.Walk(func(n rule.Node) bool {
		if found || n.Kind() != "if_expression" {
			return !found
		}
		cond, hasCond := n.Field("condition")
		conseq, hasConseq := n.Field("consequence")
		if !hasCond || !hasConseq {
			return true
		}
		call, isCall := rule.AsMethodCall(cond)
		if !isCall || call.Name != "has" || !receiverChainHas(call.Recv, "storage") {
			return true
		}
		if args, ok := call.Node.Field("arguments"); ok && mentions(args, fromCaller) {
			return true
		}
		if exitsEarly(conseq) {
			found = true
			return false
		}
		return true
	})
	return found
}

// hasOneShotRead reports whether fn opens with a one-shot check written as a
// read rather than a `has` call:
//
//	if !env.storage().instance().get(&DataKey::State).is_none() { return Err(..) }
//
//	let state = Self::get_state(env.clone());
//	if state.is_ok() { return Err(Error::AlreadyInitialized) }
//
// missing-reinit-guard already recognises both, and two rules disagreeing about
// one initializer is a defect in one of them. But a read followed by an early
// exit is a much commoner shape than `has`, and most of them are not one-shot:
// `if get(&Locked).is_some() { return Err(..) }` stops nobody once the lock is
// clear. This rule reports errors, so being wrong here hides a missing
// authorization check. Three further conditions are therefore required:
//
//   - The function sets the key the check read. That write is what makes the
//     next call fail; without it the function can run again.
//   - Nothing in the file removes that key, which would reopen the function.
//   - The key does not depend on an argument. A check on `Claimed(user)` runs
//     once per user, and the caller picks the user.
func hasOneShotRead(fn rule.ContractFn, locals map[string]rule.Node) bool {
	bindings := letBindings(fn.Body)
	written := storageKeys(fn.Body, bindings, storageSets)
	removed := map[string]bool{}
	for _, body := range locals {
		for key := range storageKeys(body, letBindings(body), storageRemoves) {
			removed[key] = true
		}
	}
	fromCaller := callerNames(fn)

	found := false
	fn.Body.Walk(func(n rule.Node) bool {
		if found || n.Kind() != "if_expression" {
			return !found
		}
		cond, hasCond := n.Field("condition")
		conseq, hasConseq := n.Field("consequence")
		if !hasCond || !hasConseq || !exitsEarly(conseq) {
			return true
		}
		read, ok := presenceRead(cond, bindings)
		if !ok || mentions(read, fromCaller) {
			return true
		}
		source, names := read, bindings
		// A method call is a read in place, so it is asked about first: a
		// turbofish one, `get::<K, V>(..)`, also satisfies AsPlainCall.
		if _, isMethod := rule.AsMethodCall(read); !isMethod {
			callee, isCall := rule.AsPlainCall(read)
			body, isLocal := locals[callee]
			if !isCall || !isLocal {
				return true
			}
			source, names = body, letBindings(body)
		}
		for key := range storageKeys(source, names, storageReads) {
			if written[key] && !removed[key] {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

// The Storage methods hasOneShotRead tells apart: those that say whether an
// entry exists, the one that always creates it, and the one that deletes it.
var (
	storageReads   = map[string]bool{"get": true, "has": true}
	storageSets    = map[string]bool{"set": true}
	storageRemoves = map[string]bool{"remove": true}
)

// presenceRead returns the expression a condition tests for presence: x in
// `x.is_some()`, `x.is_ok()` and `!x.is_none()`. A local is replaced by the
// value it was bound to.
func presenceRead(cond rule.Node, bindings map[string]rule.Node) (rule.Node, bool) {
	predicates := guardPredicates
	if cond.Kind() == "unary_expression" {
		if op := cond.Text(); len(op) == 0 || op[0] != '!' {
			return rule.Node{}, false
		}
		inner, ok := cond.Child(0)
		if !ok {
			return rule.Node{}, false
		}
		cond, predicates = inner, map[string]bool{"is_none": true}
	}
	call, ok := rule.AsMethodCall(cond)
	if !ok || !predicates[call.Name] {
		return rule.Node{}, false
	}
	if call.Recv.Kind() == "identifier" {
		bound, ok := bindings[call.Recv.Text()]
		return bound, ok
	}
	return call.Recv, true
}

// storageKeys returns the source text of the key passed to each storage call
// in n whose method is in methods. A key held in a local is replaced by the
// value bindings gives it, and dropped if there is none: `key` in one function
// says nothing about `key` in another.
func storageKeys(n rule.Node, bindings map[string]rule.Node, methods map[string]bool) map[string]bool {
	keys := map[string]bool{}
	n.Walk(func(n rule.Node) bool {
		call, ok := rule.AsMethodCall(n)
		if !ok || !methods[call.Name] || !receiverChainHas(call.Recv, "storage") {
			return true
		}
		args, hasArgs := call.Node.Field("arguments")
		if !hasArgs {
			return true
		}
		key, hasKey := args.Child(0)
		if hasKey && key.Kind() == "reference_expression" {
			key, hasKey = key.Field("value")
		}
		if hasKey && key.Kind() == "identifier" && !constantName(key.Text()) {
			key, hasKey = bindings[key.Text()]
		}
		if hasKey {
			keys[key.Text()] = true
		}
		return true
	})
	return keys
}

// constantName reports whether name is written the way Rust writes a constant,
// SCREAMING_SNAKE_CASE. rustc warns on any other spelling of one.
func constantName(name string) bool {
	return strings.ContainsAny(name, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") && name == strings.ToUpper(name)
}

// callerNames returns the names in fn whose value the caller influences: every
// parameter except the Env, and every local computed from one of those.
func callerNames(fn rule.ContractFn) map[string]bool {
	names := map[string]bool{}
	if params, ok := fn.Node.Field("parameters"); ok {
		for _, p := range params.Children() {
			name, hasName := p.Field("pattern")
			typ, hasType := p.Field("type")
			if hasName && hasType && lastPathSegment(derefType(typ.Text())) != "Env" {
				names[name.Text()] = true
			}
		}
	}
	fn.Body.Walk(func(n rule.Node) bool {
		if n.Kind() == "let_declaration" {
			name, hasName := n.Field("pattern")
			value, hasValue := n.Field("value")
			if hasName && hasValue && mentions(value, names) {
				names[name.Text()] = true
			}
		}
		return true
	})
	return names
}

func lastPathSegment(path string) string {
	return path[strings.LastIndex(path, ":")+1:]
}

// mentions reports whether any identifier in n is in names.
func mentions(n rule.Node, names map[string]bool) bool {
	found := false
	n.Walk(func(n rule.Node) bool {
		if n.Kind() == "identifier" && names[n.Text()] {
			found = true
		}
		return !found
	})
	return found
}

// exitsEarly reports whether block leaves the function without running the
// rest of it.
func exitsEarly(block rule.Node) bool {
	found := false
	block.Walk(func(n rule.Node) bool {
		if found {
			return false
		}
		if n.Kind() == "return_expression" {
			found = true
			return false
		}
		if name, ok := rule.MacroName(n); ok && (name == "panic" || name == "panic_with_error") {
			found = true
			return false
		}
		return true
	})
	return found
}

// findStorageMutation returns the first storage-mutating call in body.
func findStorageMutation(body rule.Node) (rule.Node, bool) {
	var found rule.Node
	body.Walk(func(n rule.Node) bool {
		if found.Valid() {
			return false
		}
		call, ok := rule.AsMethodCall(n)
		if ok && storageMutators[call.Name] && receiverChainHas(call.Recv, "storage") {
			found = call.Field
			return false
		}
		return true
	})
	return found, found.Valid()
}

// receiverChainHas reports whether name appears as a method in the receiver
// chain of an expression. For `env.storage().persistent().set(k, v)` the
// receiver of set is `env.storage().persistent()`, and walking down it finds
// "persistent" then "storage" — which is what separates a storage write from
// any other .set() in the file.
func receiverChainHas(recv rule.Node, name string) bool {
	for n := recv; n.Valid(); {
		call, ok := rule.AsMethodCall(n)
		if !ok {
			return false
		}
		if call.Name == name {
			return true
		}
		n = call.Recv
	}
	return false
}

// hasAuth reports whether body, or any same-file function it calls, performs
// an authorization check.
//
// Following calls matters: the idiomatic Soroban shape puts the check in a
// helper (`fn require_admin(env: &Env) { ...; admin.require_auth(); }`), and a
// body-only search would flag every contract written that way.
func hasAuth(body rule.Node, locals map[string]rule.Node, seen map[string]bool, depth int) bool {
	if depth <= 0 {
		return false
	}
	found := false
	body.Walk(func(n rule.Node) bool {
		if found {
			return false
		}
		if call, ok := rule.AsMethodCall(n); ok && authCalls[call.Name] {
			found = true
			return false
		}
		if callee, ok := rule.AsPlainCall(n); ok && !seen[callee] {
			if next, isLocal := locals[callee]; isLocal {
				seen[callee] = true
				if hasAuth(next, locals, seen, depth-1) {
					found = true
					return false
				}
			}
		}
		return true
	})
	return found
}
