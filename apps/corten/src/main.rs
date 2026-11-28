//! The corten app of the framework benchmark (ADR 0042, issue #97).
//!
//! Corten has no data layer and no sign-in. The app is hand-written: sqlx for PostgreSQL, a
//! session table that follows the design of spinup, argon2id with the spinup parameters, and an
//! `Identify` that reads the session cookie (the approach of the Corten guide, "Who is asking").
//!
//! | Route | What |
//! |---|---|
//! | `GET /health/live` | the health route of Corten (no database call) |
//! | `POST /api/auth/register` | a new user, 201 |
//! | `POST /api/auth/login` | a session row and the `session` cookie |
//! | `GET /api/notes?limit=50` | the first notes of the session user in id order |
//!
//! Commands: `serve` (the default) and `migrate` (the sqlx migrations in `migrations/`).

use std::time::Duration;

use argon2::{
    Algorithm, Argon2, PasswordHash, PasswordHasher, PasswordVerifier, Version,
};
use chrono::{DateTime, Utc};
use corten::{
    JsonError, JsonResponse,
    http::{StatusCode, request::Parts},
    prelude::*,
    security::{
        Nonce,
        cookie::{self, SetCookie},
    },
};
use sha2::{Digest, Sha256};
use sqlx::{PgPool, postgres::PgPoolOptions};

/// The name of the session cookie (the spinup name).
const COOKIE: &str = "session";
/// The absolute lifetime of a session: 7 days, the spinup value.
const SESSION_LIFETIME: Duration = Duration::from_secs(7 * 24 * 60 * 60);
const MIN_PASSWORD: usize = 12;
const MAX_PASSWORD: usize = 512;
const DEFAULT_LIMIT: u32 = 50;
const MAX_LIMIT: u32 = 100;
/// The sqlx default pool size. `DATABASE_MAX_CONNS` changes it, 40 at most (ADR 0042, section 10).
const DEFAULT_POOL: u32 = 10;

/// What the handlers share: the pool and a hash that an unknown email verifies.
#[derive(Clone)]
pub struct Db {
    pool: PgPool,
    dummy_hash: std::sync::Arc<str>,
}

#[corten::routes(api = ApiRoot, state = Db)]
mod api {
    #[route("/api")]
    pub struct ApiRoot;

    #[route("/api/auth/register", post = crate::register, no_store)]
    pub struct Register;

    #[route("/api/auth/login", post = crate::login, no_store)]
    pub struct Login;

    #[route("/api/notes", get = crate::list_notes, no_store)]
    pub struct Notes {
        #[route(query)]
        pub query: crate::NotesQuery,
    }
}

/// The query of the list route.
#[derive(Clone, Default, Route, Fields)]
#[route(query)]
pub struct NotesQuery {
    pub limit: Option<u32>,
}

/// The session user: the session row that the cookie names, read with its user in one query.
#[derive(Clone, Hash)]
pub struct User {
    id: i64,
}

impl Identify<Db> for User {
    async fn identify(parts: &Parts, db: &Db) -> Result<Self, Refused> {
        let Some(token) = cookie::get(&parts.headers, COOKIE) else {
            return Err(Refused::sign_in(&api::Login));
        };
        let found: Result<Option<(i64,)>, sqlx::Error> = sqlx::query_as(
            "SELECT s.user_id FROM sessions s JOIN users u ON u.id = s.user_id \
             WHERE s.token = $1 AND current_timestamp < s.expiry",
        )
        .bind(hash_token(token))
        .fetch_optional(&db.pool)
        .await;
        match found {
            Ok(Some((id,))) => Ok(User { id }),
            Ok(None) => Err(Refused::sign_in(&api::Login)),
            Err(error) => Err(Refused::unavailable(error)),
        }
    }
}

/// The JSON body of the sign-up and the sign-in.
#[derive(FromJson)]
pub struct Credentials {
    email: String,
    password: String,
}

#[derive(ToJson)]
struct UserOut {
    id: i64,
    email: String,
}

#[derive(ToJson)]
struct UserAnswer {
    user: UserOut,
}

#[derive(ToJson)]
struct Problem<'a> {
    error: &'a str,
}

fn refused(status: StatusCode, error: &str) -> JsonError {
    Json(Problem { error }).with_status(status).into()
}

/// One item of the list. The fields follow the neutral contract (ADR 0042, section 9.2).
#[derive(sqlx::FromRow, ToJson)]
pub struct Note {
    id: i64,
    title: String,
    body: String,
    created_at: DateTime<Utc>,
    updated_at: DateTime<Utc>,
}

#[derive(ToJson)]
pub struct NoteList {
    items: Vec<Note>,
}

pub async fn register(State(db): State<Db>, Json(input): Json<Credentials>) -> Result<JsonResponse, JsonError> {
    let email = input.email.trim().to_lowercase();
    let n = input.password.chars().count();
    if email.is_empty() || !email.contains('@') || !(MIN_PASSWORD..=MAX_PASSWORD).contains(&n) {
        return Err(refused(StatusCode::UNPROCESSABLE_ENTITY, "the email or the password is not valid"));
    }
    let hash = hash_password(input.password).await?;
    let inserted: Result<(i64,), sqlx::Error> =
        sqlx::query_as("INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id")
            .bind(&email)
            .bind(&hash)
            .fetch_one(&db.pool)
            .await;
    match inserted {
        Ok((id,)) => Ok(Json(UserAnswer { user: UserOut { id, email } }).with_status(StatusCode::CREATED)),
        Err(sqlx::Error::Database(e)) if e.is_unique_violation() => {
            Err(refused(StatusCode::CONFLICT, "the email is already in use"))
        }
        Err(error) => Err(error.into()),
    }
}

pub async fn login(State(db): State<Db>, Json(input): Json<Credentials>) -> Result<JsonResponse, JsonError> {
    let email = input.email.trim().to_lowercase();
    if input.password.chars().count() > MAX_PASSWORD {
        return Err(refused(StatusCode::UNAUTHORIZED, "the email or the password is wrong"));
    }
    let row: Option<(i64, String)> = sqlx::query_as("SELECT id, password_hash FROM users WHERE email = $1")
        .bind(&email)
        .fetch_optional(&db.pool)
        .await?;
    let (id, hash) = match row {
        Some(row) => row,
        None => {
            // The same time as a real check, so the answer does not say that the email is unknown.
            verify_password(db.dummy_hash.to_string(), input.password).await?;
            return Err(refused(StatusCode::UNAUTHORIZED, "the email or the password is wrong"));
        }
    };
    if !verify_password(hash, input.password).await? {
        return Err(refused(StatusCode::UNAUTHORIZED, "the email or the password is wrong"));
    }
    // 128 random bits from the OS, the token generator of Corten.
    let token = Nonce::generate().0.to_string();
    let expiry = Utc::now() + SESSION_LIFETIME;
    sqlx::query("INSERT INTO sessions (token, user_id, expiry) VALUES ($1, $2, $3)")
        .bind(hash_token(&token))
        .bind(id)
        .bind(expiry)
        .execute(&db.pool)
        .await?;
    let cookie = SetCookie::new(COOKIE, &token).max_age(SESSION_LIFETIME.as_secs() as i64);
    Ok(Json(UserAnswer { user: UserOut { id, email } }).with_cookie(cookie))
}

pub async fn list_notes(
    State(db): State<Db>,
    Caller(user): Caller<User>,
    Params(at): Params<api::Notes>,
) -> JsonResult<NoteList> {
    let limit = at.query.limit.unwrap_or(DEFAULT_LIMIT);
    if !(1..=MAX_LIMIT).contains(&limit) {
        return Err(refused(StatusCode::BAD_REQUEST, "limit must be a number from 1 to 100"));
    }
    let items: Vec<Note> = sqlx::query_as(
        "SELECT id, title, body, created_at, updated_at FROM notes WHERE user_id = $1 ORDER BY id LIMIT $2",
    )
    .bind(user.id)
    .bind(i64::from(limit))
    .fetch_all(&db.pool)
    .await?;
    Ok(Json(NoteList { items }))
}

/// The SHA-256 of a cookie token in hex: the store never holds the token itself.
fn hash_token(token: &str) -> String {
    let sum = Sha256::digest(token.as_bytes());
    let mut out = String::with_capacity(64);
    for b in sum {
        out.push_str(&format!("{b:02x}"));
    }
    out
}

/// argon2id with the spinup parameters (kit/auth/password.go): m=65536 KiB, t=3, p=4, a 32-byte key.
fn argon() -> Argon2<'static> {
    let params = argon2::Params::new(64 * 1024, 3, 4, Some(32)).expect("the argon2 parameters are valid");
    Argon2::new(Algorithm::Argon2id, Version::V0x13, params)
}

/// The PHC string of `password` with a random 16-byte salt, made on the blocking pool of tokio.
async fn hash_password(password: String) -> Result<String, corten::Error> {
    let hash = tokio::task::spawn_blocking(move || {
        argon().hash_password(password.as_bytes()).map(|h| h.to_string())
    })
    .await
    .map_err(corten::Error::from)?;
    hash.map_err(|e| corten::Error::from(std::io::Error::other(e.to_string())))
}

/// Whether `password` matches the PHC string `encoded`, checked on the blocking pool of tokio.
async fn verify_password(encoded: String, password: String) -> Result<bool, corten::Error> {
    tokio::task::spawn_blocking(move || {
        PasswordHash::new(&encoded).is_ok_and(|parsed| argon().verify_password(password.as_bytes(), &parsed).is_ok())
    })
    .await
    .map_err(corten::Error::from)
}

fn database_url() -> std::io::Result<String> {
    std::env::var("DATABASE_URL").map_err(|_| {
        std::io::Error::other("DATABASE_URL is not set\nTry: set DATABASE_URL to a postgres:// URL")
    })
}

/// The pool: the sqlx default size unless `DATABASE_MAX_CONNS` says, and a wait of 5 s for a
/// connection (the Corten guide, "Health"). The app never reads the CPU count.
async fn open_pool() -> std::io::Result<PgPool> {
    let size = match std::env::var("DATABASE_MAX_CONNS") {
        Ok(v) => v.parse::<u32>().ok().filter(|n| (1..=40).contains(n)).ok_or_else(|| {
            std::io::Error::other(format!("DATABASE_MAX_CONNS {v:?} is not a number from 1 to 40"))
        })?,
        Err(_) => DEFAULT_POOL,
    };
    PgPoolOptions::new()
        .max_connections(size)
        .acquire_timeout(Duration::from_secs(5))
        .connect_lazy(&database_url()?)
        .map_err(std::io::Error::other)
}

async fn migrate() -> std::io::Result<()> {
    let pool = open_pool().await?;
    let mut tries = 0;
    loop {
        match sqlx::migrate!("./migrations").run(&pool).await {
            Ok(()) => break,
            Err(error) if tries < 30 => {
                tries += 1;
                eprintln!("migrate: {error}, try {tries}");
                tokio::time::sleep(Duration::from_secs(1)).await;
            }
            Err(error) => return Err(std::io::Error::other(format!("migrate: {error}"))),
        }
    }
    println!("migrate: done");
    Ok(())
}

async fn serve() -> std::io::Result<()> {
    let pool = open_pool().await?;
    let dummy_hash = hash_password("corten dummy password".to_string()).await.map_err(|e| std::io::Error::other(e.to_string()))?;
    let db = Db { pool, dummy_hash: dummy_hash.into() };
    let app = App::new(Routes::new()).api(|routes| api::api(routes, db));
    corten::serve(app).await
}

#[tokio::main]
async fn main() -> std::io::Result<()> {
    match std::env::args().nth(1).as_deref().unwrap_or("serve") {
        "serve" => serve().await,
        "migrate" => migrate().await,
        other => Err(std::io::Error::other(format!("unknown command {other:?}\nTry: serve or migrate"))),
    }
}
