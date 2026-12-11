// Pass fixture: your rule must find NOTHING here.
//
// Copy to testdata/rules/<your-rule-id>/pass.rs.
//
// This file is where the rule's precision is documented. Put the cases a naive
// implementation gets wrong in it, each with a comment saying why it is not a
// finding. The pass fixture, not the rule's own doc comment, is what stops the
// next person from "simplifying" the rule back into a false-positive
// generator.
//
// testdata/rules/missing-auth/pass.rs is the model: a constructor, a read-only
// getter, auth reached through a helper, require_auth_for_args, and a TTL
// extension — each one a real false positive that was cut before v0.1.0.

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
    // Not a finding: say why. The reason is the point of the fixture.
    pub fn allowed(env: Env, who: Address) {
        who.require_auth();
        env.storage().instance().set(&DataKey::Admin, &who);
    }

    // Not a finding: a read-only entry point mutates nothing.
    pub fn admin(env: Env) -> Option<Address> {
        env.storage().instance().get(&DataKey::Admin)
    }
}

// Not a finding: a plain `impl` block is not a contract entry point, so
// ContractFns() never reaches it.
impl Example {
    fn helper(_env: &Env) {}
}

// Not a finding: test code is not contract code, and the engine skips it.
#[cfg(test)]
mod test {
    #[test]
    fn t() {}
}
