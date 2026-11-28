//! Benchmark change: the password hash of the benchmark (ADR 0042, section 9.3).
//!
//! `PASSWORD_HASH=argon2id` (the default of the descriptor) uses argon2id with
//! the spinup parameters `m=65536`, `t=3`, `p=4` (Table 1).
//! `PASSWORD_HASH=loco` uses `loco_rs::hash::hash_password`, the default of
//! Loco: argon2id with `argon2::Params::default()` (Table 2).
//! The check uses `loco_rs::hash::verify_password` in both cases. It reads the
//! parameters from the stored PHC string.

use std::sync::OnceLock;

use argon2::{
    password_hash::{rand_core::OsRng, PasswordHasher, SaltString},
    Algorithm, Argon2, Params, Version,
};
use loco_rs::{hash, model::ModelError};

/// The spinup parameters: memory in KiB, iterations, and lanes.
const M_COST: u32 = 65_536;
const T_COST: u32 = 3;
const P_COST: u32 = 4;

fn use_loco_default() -> bool {
    static LOCO: OnceLock<bool> = OnceLock::new();
    *LOCO.get_or_init(|| std::env::var("PASSWORD_HASH").as_deref() == Ok("loco"))
}

/// Hashes a password with the configured parameters.
///
/// # Errors
///
/// When the hash library fails.
pub fn hash(password: &str) -> Result<String, ModelError> {
    if use_loco_default() {
        return hash::hash_password(password).map_err(|e| ModelError::Message(e.to_string()));
    }
    let params = Params::new(M_COST, T_COST, P_COST, None).map_err(ModelError::to_msg)?;
    let argon = Argon2::new(Algorithm::Argon2id, Version::V0x13, params);
    let salt = SaltString::generate(&mut OsRng);
    argon
        .hash_password(password.as_bytes(), &salt)
        .map(|h| h.to_string())
        .map_err(|e| ModelError::Message(e.to_string()))
}
