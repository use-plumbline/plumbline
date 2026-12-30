#![no_std]
//! Every marked expression can carry a token-sized integer past its bounds.
use soroban_sdk::{contract, contractimpl, contracttype, Address, Env};

#[contracttype]
#[derive(Clone)]
pub enum DataKey {
    Balance(Address),
}

#[contracttype]
#[derive(Clone)]
pub struct Channel {
    pub allowance: i128,
    pub withdrawn: i128,
    pub nonce: u32,
}

/// Two variants of one struct that disagree about a field's type.
#[cfg(feature = "wide")]
pub struct Totals {
    pub supply: i128,
}
#[cfg(not(feature = "wide"))]
pub struct Totals {
    pub supply: u32,
}

mod counters {
    /// Not what `outstanding` means in the contract below.
    pub fn outstanding() -> u32 {
        1
    }
}

#[contract]
pub struct Vault;

#[contractimpl]
impl Vault {
    /// Both operands are i128 parameters.
    pub fn transfer(env: Env, from: Address, to: Address, amount: i128) {
        from.require_auth();
        let from_balance: i128 = env
            .storage()
            .persistent()
            .get(&DataKey::Balance(from.clone()))
            .unwrap_or(0);
        let to_balance: i128 = env
            .storage()
            .persistent()
            .get(&DataKey::Balance(to.clone()))
            .unwrap_or(0);
        env.storage()
            .persistent()
            .set(&DataKey::Balance(from), &(from_balance - amount)); //~ unchecked-arithmetic
        env.storage()
            .persistent()
            .set(&DataKey::Balance(to), &(to_balance + amount)); //~ unchecked-arithmetic
    }

    /// A compound assignment overflows just as readily as a binary operator.
    pub fn accumulate(_env: Env, amount: i128) -> i128 {
        let mut total = 0i128;
        total += amount; //~ unchecked-arithmetic
        total
    }

    /// The width is inferred through an unannotated binding: `fee` is i128
    /// because `amount` is.
    pub fn charge(_env: Env, amount: i128) -> i128 {
        let fee = amount * 3; //~ unchecked-arithmetic
        amount - fee //~ unchecked-arithmetic
    }

    /// A cast makes the width explicit.
    pub fn widen(_env: Env, amount: u64) -> i128 {
        (amount as i128) * 1000 //~ unchecked-arithmetic
    }

    /// Neither operand can be resolved, so the expression is reported rather
    /// than assumed safe.
    pub fn opaque(env: Env, who: Address) -> i128 {
        Self::rate(&env) * Self::weight(&env, who) //~ unchecked-arithmetic
    }

    fn rate(_env: &Env) -> i128 {
        1
    }

    fn weight(_env: &Env, _who: Address) -> i128 {
        1
    }

    /// Resolving a struct field must not silence it: these two are balances.
    pub fn remaining(env: Env) -> i128 {
        let channel = Self::channel(env);
        channel.allowance - channel.withdrawn //~ unchecked-arithmetic
    }

    /// The return type of a local helper says i128.
    pub fn double_rate(env: Env) -> i128 {
        Self::rate(&env) * 2 //~ unchecked-arithmetic
    }

    /// `supply` is declared twice with different types, so it stays unknown.
    pub fn grow(totals: Totals) {
        let _ = totals.supply + 1; //~ unchecked-arithmetic
    }

    /// `Ledger` is not declared in this file, so its fields are unknown.
    pub fn imported(ledger: other::Ledger) {
        let _ = ledger.nonce + 1; //~ unchecked-arithmetic
    }

    /// Another module's function shares a name with nothing in scope here.
    pub fn qualified(_env: Env) {
        let _ = other::rate() + 1; //~ unchecked-arithmetic
        let _ = outstanding() + 1; //~ unchecked-arithmetic
    }

    /// `state` is two things in one function, so its fields are unknown.
    pub fn rebound(env: Env, state: other::Ledger) {
        let _ = state.nonce + 1; //~ unchecked-arithmetic
        let state = Self::channel(env);
        let _ = state.nonce;
    }

    /// The signature says the returned total is an i128, which is a reason to
    /// report it, not to skip it.
    pub fn total(_env: Env, amounts: Vec<i128>) -> i128 {
        let mut total = 0;
        for amount in amounts {
            total += amount; //~ unchecked-arithmetic
        }
        total
    }

    /// Only the returned name takes the return type. `volume` does not.
    pub fn count_trades(_env: Env, amounts: Vec<i128>) -> u32 {
        let mut trades = 0;
        let mut volume = 0;
        for amount in amounts {
            trades += 1;
            volume += amount; //~ unchecked-arithmetic
        }
        trades
    }

    /// The loop variable is a second, unrelated `n`.
    pub fn reused(_env: Env, amounts: Vec<i128>) -> u32 {
        let n = 1;
        for n in amounts {
            let _ = n + other::fee(); //~ unchecked-arithmetic
        }
        n
    }

    /// One constant does not bound the other side.
    pub fn scaled(_env: Env, amount: i128) -> i128 {
        amount * SCALAR_7 //~ unchecked-arithmetic
    }

    fn channel(env: Env) -> Channel {
        env.storage().instance().get(&0u32).unwrap()
    }
}
