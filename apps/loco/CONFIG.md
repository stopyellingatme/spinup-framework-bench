# Configuration sheet: loco (Loco 1.3.1, axum and SeaORM 2.0)

Label: **Session sign-in wired by hand**. The session store is first-party (the `auth_session` feature of loco-rs with `store: database`). The SaaS starter signs in with a JWT, so the app replaces the sign-in handler and adds the session lookup of the user. The section "Hand-written parts" lists each part and the reason (ADR 0042, section 10, item 10, and section 19).

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| loco-rs | 1.3.1 (published 2026-11-06, `rust_version` 1.94) | https://crates.io/api/v1/crates/loco-rs and https://github.com/loco-rs/loco/releases/tag/v1.3.1 | verified |
| loco CLI (`loco new`) | 1.3.1 (published 2026-11-06) | https://crates.io/api/v1/crates/loco | verified |
| loco-gen (the scaffold templates) | 1.3.1 | https://crates.io/api/v1/crates/loco-gen/1.3.1/download | verified |
| sea-orm, sea-orm-migration | 2.0.4 | `Cargo.lock` of this app | verified |
| sqlx (the driver under SeaORM, `sqlx-postgres`, rustls) | 0.9.1 | `Cargo.lock` of this app | verified |
| axum | 0.8.9 | `Cargo.lock` of this app | verified |
| tokio | 1.54.1 | `Cargo.lock` of this app | verified |
| argon2, password-hash | 0.5.3, 0.5.0 | `Cargo.lock` of this app | verified |
| serde_json | 1.0.154 | `Cargo.lock` of this app | verified |
| Rust | 1.100.0 (`rustc 1.100.0 (0ef1bc386 2026-11-09)`) | `docker run rust:1.100.0-bookworm rustc -V` | verified |
| Build image | `rust:1.100.0-bookworm@sha256:75d26c23c24cc6ea1cdabf0714a6bff8fd7bf3248716043fd7ae86dac7f41b94` (the same digest as `rust:1-bookworm` on 2026-11-28) | `docker buildx imagetools inspect rust:1.100.0-bookworm` (linux/arm64/v8 present) | verified |
| Runtime image | `debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e` | `docker buildx imagetools inspect debian:bookworm-slim` (linux/arm64/v8 present) | verified |

Rust 1.100.0 differs from the issue, which names `rust:1.94-bookworm`. The generated Dockerfile of loco-gen 1.3.1 names `rust:1.94.0-slim`. Rust 1.94 is the minimum of loco-rs. The app uses the current stable compiler, because the lockfile resolves the newest dependencies. Nobody tested the build with Rust 1.94.

## How the app came from the scaffold

1. `loco new -n bench_loco --db postgres --bg async --assets none` (loco CLI 1.3.1, in a container of the build image). With these flags the CLI asks no question. It made the SaaS starter: users, the JWT sign-in, mailers, workers, and tasks.
2. The notes files follow the templates of loco-gen 1.3.1 for `cargo loco generate scaffold notes title:text! body:text! user:references --api` (`scaffold/api/controller.t`, `scaffold/api/dto.t`, and `model/model.t`). They are written by hand from those templates. The generator runs only inside a debug build of the app, and the machine load was high. The entity file has the form of `cargo loco db entities` (sea-orm-codegen).
3. The directories `.github/`, `.claude/`, `examples/`, and `tests/`, and the file `AGENTS.md`, are not in this directory. They are not part of the release binary. The scaffold tests check the JWT sign-in, which this app changed.

| Change from the scaffold | Reason |
|---|---|
| Feature `auth_session` added to `loco-rs` in `Cargo.toml` | The first-party session of Loco. See the section Session model |
| `config/production.yaml`: `auth.session` with `store: database`, `ttl: 604800`, `secret` from `SESSION_SECRET` | The session lives in the table `loco_sessions`. The default idle lifetime (1 day) is shorter than the 7 days that the seeded sessions need |
| `config/production.yaml`: `server.middlewares.logger.enable: false` | The issue asks for request tracing off. ADR 0042, section 9.1, item 4, allows it |
| `config/production.yaml`: `mailer.stub: true` in place of the SMTP block | The benchmark has no SMTP server. The sign-up sends a welcome mail. The stub transport keeps it in memory |
| `POST /api/auth/login` starts a session (`session.renew().set_user_id(pid)`) and answers `{"user": {"id", "pid", "email", "name"}}` | The starter answers a JWT. The benchmark needs a session cookie and the user id |
| `SessionUser for users::Model` (lookup by `pid`) | `CurrentUser<users::Model>` needs it. The code is the example of the loco-rs documentation (`auth/session.rs`) |
| `RegisterParams.name` is optional. A missing name becomes the local part of the email | The sign-up body of the benchmark has only `email` and `password` |
| `src/models/password.rs` and the dependency `argon2 = "0.5"` | `loco_rs::hash::hash_password` has fixed parameters. See the section Password hash |
| Migration `m20261128_000001_notes` with an index on `(user_id, id)` | The scaffold migration has no index. ADR 0042, section 8.6 needs it |
| The list action has one `SELECT ... LIMIT` and answers `{"items": [...]}` | The scaffold calls `query::paginate`, which adds a `COUNT` query, and answers `Page` with four counters |
| `src/bin/main.rs` prints `fwbench: tokio worker threads = <n>` at start | The harness verifies the worker count inside the container (ADR 0042, section 10, item 4) |
| `src/tasks/user_create.rs`: `name: Some(...)` | The type change of `RegisterParams.name` |

## Settings

| Setting | Value | Source | Verified |
|---|---|---|---|
| Server | the axum server inside the binary (`bench_loco-cli start`). One process. A tokio multi-thread runtime from `#[tokio::main]` | `src/bin/main.rs` of the scaffold and `src/boot.rs` of loco-rs 1.3.1 | verified |
| Proxy | none. The server answers HTTP/1.1 on port 5150 | ADR 0042, section 5 | verified |
| `LOCO_ENV` | `production` (also set in the image). The banner prints `environment: production` and `compilation: release` | `src/environment.rs` of loco-rs 1.3.1, and `app.log` of the check | verified |
| `LOG_LEVEL` | `warn` (`logger.level` of `config/production.yaml`, the default is `info`). The format stays `json` | `config/production.yaml` of the scaffold | verified |
| Request logger | off (`middlewares.logger.enable: false`) | `src/controller/middleware/logger.rs` and `mod.rs` of loco-rs 1.3.1 | verified |
| `HOST` | `http://localhost`. The production file needs it for links in mail. Without `https://` the session cookie has no `Secure` flag | `config/production.yaml` and `auth/cookies.rs` of loco-rs 1.3.1 | verified |
| `BINDING`, `PORT` | `0.0.0.0` (the production default), `5150` | `config/production.yaml` of the scaffold | verified |
| `TOKIO_WORKER_THREADS` | `1` for one core, `2` for two cores, in the descriptor key `workers`. Loco has no thread setting. Test of 2026-11-28: the start line printed 1 and 2. With no variable, the count follows the cpuset (1 with `--cpuset-cpus=2`, 2 with `--cpuset-cpus=2,3`) | https://docs.rs/tokio/1.54.1/tokio/runtime/struct.Builder.html#method.worker_threads and the test | verified |
| Blocking threads | the tokio default (up to 512, made on demand). The app does no `spawn_blocking` of its own | tokio documentation of `max_blocking_threads` | not verified (no count was taken under load) |
| Pool size | `DB_MAX_CONNECTIONS=10`, the default of the generated `config/production.yaml`. 40 at most (ADR 0042, section 10, item 5) | `config/production.yaml` of the scaffold and `src/db/connect.rs` of loco-rs 1.3.1 (`max_connections`) | verified |
| Minimum pool | `DB_MIN_CONNECTIONS=1` (the default of the file) | the same file | verified |
| `DB_IDLE_TIMEOUT` | 500 ms (the default of the file). The pool closes an idle connection above the minimum after 500 ms | `src/db/connect.rs` (`Duration::from_millis`) | verified |
| `DB_CONNECT_TIMEOUT` | 500 ms (the default of the file). Loco also uses it as the acquire timeout when `acquire_timeout` is not set | sqlx `PoolOptions` default and `src/db/connect.rs` | not verified (the acquire fallback was not read in sea-orm) |
| `DB_AUTO_MIGRATE` | `true` (the default). The start runs the migrator, which finds no pending migration after `db migrate` | `config/production.yaml` and the line `database: automigrate` in `app.log` | verified |
| Workers | `BackgroundAsync` (the `--bg async` flag). The only job is the welcome mail of the sign-up | `config/production.yaml` of the scaffold | verified |
| Query protocol | sqlx sends prepared statements (`$1`). The mapping says `prepared` | the `pg_stat_statements` text in `conformance.json` | verified |
| Data path | SeaORM entity query: `Entity::find().filter(Column::UserId.eq(id)).order_by_asc(Column::Id).limit(50).all(&db)`. The switch `NOTES_DATA_PATH=raw` uses the SeaORM statement API (`NoteDto::find_by_statement`) with hand-written SQL | `src/controllers/notes.rs` | verified |
| Serializer | `format::json`, which uses `serde_json` | `src/controller/format.rs` of loco-rs 1.3.1 | verified |
| `SESSION_SECRET` | a fixed value of 64 or more characters in the descriptor. The seed cookies need the same secret in the measured container. In production Loco refuses to start a session with no secret | ADR 0042, section 8.6, item 3, and `auth/cookies.rs` (`key_for`) | verified |
| `JWT_SECRET` | a fixed value. The production file needs it. Only the starter routes that the benchmark does not call use it | `config/production.yaml` of the scaffold | verified |
| Response cache and query cache | none. The `cache` section is not set. ETag is a validator, not a cache (the load generator sends no `If-None-Match`) | `src/controller/middleware/etag.rs`, ADR 0042, section 10, item 7 | verified |
| Release profile | the default of the scaffold (`opt-level = 3`, no LTO, `codegen-units` default) | `Cargo.toml` of the scaffold has no `[profile.release]` | verified |
| Official deploy advice | `cargo build --release`, then the binary with `config/` on `debian:bookworm-slim` | the template `deployment/docker/docker.t` of loco-gen 1.3.1 | verified |

The sweep points are in `fwbench.json` (`sweep`). For one core they are 4, 10, 16, 32, and 40 connections, and 10 connections with a minimum pool of 10. For two cores they are 8, 10, 16, 24, and 40 connections, and 16 connections with a minimum pool of 16. The minimum-pool points test the idle timeout of 500 ms.

## Session model

- The session is the `auth_session` feature of loco-rs 1.3.1 with `auth.session.store: database`. This is first-party code of Loco. The benchmark did not write a session store.
- The store creates the tables `loco_sessions` and `loco_remember_tokens` on first use, with `CREATE TABLE IF NOT EXISTS` under an advisory lock. In the check this happens during the seed, so the template `bench_seed` holds the tables. The migration command does not create them.
- The cookie `loco_session` holds a signed random id (HMAC with a key from `SESSION_SECRET`). The table keeps the SHA-256 hash of the id (`id_hash`). The attributes are `HttpOnly`, `SameSite=Lax`, and `Path=/`. The cookie has no `Max-Age`.
- The idle lifetime is `ttl: 604800` (7 days). It slides: a request in the second half of the window writes a new `expires_at`. The seeded sessions are new, so the window of the check wrote nothing (label `read only`). If the measurement starts more than 3.5 days after the seed, the first request of each session makes one `UPDATE`. `session_lifetime_s` is 604,800. The server keeps no absolute lifetime.
- A request reads the session row (`SELECT user_key, data, expires_at FROM loco_sessions WHERE id_hash = $1`). Then `CurrentUser<users::Model>` loads the user by `pid`. The table `users` of the starter has no index on `pid`. With 100 users this is a small sequential scan. This is the starter schema, and the app does not change it.
- The store purges expired rows at random (1 write in a fixed number). A read-only request never purges.

## Password hash

| Item | Value |
|---|---|
| Library | `argon2` 0.5.3 (RustCrypto) through `password-hash` 0.5.0. loco-rs 1.3.1 uses the same crate |
| Backend | pure Rust on linux/arm64. Version 0.5.3 has no thread pool: it computes the 4 lanes one after the other on the tokio worker thread of the request |
| Parameters (Table 1) | `PASSWORD_HASH=argon2id` (the default of the descriptor): argon2id, `m=65536` KiB, `t=3`, `p=4`, 16-byte salt, 32-byte key. The stored PHC string starts with `$argon2id$v=19$m=65536,t=3,p=4` (checked in the database) |
| Table 2 | `PASSWORD_HASH=loco`: `loco_rs::hash::hash_password`, argon2id with `Params::default()` (`m=19456`, `t=2`, `p=1`). The stored string starts with `$argon2id$v=19$m=19456,t=2,p=1` (checked) |
| Check | `loco_rs::hash::verify_password` for both. It reads the parameters from the PHC string |
| Parallelism | `p=4` gives 4 lanes, not 4 threads. The hash runs on the async worker and blocks it. This is the default behaviour of the Loco starter |
| Not done | A dummy hash for an unknown email. The starter answers `401` at once, so an unknown email is faster than a wrong password |

## Middleware that the routes pass

The default stack of loco-rs 1.3.1 (`default_middleware_stack`), from the outside to the inside. Every route passes the same stack.

| Layer | State | Note |
|---|---|---|
| `powered_by` | on | adds `x-powered-by: loco.rs` |
| `fallback` | off | off in production by default |
| `request_id` | on | adds `x-request-id` (a UUID for each request) |
| `logger` (tower-http trace layer) | off | turned off by this app |
| `secure_headers` | off | off by default |
| `static_assets` | off | off by default |
| `timeout_request` | off | off by default |
| `compression` | off | off by default |
| `remote_ip` | off | off by default |
| `etag` | on | hashes the body of a `200` answer and adds `ETag` |
| `catch_panic` | on | |
| `cors` | off | off by default |
| `auth_session` | on | gives each request the session state, and writes the pending session changes before the answer |
| `limit_payload` | on | the default body limit |

There is no CSRF layer, no rate limit, and no compression.

## Routes

| Route | Statements | Note |
|---|---|---|
| `GET /_health` | 0 | the health route of Loco (`with_default_routes`). The body is `{"ok":true}` (11 bytes). No `Set-Cookie` |
| `POST /api/auth/register` | `BEGIN`, `SELECT` of the email, `INSERT ... RETURNING`, `COMMIT`, `UPDATE` (the verification token) | answers `200` with `null` (the starter answer). It does not sign the user in |
| `POST /api/auth/login` | `SELECT` of the user by email, then `BEGIN`, `INSERT INTO loco_sessions`, `COMMIT` | answers `200` with `Set-Cookie: loco_session=...` and `{"user": {"id", "pid", "email", "name"}}` |
| `GET /api/notes?limit=50` | 3 (measured) | `401` with no session. `limit` defaults to 50 (1 to 100) |

The sign-in statements come from the code of loco-rs. Nobody counted them with `pg_stat_statements`.

## Image

| Item | Value |
|---|---|
| Tag | `fwbench-app-loco:1` |
| Architecture | linux/arm64 |
| Size | 123,455,432 bytes (123.5 MB) |
| User | `65532:65532` |
| Binary | `/usr/app/bench_loco-cli` (release build), with `config/` in `/usr/app` |
| Commands | the default command is `start`. `db migrate` runs the SeaORM migrations |

The Dockerfile uses BuildKit cache mounts (`fwdev-loco-registry` and `fwdev-loco-target`) for the cargo registry and the target directory. They make a rebuild faster. They do not change the binary.

## Conformance (appcheck, slot 3, one core settings, 2026-11-28)

```
statements per request: 3.000 (limit 6), rows per request: 52.0, transactions per request: 3.018, WAL bytes per request: 0.0 (read only)
conformance passed
statements per request: 3.0 label: read only protocol: prepared
PASS: conformance of loco
```

| Request | Statements |
|---|---|
| W1 `GET /_health` | 0 |
| W2 `GET /api/notes?limit=50` | 3: `SELECT user_key, data, expires_at FROM loco_sessions WHERE id_hash = $1`, `SELECT "users"."created_at", ... "users"."magic_link_expiration" FROM "users" WHERE "users"."pid" = $1 LIMIT $2`, `SELECT "notes"."created_at", "notes"."updated_at", "notes"."id", "notes"."title", "notes"."body", "notes"."user_id" FROM "notes" WHERE "notes"."user_id" = $1 ORDER BY "notes"."id" ASC LIMIT $2` |

Each statement runs outside an explicit transaction, so the request has 3 transactions. The plan of the list query is a `Limit` over an `Index Scan using notes_user_id_id_idx`. SeaORM selects every column of the entity, so the list query also reads `user_id`. The raw switch (`NOTES_DATA_PATH=raw`) selects five columns and passed the same check (3.000 statements, `read only`).

The table `notes` from the migration: `id bigint generated by default as identity`, `user_id bigint not null` with a foreign key to `users(id)` (cascade), `title text`, `body text`, `created_at` and `updated_at` `timestamptz` with the default `CURRENT_TIMESTAMP`, and the unique index `notes_user_id_id_idx` on `(user_id, id)`. ADR 0042 names `generated always`. The Loco helper `ColType::PkAuto` makes `generated by default`. The seed does not write the column `id`, so the difference has no effect.

## Hand-written parts

| Part | Why |
|---|---|
| The session sign-in in `src/controllers/auth.rs` (`login`) | The SaaS starter signs in with a JWT in the answer body. ADR 0042, section 9.2, item 9, needs a session in PostgreSQL |
| `SessionUser for users::Model` | `CurrentUser` needs it. The code is the documented example |
| The list action in `src/controllers/notes.rs` | The scaffold list runs `COUNT` and the page query, and its answer has counters. The benchmark needs one `SELECT` of 50 rows in the neutral shape |
| `src/models/password.rs` | The Table 1 parameters. Loco has no setting for them |

## What differs from a default app

- The health route is the Loco route `/_health`. The mapping names it. No new route was needed.
- The Dockerfile follows the loco-gen deployment template. It adds the digest pins, `-j 2`, `--locked`, the cache mounts, a non-root user, and `LOCO_ENV=production`.
- The starter routes for e-mail verification, password reset, magic links, and `GET /api/auth/current` stay in place. The last two still use the JWT. The benchmark does not call them.
- An unauthorized request logs one `ERROR` line and one `WARN` line (`sign in required`). This is the default of the Loco error handler. W2 sends only valid cookies, so the measured window logs nothing.
