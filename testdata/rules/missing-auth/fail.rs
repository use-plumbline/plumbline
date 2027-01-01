#![no_std]
//! Every entry point marked below writes storage with no authorization check
//! on any path through it, so anyone can call it.
use soroban_sdk::{contract, contracterror, contractimpl, contracttype, Address, Env};

#[contracttype]
#[derive(Clone)]
pub enum DataKey {
    Admin,
    Paused,
    Balance(Address),
    Claimed(Address),
    Locked,
    Season,
}

#[contracterror]
#[derive(Copy, Clone)]
#[repr(u32)]
pub enum Error {
    Refused = 1,
}

#[contract]
pub struct Vault;

/// A helper that reads the admin but never authorizes it. Reaching this from
/// an entry point must not satisfy the rule.
fn load_admin(env: &Env) -> Address {
    env.storage()
        .instance()
        .get(&DataKey::Admin)
        .unwrap_or_else(|| panic!("not initialized"))
}

#[contractimpl]
impl Vault {
    /// Anyone can seize the contract by reassigning the admin.
    pub fn set_admin(env: Env, new_admin: Address) { //~ missing-auth
        env.storage().instance().set(&DataKey::Admin, &new_admin);
    }

    /// Debits an arbitrary address with no proof the caller controls it.
    pub fn withdraw(env: Env, from: Address, amount: i128) { //~ missing-auth
        let balance: i128 = env
            .storage()
            .persistent()
            .get(&DataKey::Balance(from.clone()))
            .unwrap_or(0);
        env.storage()
            .persistent()
            .set(&DataKey::Balance(from), &(balance - amount));
    }

    /// Loading the admin is not the same as authorizing it.
    pub fn set_paused(env: Env, paused: bool) { //~ missing-auth
        let _admin = load_admin(&env);
        env.storage().instance().set(&DataKey::Paused, &paused);
    }

    /// Deleting state is a mutation too.
    pub fn purge(env: Env, who: Address) { //~ missing-auth
        env.storage().persistent().remove(&DataKey::Balance(who));
    }

    /// The opposite of an initialization guard: this one asserts the contract
    /// *is* already set up, which authorizes nothing. It must not be mistaken
    /// for the one-shot check that makes an initializer safe.
    pub fn reconfigure(env: Env, paused: bool) { //~ missing-auth
        if !env.storage().instance().has(&DataKey::Admin) {
            panic!("not initialized");
        }
        env.storage().instance().set(&DataKey::Paused, &paused);
    }

    /// `#[when_not_paused]` is a state check, not an authorization check —
    /// pausing a contract says nothing about who is calling it.
    #[when_not_paused]
    pub fn set_fee(env: Env, fee: i128) { //~ missing-auth
        env.storage().instance().set(&DataKey::Paused, &fee);
    }

    /// An early exit on a stored value is not a one-shot check when the
    /// function never sets that value: this runs whenever the lock is clear.
    pub fn sweep(env: Env, to: Address) -> Result<(), Error> { //~ missing-auth
        if env.storage().instance().get::<_, bool>(&DataKey::Locked).is_some() {
            return Err(Error::Refused);
        }
        env.storage().instance().set(&DataKey::Admin, &to);
        Ok(())
    }

    /// Once per user is not once: the caller picks the user.
    pub fn claim(env: Env, user: Address) -> Result<(), Error> { //~ missing-auth
        let key = DataKey::Claimed(user);
        if env.storage().persistent().get::<_, bool>(&key).is_some() {
            return Err(Error::Refused);
        }
        env.storage().persistent().set(&key, &true);
        Ok(())
    }

    /// The same, checked with `has`. From soroban-examples/merkle_distribution.
    pub fn claim_with_has(env: Env, user: Address) -> Result<(), Error> { //~ missing-auth
        let key = DataKey::Claimed(user);
        if env.storage().instance().has(&key) {
            return Err(Error::Refused);
        }
        env.storage().instance().set(&key, &true);
        Ok(())
    }

    /// The same again, with the key written in place.
    pub fn claim_in_place(env: Env, user: Address) -> Result<(), Error> { //~ missing-auth
        if env.storage().instance().has(&DataKey::Claimed(user.clone())) {
            return Err(Error::Refused);
        }
        env.storage().instance().set(&DataKey::Claimed(user), &true);
        Ok(())
    }

    /// Sets the key it checks, but `end_season` clears it, so this can run
    /// again and again.
    pub fn start_season(env: Env, prize: i128) -> Result<(), Error> { //~ missing-auth
        if env.storage().instance().get::<_, i128>(&DataKey::Season).is_some() {
            return Err(Error::Refused);
        }
        env.storage().instance().set(&DataKey::Season, &prize);
        Ok(())
    }

    pub fn end_season(env: Env) { //~ missing-auth
        env.storage().instance().remove(&DataKey::Season);
    }

    /// Both this function and `is_locked` call their key `key`. They are
    /// different keys, so nothing here stops a second call.
    pub fn set_fee_once(env: Env, fee: i128) -> Result<(), Error> { //~ missing-auth
        if is_locked(&env).is_some() {
            return Err(Error::Refused);
        }
        let key = DataKey::Paused;
        env.storage().instance().set(&key, &fee);
        Ok(())
    }

    /// The opposite check, written as a read: it requires the contract to be
    /// set up already.
    pub fn replace_admin(env: Env, admin: Address) -> Result<(), Error> { //~ missing-auth
        if env.storage().instance().get::<_, Address>(&DataKey::Admin).is_none() {
            return Err(Error::Refused);
        }
        env.storage().instance().set(&DataKey::Admin, &admin);
        Ok(())
    }
}

fn is_locked(env: &Env) -> Option<bool> {
    let key = DataKey::Locked;
    env.storage().instance().get(&key)
}
