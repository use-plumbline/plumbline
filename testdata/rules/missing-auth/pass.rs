#![no_std]
//! Every state-mutating entry point here has authorization on its path, so
//! missing-auth must stay silent on this file.
use soroban_sdk::{contract, contractimpl, contracttype, Address, Env, IntoVal};
use stellar_macros::{only_owner, when_not_paused};

#[contracttype]
#[derive(Clone)]
pub enum DataKey {
    Admin,
    Paused,
    Balance(Address),
}

#[contract]
pub struct Vault;

/// The idiomatic shared check: auth lives in a helper, not in the entry point.
fn require_admin(env: &Env) {
    let admin: Address = env
        .storage()
        .instance()
        .get(&DataKey::Admin)
        .unwrap_or_else(|| panic!("not initialized"));
    admin.require_auth();
}

#[contractimpl]
impl Vault {
    /// Runs once at deploy time. The deployer authorizes it by deploying, so
    /// the canonical constructor carries no require_auth.
    pub fn __constructor(env: Env, admin: Address) {
        env.storage().instance().set(&DataKey::Admin, &admin);
    }

    /// Auth called directly on the address whose balance is debited.
    pub fn withdraw(env: Env, from: Address, amount: i128) {
        from.require_auth();
        let balance: i128 = env
            .storage()
            .persistent()
            .get(&DataKey::Balance(from.clone()))
            .unwrap_or(0);
        env.storage()
            .persistent()
            .set(&DataKey::Balance(from), &(balance - amount));
    }

    /// Auth reached through a helper declared beside the contract.
    pub fn set_paused(env: Env, paused: bool) {
        require_admin(&env);
        env.storage().instance().set(&DataKey::Paused, &paused);
    }

    /// Auth bound to a subset of the arguments.
    pub fn approve(env: Env, owner: Address, spender: Address, amount: i128) {
        owner.require_auth_for_args((&spender, amount).into_val(&env));
        env.storage()
            .persistent()
            .set(&DataKey::Balance(spender), &amount);
    }

    /// Read-only. Nothing is mutated, so no authorization is required.
    pub fn balance(env: Env, who: Address) -> i128 {
        env.storage()
            .persistent()
            .get(&DataKey::Balance(who))
            .unwrap_or(0)
    }

    /// Extending a TTL is not authority-bearing: any account can extend any
    /// entry with ExtendFootprintTTLOp without the contract's involvement.
    pub fn bump(env: Env) {
        env.storage().instance().extend_ttl(120 * 17280, 180 * 17280);
    }

    /// A one-shot initializer, the pre-constructor way of setting an admin.
    /// It refuses to run twice, so there is no standing authority to protect.
    pub fn init(env: Env, admin: Address) -> Result<(), Error> {
        if env.storage().instance().has(&DataKey::Admin) {
            return Err(Error::AlreadyInitialized);
        }
        env.storage().instance().set(&DataKey::Admin, &admin);
        Ok(())
    }

    /// Once, however the key is held: nothing the caller sends is part of it.
    pub fn init_with_local_key(env: Env, admin: Address) -> Result<(), Error> {
        let key = DataKey::Admin;
        if env.storage().instance().has(&key) {
            return Err(Error::AlreadyInitialized);
        }
        env.storage().instance().set(&key, &admin);
        Ok(())
    }

    /// The same guard written as a panic rather than a returned error.
    pub fn init_panicking(env: Env, admin: Address) {
        if env.storage().instance().has(&DataKey::Admin) {
            panic!("already initialized");
        }
        env.storage().instance().set(&DataKey::Admin, &admin);
    }

    /// The guard written as a read. From scout-soroban-examples/amm, where
    /// missing-reinit-guard accepted it and this rule reported it.
    pub fn init_reading(env: Env, admin: Address) -> Result<(), Error> {
        if !env
            .storage()
            .instance()
            .get::<DataKey, Address>(&DataKey::Admin)
            .is_none()
        {
            return Err(Error::AlreadyInitialized);
        }
        env.storage().instance().set(&DataKey::Admin, &admin);
        Ok(())
    }

    /// The read behind a helper that maps absence to an error, held in a
    /// local. From scout-soroban-examples/governance and multisig.
    pub fn init_through_helper(env: Env, admin: Address) -> Result<(), Error> {
        let current = Self::stored_admin(env.clone());
        if current.is_ok() {
            return Err(Error::AlreadyInitialized);
        }
        env.storage().instance().set(&DataKey::Admin, &admin);
        Ok(())
    }

    fn stored_admin(env: Env) -> Result<Address, Error> {
        env.storage()
            .instance()
            .get(&DataKey::Admin)
            .ok_or(Error::AlreadyInitialized)
    }

    /// `#[only_owner]` expands to an ownership check and a require_auth before
    /// the body runs, so the authorization is real even though it is invisible
    /// here. Verified against docs.rs/stellar-macros 0.7.2.
    #[only_owner]
    pub fn set_owner_fee(env: Env, fee: i128) {
        env.storage().instance().set(&DataKey::Paused, &fee);
    }

    /// Stacked attributes: the authorizing one still has to be found when it
    /// is not the attribute nearest the function.
    #[only_role(operator, "manager")]
    #[when_not_paused]
    pub fn set_operator_fee(env: Env, fee: i128) {
        env.storage().instance().set(&DataKey::Paused, &fee);
    }
}

/// A mock contract inside a `#[cfg(test)] mod` is never compiled into the
/// deployed wasm, so the rules that protect a deployed contract do not apply
/// to it.
#[cfg(test)]
mod tests {
    use super::*;

    #[contract]
    pub struct MockToken;

    #[contractimpl]
    impl MockToken {
        pub fn set_balance(env: Env, who: Address, amount: i128) {
            env.storage().persistent().set(&DataKey::Balance(who), &amount);
        }
    }
}
