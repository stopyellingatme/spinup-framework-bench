# Configuration sheet: loco (Loco 1.3.1, axum and SeaORM 2.0)

Label: **Session sign-in wired by hand**. The session store is first-party (the `auth_session` feature of loco-rs with `store: database`). The SaaS starter signs in with a JWT, so the app replaces the sign-in handler and adds the session lookup of the user. The section "Hand-written parts" lists each part and the reason (ADR 0042, section 10, item 10, and section 19).

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

Review of 2026-11-28: a reviewer opened the source of each row. The sheet now holds the corrections. See the section "Corrections of the review". The review ran no Docker command, so the sections "Image" and "Conformance" keep the values of the earlier run. The reviewer did not repeat them.

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| loco-rs | 1.3.1 (published 2026-11-06, `rust_version` 1.94) | https://crates.io/api/v1/crates/loco-rs and https://github.com/loco-rs/loco/releases/tag/v1.3.1 | verified |
| loco CLI (`loco new`) | 1.3.1 (published 2026-11-06) | https://crates.io/api/v1/crates/loco | verified |
| loco-gen (the scaffold templates) | 1.3.1 (published 2026-11-06) | https://crates.io/api/v1/crates/loco-gen | verified |
| sea-orm, sea-orm-migration | 2.0.4 | `Cargo.lock` of this app and https://docs.rs/sea-orm/2.0.4/sea_orm/ | verified |
| sqlx (the driver under SeaORM, `sqlx-postgres`, rustls) | 0.9.1 | `Cargo.lock` of this app | verified |
| axum | 0.8.9 | `Cargo.lock` of this app | verified |
| tokio | 1.54.1 | `Cargo.lock` of this app | verified |
| argon2, password-hash | 0.5.3, 0.5.0 | `Cargo.lock` of this app | verified |
| serde_json | 1.0.154 | `Cargo.lock` of this app | verified |
| Rust | 1.100.0 (`rustc 1.100.0 (0ef1bc386 2026-11-09)`). Release 1.100.0 is dated 2026-11-12. Release 1.100.1 exists (2026-11-27) and the app does not use it | https://github.com/rust-lang/rust/blob/master/RELEASES.md and https://hub.docker.com/v2/repositories/library/rust/tags/1.100.0-bookworm. The commit hash of `rustc -V` came from `docker run` in the earlier run. The reviewer did not repeat it | verified |
| Build image | `rust:1.100.0-bookworm@sha256:75d26c23c24cc6ea1cdabf0714a6bff8fd7bf3248716043fd7ae86dac7f41b94` (the same digest as `rust:1-bookworm` on 2026-11-28) | https://hub.docker.com/v2/repositories/library/rust/tags/1.100.0-bookworm (tag digest equal, `arm64` `v8` present) and https://hub.docker.com/v2/repositories/library/rust/tags/1-bookworm (same digest on 2026-11-28) | verified |
| Runtime image | `debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e` | https://hub.docker.com/v2/repositories/library/debian/tags/bookworm-slim (tag digest equal, `arm64` `v8` present) | verified |

Rust 1.100.0 differs from the issue and from ADR 0042, section 18.3, which name `rust:1.94-bookworm`. The generated Dockerfile of loco-gen 1.3.1 names `rust:1.94.0-slim`. Rust 1.94 is the minimum of loco-rs. The app uses the current stable compiler, because the lockfile resolves the newest dependencies. Nobody tested the build with Rust 1.94.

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
| Server | the axum server inside the binary (`bench_loco-cli start`). One process. A tokio multi-thread runtime from `#[tokio::main]` | `src/bin/main.rs` of this app, https://github.com/loco-rs/loco/blob/v1.3.1/src/boot.rs, and https://loco.rs/docs/how-to/deploy/ | verified |
| Proxy | none. The server answers HTTP/1.1 on port 5150 | `Dockerfile` (no proxy, `EXPOSE 5150`) and ADR 0042, section 5 | verified |
| `LOCO_ENV` | `production` (also set in the image). The banner prints `environment: production` and `compilation: release` | https://github.com/loco-rs/loco/blob/v1.3.1/src/environment.rs (the order is `LOCO_ENV`, `RAILS_ENV`, `NODE_ENV`, and the default is `development`) and https://loco.rs/docs/how-to/deploy/. The banner text came from `app.log` of the earlier run. The reviewer did not repeat it | verified |
| `LOG_LEVEL` | `warn` (`logger.level` of `config/production.yaml`, the default is `info`). The format stays `json` | https://github.com/loco-rs/loco/blob/v1.3.1/loco-new/base_template/config/production.yaml.t (`level` default `info`, `format: json`) and `config/production.yaml` of this app | verified |
| Request logger | off (`middlewares.logger.enable: false`) | https://github.com/loco-rs/loco/blob/v1.3.1/src/controller/middleware/mod.rs (the logger is on by default, and the key `enable: false` turns it off) and https://loco.rs/docs/reference/middleware/ | verified |
| `HOST` | `http://localhost`. The production file needs it for links in mail. Without `https://` the session cookie has no `Secure` flag | `config/production.yaml` and https://github.com/loco-rs/loco/blob/v1.3.1/src/auth/cookies.rs (`Secure` comes from `auth.session.secure`, or it is on when `server.host` starts with `https://`) | verified |
| `BINDING`, `PORT` | `0.0.0.0` (the production default), `5150` | https://github.com/loco-rs/loco/blob/v1.3.1/loco-new/base_template/config/production.yaml.t (`binding` default `0.0.0.0`, `port` default 5150) | verified |
| `TOKIO_WORKER_THREADS` | `1` for one core, `2` for two cores, in the descriptor key `workers`. Loco has no thread setting. Test of 2026-11-28: the start line printed 1 and 2. With no variable, the count follows the cpuset (1 with `--cpuset-cpus=2`, 2 with `--cpuset-cpus=2,3`) | https://docs.rs/tokio/1.54.1/tokio/runtime/struct.Builder.html#method.worker_threads (the default is `std::thread::available_parallelism`, and `TOKIO_WORKER_THREADS` overrides it), https://doc.rust-lang.org/std/thread/fn.available_parallelism.html (Linux affinity mask and cgroup quota), https://loco.rs/docs/how-to/deploy/ (no thread setting), and the test of the earlier run | verified |
| Blocking threads | the tokio default (up to 512, made on demand). The app does no `spawn_blocking` of its own | https://docs.rs/tokio/1.54.1/tokio/runtime/struct.Builder.html#method.max_blocking_threads (the default is 512). `src/` calls `spawn_blocking` only in the CLI task `user_delete`, not in a request path. The reviewer did not check the use of blocking threads inside the libraries, and nobody took a count under load | verified |
| Pool size | `DB_MAX_CONNECTIONS=10`, the default of the generated `config/production.yaml`. 40 at most (ADR 0042, section 10, item 5) | https://github.com/loco-rs/loco/blob/v1.3.1/loco-new/base_template/config/production.yaml.t (`max_connections` default 10) and https://github.com/loco-rs/loco/blob/v1.3.1/src/db/connect.rs (`max_connections`). The Rust helper `db_max_conn()` returns 20, but the template does not use it. The sweep stays at 40 or less | verified |
| Minimum pool | `DB_MIN_CONNECTIONS=1` (the default of the file) | the same template (`min_connections` default 1) and `src/db/connect.rs` | verified |
| `DB_IDLE_TIMEOUT` | 500 ms (the default of the file). The sqlx reaper runs every 500 ms. It closes each connection that was idle for more than 500 ms, also below the minimum. Then it opens new connections up to the minimum. A new connection prepares its statements again | the same template (`idle_timeout` default 500), https://github.com/loco-rs/loco/blob/v1.3.1/src/db/connect.rs (`Duration::from_millis(config.idle_timeout)`), and https://github.com/launchbadge/sqlx/blob/v0.9.1/sqlx-core/src/pool/inner.rs (`spawn_maintenance_tasks`: the period is the idle timeout, `is_beyond_idle_timeout` does not look at `min_connections`, then `min_connections_maintenance`) | verified |
| `DB_CONNECT_TIMEOUT` | 30,000 ms, set in `fwbench.json` `env`. The default of the file is 500 ms. SeaORM also uses it as the sqlx acquire timeout, because this app does not set `acquire_timeout`. With 500 ms, a request that waits more than 500 ms for a pool connection fails, so a small pool at high concurrency makes `500` answers where other frameworks queue the request. The value 30 s is the sqlx default of `acquire_timeout`. It makes the pool queue as the other apps do. This is a deviation from the Loco default, for fairness (ADR 0042, section 10) | https://github.com/loco-rs/loco/blob/v1.3.1/src/db/connect.rs (the config key `acquire_timeout` is optional and this app does not set it), https://github.com/SeaQL/sea-orm/blob/2.0.4/src/driver/sqlx_common.rs (`connect_timeout` goes to the sqlx `acquire_timeout`, and `acquire_timeout` overrides it when set), and https://github.com/launchbadge/sqlx/blob/v0.9.1/sqlx-core/src/pool/options.rs (`acquire_timeout: Duration::from_secs(30)` in `PoolOptions::new`) | verified (2026-11-28) |
| `DB_AUTO_MIGRATE` | `true` (the default). The start runs the migrator, which finds no pending migration after `db migrate` | the template `production.yaml.t` (`DB_AUTO_MIGRATE` default `true`) and https://github.com/loco-rs/loco/blob/v1.3.1/src/boot.rs (`db::converge`). The log line came from the earlier run | verified |
| Workers | `BackgroundAsync` (the `--bg async` flag). The only job is the welcome mail of the sign-up | https://github.com/loco-rs/loco/blob/v1.3.1/loco-new/src/settings.rs (`--bg async` gives `BackgroundAsync`) and `config/production.yaml` | verified |
| Query protocol | sqlx sends prepared statements (`$1`). The mapping says `prepared` | https://docs.rs/sqlx/0.9.1/sqlx/query/struct.Query.html (`persistent` defaults to `true`), and `src/` and sea-orm 2.0.4 set no override. The `pg_stat_statements` text of the earlier run is not in the repository, and the reviewer did not repeat it | verified |
| Data path | SeaORM entity query: `Entity::find().filter(Column::UserId.eq(id)).order_by_asc(Column::Id).limit(50).all(&db)`. The switch `NOTES_DATA_PATH=raw` uses the SeaORM statement API (`NoteDto::find_by_statement`) with hand-written SQL | `src/controllers/notes.rs` (read by the reviewer) | verified |
| Serializer | `format::json`, which uses `serde_json` | https://github.com/loco-rs/loco/blob/v1.3.1/src/controller/format.rs (`format::json` calls `serde_json::to_writer`) | verified |
| `SESSION_SECRET` | a fixed value of 64 characters in the descriptor. The seed cookies need the same secret in the measured container. Loco sets no minimum length. If `SESSION_SECRET` is not set, the start stops: `config/production.yaml` of this app reads it with `get_env` and no default, and that render fails. If the secret is empty, the start continues. Then `key_for` returns an error in production, and a request that needs the session fails | ADR 0042, section 8.6, item 3, `config/production.yaml` of this app, https://github.com/loco-rs/loco/blob/v1.3.1/src/tera.rs (`get_env` with no default returns an error), https://github.com/loco-rs/loco/blob/v1.3.1/src/auth/cookies.rs (`key_for`, `uses_default_secret`, `derive_key`), and https://github.com/loco-rs/loco/blob/v1.3.1/src/auth/session_store/mod.rs (`validate` at boot does not check the secret) | verified |
| `JWT_SECRET` | a fixed value. The production file needs it. Only the starter routes that the benchmark does not call use it | `production.yaml.t` (`get_env(name="JWT_SECRET")` has no default) and https://loco.rs/docs/how-to/deploy/ (the app refuses to start when it is missing) | verified |
| Response cache and query cache | none. The `cache` section is not set. `src/` has no use of `ctx.cache`. The feature `cache_inmem` is in the scaffold list, but no code reads it. The `etag` layer is not a cache (see the section "Middleware that the routes pass") | https://github.com/loco-rs/loco/blob/v1.3.1/src/controller/middleware/etag.rs, ADR 0042, section 10, item 7 | verified |
| Release profile | the default of the scaffold (`opt-level = 3`, no LTO, `codegen-units` default) | https://github.com/loco-rs/loco/blob/v1.3.1/loco-new/base_template/Cargo.toml.t (no `[profile.release]`) and https://loco.rs/docs/how-to/deploy/ (`cargo build --release`, no LTO advice) | verified |
| Official deploy advice | `cargo build --release`, then the binary with `config/` on `debian:bookworm-slim` | https://github.com/loco-rs/loco/blob/v1.3.1/loco-gen/src/templates/deployment/docker/docker.t and https://loco.rs/docs/how-to/deploy/ | verified |

The sweep points are in `fwbench.json` (`sweep`). For one core they are 4, 10, 16, 32, and 40 connections, and 10 connections with a minimum pool of 10. For two cores they are 8, 10, 16, 24, and 40 connections, and 16 connections with a minimum pool of 16. The minimum-pool points do not keep the connections open. The sqlx reaper closes a connection that is idle for more than 500 ms, also below the minimum, and then opens a new one. A minimum pool only makes the new connection ready before the next request needs it.

## Session model

- Sources of this section: https://github.com/loco-rs/loco/blob/v1.3.1/src/auth/session_store/mod.rs, `session_store/db.rs`, `auth/session.rs`, and `auth/cookies.rs`. The reviewer read them, and the statements below match them.
- The session is the `auth_session` feature of loco-rs 1.3.1 with `auth.session.store: database`. This is first-party code of Loco. The benchmark did not write a session store.
- The store creates the tables `loco_sessions` and `loco_remember_tokens` on first use, with `CREATE TABLE IF NOT EXISTS` under an advisory lock. In the check this happens during the seed, so the template `bench_seed` holds the tables. The migration command does not create them.
- The cookie `loco_session` holds a signed random id (HMAC with a key from `SESSION_SECRET`). The table keeps the SHA-256 hash of the id (`id_hash`). The attributes are `HttpOnly`, `SameSite=Lax`, and `Path=/`. The cookie has no `Max-Age`.
- The idle lifetime is `ttl: 604800` (7 days). It slides: a request in the second half of the window writes a new `expires_at`. The seeded sessions are new, so the window of the check wrote nothing (label `read only`). If the measurement starts more than 3.5 days after the seed, the first request of each session makes one `UPDATE`. `session_lifetime_s` is 604,800. The server keeps no absolute lifetime.
- A request reads the session row (`SELECT user_key, data, expires_at FROM loco_sessions WHERE id_hash = $1`). Then `CurrentUser<users::Model>` loads the user by `pid`. The table `users` of the starter has no index on `pid`. With 100 users this is a small sequential scan. This is the starter schema, and the app does not change it.
- The store purges expired rows after a write, with a chance of 1 in 64 (`PURGE_ONE_IN`). A read-only request never purges.

## Password hash

| Item | Value |
|---|---|
| Library | `argon2` 0.5.3 (RustCrypto) through `password-hash` 0.5.0. loco-rs 1.3.1 uses the same crate |
| Backend | pure Rust on linux/arm64. Version 0.5.3 has no thread pool (https://docs.rs/crate/argon2/0.5.3/features lists no `parallel` feature, and `Cargo.lock` has no `rayon`): it computes the 4 lanes one after the other on the tokio worker thread of the request |
| Parameters (Table 1) | `PASSWORD_HASH=argon2id` (the default of the descriptor): argon2id, `m=65536` KiB, `t=3`, `p=4`, 16-byte salt, 32-byte key. The stored PHC string starts with `$argon2id$v=19$m=65536,t=3,p=4` (checked in the database) |
| Table 2 | `PASSWORD_HASH=loco`: `loco_rs::hash::hash_password`, argon2id with `Params::default()` (`m=19456`, `t=2`, `p=1`). The stored string starts with `$argon2id$v=19$m=19456,t=2,p=1` (checked) |
| Check | `loco_rs::hash::verify_password` for both. It reads the parameters from the PHC string |
| Parallelism | `p=4` gives 4 lanes, not 4 threads. The hash runs on the async worker and blocks it. This is the default behaviour of the Loco starter |
| Not done | A dummy hash for an unknown email. The starter answers `401` at once, so an unknown email is faster than a wrong password |

## Middleware that the routes pass

The default stack of loco-rs 1.3.1 (`default_middleware_stack`), from the outside to the inside. Every route passes the same stack. The sources are https://github.com/loco-rs/loco/blob/v1.3.1/src/controller/middleware/mod.rs, https://loco.rs/docs/reference/middleware/, and https://loco.rs/docs/explanation/architecture/. The order and the states are verified.

| Layer | State | Note |
|---|---|---|
| `powered_by` | on | adds `x-powered-by: loco.rs`. It has no `enable` key. Only `server.ident` set to an empty string turns it off |
| `fallback` | off | off in production by default |
| `request_id` | on | adds `x-request-id`. It keeps the value of the request header, or it makes a UUID when the header is absent |
| `logger` (tower-http trace layer) | off | turned off by this app |
| `secure_headers` | off | off by default |
| `static_assets` | off | off by default |
| `timeout_request` | off | off by default |
| `compression` | off | off by default |
| `remote_ip` | off | off by default |
| `etag` | on | does not hash the body and adds no `ETag`. It answers `304` only when the request has `If-None-Match` and the response already has an equal `ETag` header. No route of this app sets `ETag`, and the load generator sends no `If-None-Match`, so the layer only reads two headers |
| `catch_panic` | on | |
| `cors` | off | off by default |
| `auth_session` | on | gives each request the session state, and writes the pending session changes before the answer. Loco inserts it as the second layer of the stack. It is on when `auth.session.store` is `database` or `redis` |
| `limit_payload` | on | the default body limit (2 MB). It has no `enable` key |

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

## Corrections of the review (2026-11-28)

1. The `etag` layer does not hash the body. The old text said that it hashes a `200` answer and adds `ETag`. The code of loco-rs 1.3.1 only compares `If-None-Match` with an `ETag` header that the response already has. The table now says this.
2. Loco itself does not check the session secret at the start. An empty secret makes `key_for` fail in production, so a request that needs the session fails. Loco also sets no minimum length for the secret. The old text said "64 or more characters". In this app an unset `SESSION_SECRET` still stops the start, because `config/production.yaml` reads it with no default (see correction 9).
3. The row `DB_CONNECT_TIMEOUT` is now verified. SeaORM 2.0.4 passes `connect_timeout` to the sqlx `acquire_timeout`. This app sets no `acquire_timeout`, so a request fails after 500 ms of wait for a pool connection.
4. The row "Blocking threads" is now verified for the default of 512. Nobody counted the threads under load.
5. The sources of the production defaults now name the template `loco-new/base_template/config/production.yaml.t`. The old text named the scaffold only.
6. The purge of expired sessions is 1 in 64 after a write.
7. The row `loco-gen` named a download link. It now names the crate page.
8. The review did not repeat these items, because the task forbids Docker: the image size and the image tag, the `rustc -V` commit hash, the conformance output, the banner of `app.log`, and the start line of the worker test. They keep the values of the earlier run.
9. Second review (2026-11-28): the row `SESSION_SECRET` said that a missing secret does not stop the start. That is true for Loco, but this app reads `SESSION_SECRET` with `get_env` and no default. The render of `config/production.yaml` fails, so the start stops. The row now says this.
10. Second review: the row `DB_IDLE_TIMEOUT` said that the pool closes only the idle connections above the minimum. sqlx 0.9.1 closes every connection that is idle for more than 500 ms, and then opens new ones up to the minimum. The row, the sweep text, and the fairness note now say this.
11. Second review: the fairness notes said that the welcome mail is extra work in W3. W3 is the sign-in. The mail and the verification token belong to the sign-up, which runs only in the seed. The note now says this.

## Fairness notes of the review

- Fixed on 2026-11-28: the pool acquire timeout was 500 ms (the Loco default). A small pool at high concurrency then made `500` answers where other frameworks queue the request. `fwbench.json` now sets `DB_CONNECT_TIMEOUT=30000`, the sqlx default of 30 s.
- The idle timeout is 500 ms (the Loco default). The sqlx reaper closes every connection that is idle for more than 500 ms, also below the minimum. The new connection that replaces it prepares its statements again. The minimum-pool sweep points do not stop this. Under a closed-loop load the connections are seldom idle, so the effect is small. At a low open-loop rate or with a pool larger than the load needs, the effect is larger.
- The sign-in session lifetime of 7 days replaces the default of 1 day. This is a documented setting, and the seeded sessions need it.
- The sign-up hashes the password inside an open transaction, as the starter does. The transaction holds one pool connection while the hash runs. The sign-up runs only in the seed, so no measured workload pays this cost.
- The password check of the sign-in runs on the tokio worker, as the starter does. With one worker, the hash blocks every other request. W3 is the only workload with a hash.
- The sign-up sends the welcome mail through `BackgroundAsync` to the stub transport, and it writes the verification token. This work is in the sign-up only, so only the seed does it. W3 is the sign-in, and the sign-in sends no mail.
- ADR 0042, section 18.3, names `rust:1.94-bookworm`. The app uses `rust:1.100.0-bookworm`. The ADR needs the same change.
