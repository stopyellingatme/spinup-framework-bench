# Configuration sheet: corten (Corten 0.3.0, hand-written)

Label: **Reference (hand-written)**. Corten has no data layer, no sign-in, no migrations, and no generator for resources. The author wrote the whole app by hand. The row measures Rust, tokio, hyper, and sqlx more than a framework. The row is not like for like with the generated apps, and the report must say so (issue #97).

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

Review of 2026-11-28: a second reviewer checked every row against the official source and the code. One row is `not verified` (Host check), because the descriptor misses a needed value. Keep `"verified": false` until the correction in the section "Review corrections" is in the descriptor. The reviewer did not run Docker, so the measured values (thread counts, image size, conformance output) are the values of the author and are not repeated.

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| Corten (crate `corten-run`) | 0.3.0, released 2026-11-26 | https://github.com/corten-run/corten/releases/tag/v0.3.0 (`gh release view`) and https://crates.io/api/v1/crates/corten-run (max stable 0.3.0) | verified |
| hyper | 1.13.0 (in `Cargo.lock`) | https://crates.io/api/v1/crates/hyper (max stable 1.13.0, 2026-11-23). The `corten-run` manifest names hyper as its server library | verified |
| tokio | 1.54.1 (in `Cargo.lock`, the latest on crates.io) | https://crates.io/api/v1/crates/tokio | verified |
| sqlx (and `sqlx-postgres`) | 0.9.1 (the latest on crates.io, 2026-11-18) | https://crates.io/api/v1/crates/sqlx | verified |
| argon2 (RustCrypto) | 0.6.0 (the latest on crates.io) | https://crates.io/api/v1/crates/argon2 | verified |
| sha2 | 0.11.2 | https://crates.io/api/v1/crates/sha2 | verified |
| chrono | 0.4.45 | https://crates.io/api/v1/crates/chrono | verified |
| Rust toolchain | rustc 1.100.0, cargo 1.100.0 (the image `rust:1-trixie`). Corten needs 1.89 or later | https://github.com/corten-run/corten/blob/v0.3.0/Cargo.toml (`rust-version = "1.89"`), https://crates.io/api/v1/crates/corten-run/versions (0.3.0 `rust_version` 1.89), and the image config of the pinned digest (`RUST_VERSION=1.100.0`, read from the Docker registry API) | verified |
| Build image | `rust:1-trixie@sha256:e84068000361bf3d4a5ba2b7647f62893528b1eb9f847d7a23b493f5ce8ea254` | `docker buildx imagetools inspect rust:1-trixie` (linux/arm64 present). The registry API on 2026-11-28 gave the same digest for the tag `1-trixie`, and a linux/arm64 manifest | verified |
| Runtime image | `debian:trixie-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0` | `docker buildx imagetools inspect debian:trixie-slim` (linux/arm64 present). The registry API on 2026-11-28 gave the same digest for the tag `trixie-slim`, and a linux/arm64 manifest | verified |

The image pair is the pair of the `corten new` template (`crates/corten-cli/template/Dockerfile` at v0.3.0).

## Settings

| Setting | Value | Source | Verified |
|---|---|---|---|
| Server | `corten::serve`: hyper HTTP/1.1 on the tokio multi-thread runtime (`#[tokio::main]`). One process | https://github.com/corten-run/corten/blob/v0.3.0/docs/guide/app.md | verified |
| Proxy | none. The app answers HTTP/1.1 on port 8080. The deploy guide says that HTTP/2, HTTP/3, a shared cache, and usually TLS come from a proxy or a CDN, and that the proxy is a requirement only for live streams. The app has no live streams. ADR 0042, section 5 (rule 2) forbids a proxy for every framework | https://github.com/corten-run/corten/blob/v0.3.0/docs/guide/deploy.md (first paragraphs) and https://github.com/corten-run/corten/blob/v0.3.0/docs/guide/app.md (the introduction) | verified |
| `HOST` | `0.0.0.0` (the template image sets it, and the descriptor sets it too). The default is loopback only | `docs/guide/app.md`, table "Concern" | verified |
| `PORT` | `8080` | `docs/guide/app.md` | verified |
| `TOKIO_WORKER_THREADS` | `1` for one core, `2` for two cores, in the descriptor key `workers`. The app uses `#[tokio::main]` and never calls `worker_threads`, so the variable applies | https://docs.rs/tokio/1.54.1/tokio/runtime/struct.Builder.html#method.worker_threads (the variable is a source of the value, the default is `std::thread::available_parallelism`). The Corten guides do not name this variable (see correction 3) | verified (see "Worker threads" below) |
| Release profile | `lto = "thin"`, the other values at the Cargo defaults (`opt-level = 3`, 16 codegen units), as `corten new` writes. `cargo build --release --locked` | https://github.com/corten-run/corten/blob/v0.3.0/docs/guide/deploy.md, section "The release profile". The template manifest `crates/corten-cli/template/Cargo.toml.txt` has the same section. The Corten workspace uses `codegen-units = 1` for its own benchmarks, and the guide says the template value is the one that `corten new` writes | verified |
| Allocator | jemalloc (`libjemalloc2`) through `LD_PRELOAD`, `MALLOC_CONF=background_thread:true,tcache_max:524288`, as the template image does | https://github.com/corten-run/corten/blob/v0.3.0/crates/corten-cli/template/Dockerfile (the three lines `libjemalloc2`, `LD_PRELOAD`, `MALLOC_CONF` match) | verified |
| Pool library | sqlx `PgPool` (`PgPoolOptions`) | https://docs.rs/sqlx/0.9.1/sqlx/pool/struct.PoolOptions.html. The Corten guide names `PgPoolOptions` for a database app | verified |
| Pool size | `DATABASE_MAX_CONNS=10` (the sqlx default `max_connections` is 10). 40 at most (ADR 0042, section 10). The app refuses a value above 40 | https://docs.rs/sqlx-core/0.9.1/src/sqlx_core/pool/options.rs.html (`PoolOptions::new`: `max_connections: 10`). The docs page of the struct does not print the defaults. `open_pool` in `src/main.rs` refuses a value outside 1 to 40 | verified |
| Acquire timeout | 5 s. The sqlx default is 30 s. The Corten guide asks for a short wait, and issue #97 gives 5 s | https://github.com/corten-run/corten/blob/v0.3.0/docs/guide/app.md, section "Health" (the guide gives `acquire_timeout(Duration::from_secs(5))`). The sqlx default of 30 s is in `PoolOptions::new`, `acquire_timeout: Duration::from_secs(30)`. `open_pool` sets 5 s | verified |
| Other pool values | the sqlx defaults: `min_connections` 0, `idle_timeout` 10 min, `max_lifetime` 30 min, `test_before_acquire` true | https://docs.rs/sqlx-core/0.9.1/src/sqlx_core/pool/options.rs.html (`min_connections: 0`, `idle_timeout` 10 min, `max_lifetime` 30 min, `test_before_acquire: true`). The pool is lazy (`connect_lazy`), so connections open on demand up to the maximum | verified |
| Query protocol | sqlx default: named prepared statements, statement cache of 100 for each connection. The mapping says `prepared` | https://docs.rs/sqlx-postgres/0.9.1/src/sqlx_postgres/options/mod.rs.html (`statement_cache_capacity: 100`). The app calls `query_as` and `query` with no `persistent(false)`, so the statements are prepared | verified |
| Connection cap of the server | none (the Corten default). `App::max_connections` is not set | https://github.com/corten-run/corten/blob/v0.3.0/docs/guide/app.md, table row "Connections" (no limit on open connections unless `max_connections` is set). `src/main.rs` does not call it | verified |
| Dev mode | off. Corten turns on dev mode only when `CORTEN_DEV` is set (`corten dev` sets it). The image and the descriptor do not set it. The build is `--release` with no `PROFILE_FROM` (no profile-guided build, as the template default) | https://github.com/corten-run/corten/blob/v0.3.0/docs/guide/app.md (table row "Dev mode") and https://github.com/corten-run/corten/blob/v0.3.0/crates/corten-cli/template/Dockerfile (`ARG PROFILE_FROM=`, empty by default). Added by the third review | verified |
| Logging | the Corten subscriber at `INFO`: one line at start and errors. No access log (`access_log` is off by default) | https://github.com/corten-run/corten/blob/v0.3.0/docs/guide/app.md (table rows "Logs" and "Access logs", section "Access logs"), and `crates/corten/src/app.rs` (`access_log: false`). The feature `log` is a default feature, and `src/main.rs` sets no subscriber | verified |
| Session lifetime | 7 days, absolute (the spinup value). The cookie has `Max-Age=604800` | `kit/auth/auth.go` `DefaultLifetime = 7 * 24 * time.Hour` in the spinup repository. `src/main.rs` sets `SESSION_LIFETIME` to 7 days and `max_age` to 604800 | verified |
| Cookie | name `session`. `SetCookie` defaults: `HttpOnly; Secure; SameSite=Lax; Path=/`. The `Secure` flag stays. The benchmark tools send the cookie on HTTP | https://github.com/corten-run/corten/blob/v0.3.0/docs/guide/app.md, section "Who is asking", item 6 (`SetCookie` default `HttpOnly; Secure; SameSite=Lax; Path=/`). `src/main.rs` calls `SetCookie::new(COOKIE, &token).max_age(..)` only | verified |
| Host check | Corten answers `421` to a `Host` that is not `localhost`, an IP address, or a name in `HOSTS`. The harness does NOT use `127.0.0.1`. ADR 0042, sections 5 and 8.2 say that the load generator and the probe call the app by its network name, and the harness names the container `fwbench-app`. Thus the `Host` is `fwbench-app:8080`. The descriptor must set `HOSTS=fwbench-app` (correction 1) | https://github.com/corten-run/corten/blob/v0.3.0/docs/guide/app.md, section "Host names" | not verified: the rule is verified, but `fwbench.json` sets no `HOSTS`. The author's own test gave 421 for `Host: fwbench-app:8080` |
| Response encoding | the `compress` feature of the template is on. The load sends no `Accept-Encoding`, so the answers are identity. ADR 0042, section 10, item 3 says no response compression. The answers meet this rule, and the default stack keeps the `Vary` header and the encoding check | https://github.com/corten-run/corten/blob/v0.3.0/docs/guide/app.md (table row "Compression") and ADR 0042, sections 9 and 10 | verified |
| Response cache and query cache | none. The list route is `no_store`: this option only sends `Cache-Control: private, no-store`. It stores nothing. The app uses no `Public` answer, no `json::Raw`, and no cache of the session lookup. `Caller<T>` shares one lookup inside one request only | https://github.com/corten-run/corten/blob/v0.3.0/docs/guide/app.md (sections "Caching" and "Who is asking", item 1) and ADR 0042, section 10, item 7 | verified |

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

Review note: the std documentation of `available_parallelism` (https://doc.rust-lang.org/std/thread/fn.available_parallelism.html) names cgroup quotas in its list of limits, so the table agrees with the documented behavior. The reviewer did not repeat the count. The Corten guides give no rule for the core count, and they never name `TOKIO_WORKER_THREADS` (correction 3). The source of this row is the tokio documentation.

Third review note (2026-11-28):
- The author tested `--cpus`. The harness limits the cores with `--cpuset-cpus` (`scripts/perf/fw/harness/fwlib.py`, the `docker run` arguments). `available_parallelism` also reads the affinity mask, but the table does not show that case. The descriptor sets `TOKIO_WORKER_THREADS` for each core count, so the worker count does not depend on this.
- `TOKIO_WORKER_THREADS` sets only the worker threads. The blocking pool is separate. Its tokio default is 512 threads (`max_blocking_threads`, `tokio-1.54.1/src/runtime/builder.rs`). The argon2 hash runs on that pool. Thus in W3 run (b) up to 8 hashes run at the same time on 8 blocking threads, also at one core. Spinup limits concurrent hashes with an admission gate (`kit/auth/password.go`). The report must state this difference beside the W3 tables.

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
| Source | https://docs.rs/argon2/0.6.0 and the crate source (verified). In 0.6.0 the feature `parallel` is optional and not in `default`, and `Memory::for_each_segment` loops over the lanes one after the other without it. `Cargo.lock` has no `rayon`. The salt is 16 bytes (`RECOMMENDED_SALT_LEN` in `password-hash` 0.6.1). The spinup values are in `kit/auth/password.go` (`defaultParams`: 64 MiB, 3 passes, 4 lanes, 16-byte salt, 32-byte key) (verified) |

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
| Size | 111,019,322 bytes (111.0 MB). Most of it is `debian:trixie-slim` and jemalloc. The value is from the author. The reviewer did not run Docker and did not repeat it |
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

## Review corrections (2026-11-28)

1. Host check. The first version said that the harness uses `127.0.0.1`. This is wrong. ADR 0042, section 5 says that the load generator talks to the app by its network name, and section 11 (the start time probe) and the monitor help text show `http://fwbench-app:8080/healthz`. The `Host` header is then `fwbench-app:8080`, and Corten answers `421` (the author saw this too). The descriptor needs `"HOSTS": "fwbench-app"` in `env`. The Django descriptor solves the same problem with `ALLOWED_HOSTS`, but it uses `*`, not a name. `HOSTS=*` also works in Corten (`Policy::any_host()`). This is a code change. See the fairness list of the review. Third review: the conformance tool takes a `--base-url`, and its usage text gives `http://127.0.0.1:8080`. An IP address passes the host check, so the passing conformance run above does not prove that the app answers `fwbench-app`. After the change, run the conformance check again with the network name.
2. Proxy. The first version said that the deploy guide asks for a proxy only for live streams. The guide says more: HTTP/2, HTTP/3, a shared cache, and usually TLS come from a proxy or a CDN. The proxy is a requirement only for live streams. The row now says this. The no-proxy rule of ADR 0042 (section 5, rule 2) stays.
3. Worker threads. ADR 0042, section 19 names `docs/guide/deploy.md` as the source of the rule for corten. That page does not name `TOKIO_WORKER_THREADS` and gives no rule for the core count. The tokio documentation is the source. The ADR text needs a change of its source column.
4. Pool and statement rows. The docs page of `PoolOptions` does not print the defaults, except `test_before_acquire`. The rows now cite the source files of sqlx-core 0.9.1 and sqlx-postgres 0.9.1, which print the defaults.
5. Sources. Rows with a bare file path now have the full URL at the tag `v0.3.0`.
