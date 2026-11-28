# Configuration sheet: corten (Corten 0.3.0, hand-written)

Label: **Reference (hand-written)**. Corten has no data layer, no sign-in, no migrations, and no generator for resources. The author wrote the whole app by hand. The row measures Rust, tokio, hyper, and sqlx more than a framework. The row is not like for like with the generated apps, and the report must say so (issue #97).

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| Corten (crate `corten-run`) | 0.3.0, released 2026-11-26 | https://github.com/corten-run/corten/releases/tag/v0.3.0 (`gh release view`) and https://crates.io/api/v1/crates/corten-run (max stable 0.3.0) | verified |
| hyper | 1.13.0 (in `Cargo.lock`) | https://crates.io/crates/hyper | verified |
| tokio | 1.54.1 (in `Cargo.lock`, the latest on crates.io) | https://crates.io/api/v1/crates/tokio | verified |
| sqlx (and `sqlx-postgres`) | 0.9.1 (the latest on crates.io, 2026-11-18) | https://crates.io/api/v1/crates/sqlx | verified |
| argon2 (RustCrypto) | 0.6.0 (the latest on crates.io) | https://crates.io/api/v1/crates/argon2 | verified |
| sha2 | 0.11.2 | https://crates.io/api/v1/crates/sha2 | verified |
| chrono | 0.4.45 | https://crates.io/api/v1/crates/chrono | verified |
| Rust toolchain | rustc 1.100.0, cargo 1.100.0 (the image `rust:1-trixie`). Corten needs 1.89 or later | `rustc --version` in the build image, https://github.com/corten-run/corten/blob/v0.3.0/Cargo.toml | verified |
| Build image | `rust:1-trixie@sha256:e84068000361bf3d4a5ba2b7647f62893528b1eb9f847d7a23b493f5ce8ea254` | `docker buildx imagetools inspect rust:1-trixie` (linux/arm64 present) | verified |
| Runtime image | `debian:trixie-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0` | `docker buildx imagetools inspect debian:trixie-slim` (linux/arm64 present) | verified |

The image pair is the pair of the `corten new` template (`crates/corten-cli/template/Dockerfile` at v0.3.0).

## Settings

| Setting | Value | Source | Verified |
|---|---|---|---|
| Server | `corten::serve`: hyper HTTP/1.1 on the tokio multi-thread runtime (`#[tokio::main]`). One process | https://github.com/corten-run/corten/blob/v0.3.0/docs/guide/app.md | verified |
| Proxy | none. The app answers HTTP/1.1 on port 8080. The deploy guide asks for a proxy only for live streams, and the app has none | https://github.com/corten-run/corten/blob/v0.3.0/docs/guide/deploy.md and ADR 0042, section 5 | verified |
| `HOST` | `0.0.0.0` (the template image sets it, and the descriptor sets it too). The default is loopback only | `docs/guide/app.md`, table "Concern" | verified |
| `PORT` | `8080` | `docs/guide/app.md` | verified |
| `TOKIO_WORKER_THREADS` | `1` for one core, `2` for two cores, in the descriptor key `workers` | https://docs.rs/tokio/1.54.1/tokio/runtime/struct.Builder.html#method.worker_threads | verified (see "Worker threads" below) |
| Release profile | `lto = "thin"`, the other values at the Cargo defaults (`opt-level = 3`, 16 codegen units), as `corten new` writes. `cargo build --release --locked` | `docs/guide/deploy.md`, section "The release profile" | verified |
| Allocator | jemalloc (`libjemalloc2`) through `LD_PRELOAD`, `MALLOC_CONF=background_thread:true,tcache_max:524288`, as the template image does | `crates/corten-cli/template/Dockerfile` at v0.3.0 | verified |
| Pool library | sqlx `PgPool` (`PgPoolOptions`) | https://docs.rs/sqlx/0.9.1/sqlx/pool/struct.PoolOptions.html | verified |
| Pool size | `DATABASE_MAX_CONNS=10` (the sqlx default `max_connections` is 10). 40 at most (ADR 0042, section 10). The app refuses a value above 40 | `sqlx-core` 0.9.1 `src/pool/options.rs` (`PoolOptions::new`) | verified |
| Acquire timeout | 5 s. The sqlx default is 30 s. The Corten guide asks for a short wait, and issue #97 gives 5 s | `docs/guide/app.md`, section "Health" | verified |
| Other pool values | the sqlx defaults: `min_connections` 0, `idle_timeout` 10 min, `max_lifetime` 30 min, `test_before_acquire` true | `sqlx-core` 0.9.1 `src/pool/options.rs` | verified |
| Query protocol | sqlx default: named prepared statements, statement cache of 100 for each connection. The mapping says `prepared` | `sqlx-postgres` 0.9.1 `src/options/mod.rs` (`statement_cache_capacity: 100`) | verified |
| Connection cap of the server | none (the Corten default). `App::max_connections` is not set | `crates/corten/src/app.rs` at v0.3.0 | verified |
| Logging | the Corten subscriber at `INFO`: one line at start and errors. No access log (`access_log` is off by default) | `docs/guide/app.md`, section "Access logs", and `crates/corten/src/log.rs` | verified |
| Session lifetime | 7 days, absolute (the spinup value). The cookie has `Max-Age=604800` | `kit/auth/auth.go` `DefaultLifetime` in the spinup repository | verified |
| Cookie | name `session`. `SetCookie` defaults: `HttpOnly; Secure; SameSite=Lax; Path=/`. The `Secure` flag stays. The benchmark tools send the cookie on HTTP | `docs/guide/app.md`, section "Who is asking", item 6 | verified |
| Host check | Corten answers `421` to a `Host` that is not `localhost` or an IP address. The harness uses `127.0.0.1`. If a load generator sends a host name, add that name to `HOSTS` | `docs/guide/app.md`, section "Host names" | verified (421 for `Host: fwbench-app:8080`, 200 for `localhost`) |
| Response encoding | the `compress` feature of the template is on. The load sends no `Accept-Encoding`, so the answers are identity | ADR 0042, section 9 | verified |
| Response cache and query cache | none. The list route is `no_store` | ADR 0042, section 10, item 7 | verified |

### Worker threads

The research says that `#[tokio::main]` ignores a `docker --cpus` quota. The test does not show that. Tokio uses `std::thread::available_parallelism`, and that function reads the cgroup quota. The author counted the `tokio-rt-worker` threads in `/proc/1/task` after 12 s (after the idle blocking thread stopped):

| Container | `TOKIO_WORKER_THREADS` | Worker threads |
|---|---|---|
| `--cpus=1` | `1` | 1 |
| `--cpus=1` | not set | 1 |
| `--cpus=2` | not set | 2 |
| `--cpus=4` | not set | 4 |
| `--cpus=4` | `2` | 2 |

The descriptor sets the value for each core count. Thus the result does not depend on how the harness limits the cores.

### Sweep

The sweep points are in `fwbench.json` (`sweep`). They change only the pool size (issue #97, "sqlx pool sized in the sweep (up to 40)"). For one core: 4, 8, 10, 16, 32, and 40 connections. For two cores: 8, 10, 16, 24, 32, and 40 connections.

## Session and authentication (hand-written)

Corten has no sign-in. It gives the `Identify` trait and `Caller<T>`, and the app brings the store and the hash (`docs/guide/app.md`, section "Who is asking"). The app follows that guide and the example `examples/auction-room` (a session table in the database).

- Tables: `users` (the spinup columns), `sessions` (`token`, `user_id`, `expiry`), and `notes` (ADR 0042, section 8.6). The sqlx migrations (`sqlx::migrate!`, the directory `migrations/`) create them. The command is `migrate`. The mapping says `"schema": "framework"`.
- The cookie holds a token of 128 random bits in hex (`corten::security::Nonce`, the token source of the auction example). The `sessions.token` column holds the SHA-256 of the token in hex.
- `Identify for User` reads the session and its user in one query (a join of `sessions` and `users`). A missing or unknown cookie is `Refused::sign_in`, and Corten answers a JSON route with a JSON `401`. A store error is `Refused::unavailable` (503).
- A sign-in inserts one session row. A list request never writes.
- Not done, because Corten has none and the route set is small: the cleanup of expired sessions, the lockout, the rate limit, and the sign-out. Thus `seed_env` is empty.

## Password hash

| Item | Value |
|---|---|
| Library | `argon2` 0.6.0 (RustCrypto), default features |
| Backend | pure Rust. The `parallel` feature (rayon) is off, so the 4 lanes run one after the other. The hash runs on the blocking pool of tokio (`spawn_blocking`), not on a worker thread |
| Parameters | argon2id, `m=65536` KiB, `t=3`, `p=4`, 16-byte salt, 32-byte key (the spinup defaults in `kit/auth/password.go`, RFC 9106 second option) |
| Format | the PHC string `$argon2id$v=19$m=65536,t=3,p=4$<salt>$<key>` |
| Source | https://docs.rs/argon2/0.6.0 (verified) |

An unknown email verifies a dummy hash, so the time equals the time of a real check. The app makes the dummy hash once at start.

## Middleware that the routes pass

The defaults of `corten::serve`, none removed: the host check (421), the cross-site check, the security headers (`Content-Security-Policy`, `X-Content-Type-Options`, `Referrer-Policy`, `X-Frame-Options`, `Cross-Origin-Opener-Policy`), compression with `Vary: accept-encoding`, the API layer that answers failures as JSON problems, and the health routes. No access log, no request id, and no CORS layer (the Corten defaults).

## Routes

| Route | Statements | Note |
|---|---|---|
| `GET /health/live` | 0 | the own health route of Corten. The body is `ok` (2 bytes), with `Cache-Control: no-store` and no `Set-Cookie` |
| `POST /api/auth/register` | 1 | answers 201 with `{"user": {"id", "email"}}` |
| `POST /api/auth/login` | 2 (one select, one insert) | answers 200 with `Set-Cookie` and `{"user": {"id", "email"}}` |
| `GET /api/notes?limit=50` | 2 | 401 (`application/problem+json`) with no valid session. `limit` defaults to 50 (1 to 100) |

## Image

| Item | Value |
|---|---|
| Tag | `fwbench-app-corten:1` |
| Architecture | linux/arm64 |
| Size | 111,019,322 bytes (111.0 MB). Most of it is `debian:trixie-slim` and jemalloc |
| User | `10001:10001` (the template user) |
| Binary | `/app/server` |

## Conformance (appcheck, slot 1, one core settings, 2026-11-28)

```
statements per request: 2.000 (limit 6), rows per request: 51.0, transactions per request: 1.822, WAL bytes per request: 15.3 (read only)
conformance passed
statements per request: 2.0 label: read only protocol: prepared
PASS: conformance of corten
```

| Request | Statements |
|---|---|
| W1 `GET /health/live` | 0 |
| W2 `GET /api/notes?limit=50` | 2: `SELECT s.user_id FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.token = $1 AND current_timestamp < s.expiry` and `SELECT id, title, body, created_at, updated_at FROM notes WHERE user_id = $1 ORDER BY id LIMIT $2` |

The plan of the list query is a `Limit` over an `Index Scan using notes_user_id_id_idx`. The label is `read only`.

## What differs from a default app

- Corten has no default app for this work. The session layer, the sign-in, the data layer, and the migrations are the choices of the author. They follow the Corten guide, the auction example, and the session design of spinup.
- The health route is `/health/live`, the own route of Corten. The mapping sets `healthz_path`. The app adds no `/healthz` route.
- The pool has an acquire timeout of 5 s, not the sqlx default of 30 s (the Corten guide and issue #97).
- The build uses `-j 2` because the machine is shared. This does not change the binary.
- The app role is `postgres`, because the harness gives that URL. The mapping says `"app_role": null`.
