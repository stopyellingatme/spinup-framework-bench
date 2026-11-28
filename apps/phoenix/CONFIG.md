# Configuration sheet: phoenix (Phoenix 1.8.17 with Bandit)

Label: none. Tier 1, headline data path: Ecto.

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| Phoenix and phx_new | 1.8.17 (published 2026-11-20) | https://hex.pm/api/packages/phoenix and https://hex.pm/api/packages/phx_new | verified |
| Bandit | 1.15.0 (published 2026-11-17), with Thousand Island 1.6.0 | https://hex.pm/api/packages/bandit | verified |
| Ecto SQL and Ecto | 3.14.0 and 3.14.3 | https://hex.pm/api/packages/ecto_sql | verified |
| Postgrex | 0.23.0 (published 2026-11-22), DBConnection 2.10.3 | https://hex.pm/api/packages/postgrex | verified |
| Plug | 1.20.4 | https://hex.pm/api/packages/plug | verified |
| Jason | 1.4.5 | https://hex.pm/api/packages/jason | verified |
| argon2_elixir | 4.1.3. The generator writes `~> 4.0`. Version 5.0.0 came out on 2026-11-23, but the generated range does not allow it | https://hex.pm/api/packages/argon2_elixir and `deps/phoenix/lib/mix/tasks/phx.gen.auth/hashing_library.ex` | verified |
| bcrypt_elixir | 3.3.2. The generator writes `~> 3.0` for bcrypt. Version 4.0.0 came out on 2026-11-23 | https://hex.pm/api/packages/bcrypt_elixir | verified |
| Elixir | 1.20.3 | the builder image tag | verified |
| Erlang/OTP | 29.0.5 (ERTS 17.0.5, the path `/app/erts-17.0.5`) | the builder image tag and the release in the image | verified |
| Builder image | `hexpm/elixir:1.20.3-erlang-29.0.5-debian-trixie-20260824-slim@sha256:411f552514a15e96b37b3642b276da0ce1c69b5aecad216cceead46467ff2a72` (the index, linux/arm64 present) | `docker buildx imagetools inspect` and https://hub.docker.com/v2/repositories/hexpm/elixir/tags?name=1.20.3-erlang-29 | verified |
| Runner image | `debian:trixie-20260824-slim@sha256:d7e12182ce18b85b93007c1dedf31f2d29e01ccf3182cc4017c709b6259bc132`. This is the dated `trixie-slim` tag that `phx.gen.release --docker` writes, so the builder and the runner have the same Debian | `docker buildx imagetools inspect` and https://phoenix.hexdocs.pm/releases.html | verified |

The other packages are in `mix.lock` with their checksums.

## Settings

| Setting | Value | Source | Verified |
|---|---|---|---|
| Server | Bandit (`Bandit.PhoenixAdapter`, the default of `phx.new` 1.8) | `config/config.exs` of the generated app and https://phoenix.hexdocs.pm/deployment.html | verified |
| Proxy | none. Bandit answers HTTP/1.1 on port 4000 | ADR 0042, section 5 | verified |
| Release | `mix release` with `MIX_ENV=prod`, started by `bin/server` (`PHX_SERVER=true`) | https://phoenix.hexdocs.pm/releases.html | verified |
| Schedulers, 1 core | `ELIXIR_ERL_OPTIONS="+S 1:1 +A 8"`. The app printed `schedulers_online=1 schedulers=1 dirty_cpu_schedulers_online=1` in the check container | https://www.erlang.org/doc/apps/erts/erl_cmd.html and the `fwbench:` line of `.check/app.log` | verified (measured) |
| Schedulers, 2 cores | `ELIXIR_ERL_OPTIONS="+S 2:2 +A 8"`. A test run printed `schedulers_online=2 schedulers=2` | same | verified (measured) |
| Dirty CPU schedulers | not set. The count follows the CPUs that the VM sees, not `+S`. With one CPU in the cpuset and `+S 2:2`, the VM had 1 dirty CPU scheduler. The Argon2 hash runs there | the `fwbench:` line | verified (measured) |
| Dirty I/O schedulers | 10 (the default) | the `fwbench:` line | verified (measured) |
| `+A 8` | 8 async threads | ADR 0042, section 19, and https://www.erlang.org/doc/apps/erts/erl_cmd.html | not verified (we did not measure an effect) |
| Busy wait | the default (`+sbwt medium`). The sweep has a point with `+sbwt none +sbwtdcpu none +sbwtdio none` | https://www.erlang.org/doc/apps/erts/erl_cmd.html | not verified (the effect is for the sweep to measure) |
| Allocator flags | the default. The sweep has a point with `+MBas aobf +MHas aobf` | https://www.erlang.org/doc/apps/erts/erts_alloc.html | not verified (the effect is for the sweep to measure) |
| Pool | `POOL_SIZE=10`, the generated default in `runtime.exs`. The sweep uses 5, 10, 20, and 40. One VM, one pool, so the total is the pool size | `config/runtime.exs` of the generated app | verified |
| Pool queue | the DBConnection defaults (`queue_target` 50 ms, `queue_interval` 1,000 ms) | https://hexdocs.pm/db_connection/DBConnection.html#start_link/2 | not verified (the page was not fetched) |
| Query protocol | Postgrex named prepared statements (the extended protocol). Ecto caches the prepared query on each connection | https://hexdocs.pm/postgrex/Postgrex.html | not verified (the page was not fetched. The `$1` parameters in `pg_stat_statements` agree) |
| `DATABASE_URL` | the app removes the query string (`?sslmode=disable`). The connection has no TLS, as before | `config/runtime.exs` | verified |
| Session store | the Plug cookie store (`store: :cookie`, key `_bench_app_key`, signed, `same_site: "Lax"`), the `phx.new` default | `lib/bench_app_web/endpoint.ex` | verified |
| Session token | the cookie holds the token of `phx.gen.auth`. The token row is in `users_tokens` (context `session`) | `lib/bench_app/accounts/user_token.ex` | verified |
| Session lifetime | 1,209,600 s (14 days, `@session_validity_in_days`), absolute from the sign-in. The cookie has no `max-age` | `lib/bench_app/accounts/user_token.ex` | verified |
| Token reissue | after 7 days (`@session_reissue_age_in_days`). A list request then inserts a new token. A seed younger than 7 days has no write | `lib/bench_app_web/user_auth.ex` | verified |
| Remember-me cookie | not set. The JSON sign-in sends no `remember_me` | `lib/bench_app_web/user_auth.ex` | verified |
| `SECRET_KEY_BASE` | a fixed value in the descriptor, shared by the seed run and the measured run (ADR 0042, section 8.6, item 3) | https://phoenix.hexdocs.pm/deployment.html | verified |
| `force_ssl` | removed from `config/prod.exs`. The benchmark uses plain HTTP | ADR 0042, section 5 | verified |
| CSRF | the `:api` pipeline has no `protect_from_forgery`, as generated. The browser routes keep it | `lib/bench_app_web/router.ex` | verified |
| Logging | `config :logger, level: :warning`. Phoenix logs requests at `:info`, so no request line is written | `config/prod.exs` | verified |
| Response compression | Bandit compresses only when the request has `Accept-Encoding`. The benchmark sends none. The answers carry `vary: accept-encoding` | the headers of `GET /healthz` in the check container | verified (measured) |
| Response cache and query cache | none | ADR 0042, section 10, item 7 | verified |
| `PHX_HOST` | `localhost`. It sets the URL that the app writes in links, not the hosts that it accepts | `config/runtime.exs` | verified |

The sweep points are in `fwbench.json` (`sweep`). Each core count has six points: the pool sizes 5, 10, 20, and 40, and two points with a pool of 10 and other VM flags (`+sbwt none` and the `aobf` allocator strategy). A VM flag point sets `ELIXIR_ERL_OPTIONS` in its knobs, which overrides the value of `workers`.

## Session and authentication

The app uses `mix phx.gen.auth Accounts User users --no-live --hashing-lib argon2`.

- Tables: `users`, `users_tokens`, and `notes`. The command `migrate` creates them. The mapping says `"schema": "framework"`.
- The migration `20261128210000_create_notes.exs` makes `notes` with `id bigint GENERATED BY DEFAULT AS IDENTITY`, the foreign key `user_id`, `timestamptz` columns, and the unique index `notes_user_id_id_idx` on `(user_id, id)`.
- A list request with a session runs one query: the select on `users_tokens` joined to `users` (`fetch_current_scope_for_user`). The notes query is the second statement. A request never writes while the token is younger than 7 days.
- A sign-in runs one user select, one hash check, and one token insert. The session is renewed (`configure_session(renew: true)`).
- The phx.gen.auth sign-up of 1.8 takes an email only and sends a magic link. The JSON sign-up adds the generated `password_changeset`, so the user has a password at once. The password sign-in does not need a confirmed email.
- Not done: the email confirmation and the magic link. The app has no mailer. Phoenix has no sign-in rate limit, so `seed_env` is empty.

## Password hash

| Item | Value |
|---|---|
| Library | `argon2_elixir` 4.1.3 (through `comeonin` 5.5.1), called by `BenchApp.Accounts.PasswordHash` |
| Backend | the reference Argon2 C code that `argon2_elixir` bundles, built as a NIF for linux/arm64. It runs on a dirty CPU scheduler. We did not measure the threads that it used |
| Parameters | argon2id (`argon2_type: 2`), `m_cost 16` (2^16 = 65,536 KiB), `t_cost 3`, `parallelism 4`. These are the library defaults. `config.exs` writes them |
| Format | `$argon2id$v=19$m=65536,t=3,p=4$<salt>$<key>`. We checked this string in the database of the check |
| Table 2 | `PASSWORD_HASHER=bcrypt` gives `bcrypt_elixir` 3.3.2 with the default `log_rounds` 12, the `phx.gen.auth` default on Unix. We checked the string `$2b$12$...` in the database of a test run |
| Source | https://hexdocs.pm/argon2_elixir/Argon2.Stats.html and `deps/argon2_elixir/lib/argon2/base.ex` (`hash_opts/1`, verified) |

The app verifies a password only with the hasher of `PASSWORD_HASHER`. The seed and the measured run must use the same value.

## Middleware that the routes pass

The endpoint plugs of `phx.new` 1.8.17, in this order. No plug is added or removed.

1. `Plug.Static` (`only: BenchAppWeb.static_paths()`)
2. `Plug.RequestId`
3. `Plug.Telemetry`
4. `Plug.Parsers` (urlencoded, multipart, json)
5. `Plug.MethodOverride`
6. `Plug.Head`
7. `Plug.Session` (the cookie store)
8. `BenchAppWeb.Router`

`GET /healthz` passes the endpoint plugs and the router only. The API routes also pass `accepts ["json"]`, `fetch_session`, and `fetch_current_scope_for_user`. The list route also passes `require_authenticated_api_user`.

## Routes

| Route | Statements | Note |
|---|---|---|
| `GET /healthz` | 0 | The body is `ok` (2 bytes). No `Set-Cookie` |
| `POST /api/auth/register` | 2 (the uniqueness check of the email, one insert) | answers 201 with `{"user": {"id", "email"}}` |
| `POST /api/auth/login` | 2 (the user select, the token insert) | answers 200 with `Set-Cookie` and `{"user": {"id", "email"}}` |
| `GET /api/notes?limit=50` | 2 | 401 with no valid session. `limit` defaults to 50 (1 to 100) |

The counts of the two auth routes are from the generated source and are not measured. The conformance run measures only W1 and W2.

## Image

| Item | Value |
|---|---|
| Tag | `fwbench-app-phoenix:1` |
| Architecture | linux/arm64 |
| Size | 185,694,349 bytes (186 MB) |
| User | `nobody` |
| Binary | `/app/erts-17.0.5/bin/beam.smp` |
| Build | `mix deps.get --only prod --check-locked`, `mix deps.compile`, `mix compile`, `mix release`. The C compiler is in the builder stage only |

## Conformance (appcheck, slot 2, one core settings, 2026-11-28)

```
statements per request: 2.000 (limit 6), rows per request: 51.0, transactions per request: 1.259, WAL bytes per request: 38.2 (read only)
conformance passed
statements per request: 2.0 label: read only protocol: prepared
PASS: conformance of phoenix
```

| Request | Statements |
|---|---|
| W1 `GET /healthz` | 0 |
| W2 `GET /api/notes?limit=50` | 2: the select on `users_tokens` joined to `users`, and the select on `notes` |

The plan of the list query is a `Limit` over an `Index Scan using notes_user_id_id_idx`. The label is `read only`.

A second run with `NOTES_DATA_PATH=raw`, `PASSWORD_HASHER=bcrypt`, `+S 2:2 +sbwt none`, and `POOL_SIZE=40` also passed with 2 statements for each request.

## What differs from a default app

- No `force_ssl`, the log level `:warning`, and the query string removed from `DATABASE_URL`.
- The JSON sign-up, sign-in, and list routes, with a 401 plug for the API.
- The `PasswordHash` module for the Table 2 switch, and the Argon2 parameters written in `config.exs`.
- A `UserNotifier` that sends nothing, because the app has no mailer.
- The `NOTES_DATA_PATH=raw` switch, and the `fwbench:` line with the scheduler counts at start.
