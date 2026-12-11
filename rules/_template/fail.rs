// Fail fixture: your rule must fire here, on EXACTLY the marked lines.
//
// Copy to testdata/rules/<your-rule-id>/fail.rs.
//
// Mark every expected finding with a slash-slash-tilde comment naming your
// rule's ID, on the line the finding is reported at. The marked line below is
// the only example in this file, deliberately: the harness scans EVERY line
// for that marker, prose included, so a marker written inside an explanatory
// comment is read as a real expectation and fails the test. (That is not
// hypothetical — this file's first draft did exactly that.)
//
// The harness asserts the reported lines are exactly the marked lines, so a
// rule that fires on the right file for the wrong reason still fails. The
// convention is borrowed from rustc's UI tests.
//
// Edit the marker below to name your rule. The harness checks that a marker
// names the rule the fixture belongs to, so an unedited one is a test
// failure, not a silent pass.
//
// The file must be valid Rust. The engine skips files that do not parse, and
// the harness treats a skipped fixture as a failure rather than as a pass.

#![no_std]
use soroban_sdk::{contract, contractimpl, contracttype, Address, Env};

#[contracttype]
pub enum DataKey {
    Admin,
}

#[contract]
pub struct Example;

#[contractimpl]
impl Example {
    pub fn offending(env: Env, who: Address) { //~ your-rule
        env.storage().instance().replace_me(&DataKey::Admin, &who);
    }
}
