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
| Server | Bandit (`Bandit.PhoenixAdapter`, the default of `phx.new` 1.8) | `config/config.exs` of the generated app, https://phoenix.hexdocs.pm/Phoenix.Endpoint.html (Bandit is the default of new apps), and `installer/lib/phx_new/generator.ex` of Phoenix 1.8.17 (`Keyword.get(opts, :adapter, "bandit")`). The page `deployment.html` does not name Bandit, so it is not the source | verified (2026-11-28) |
| Proxy | none. Bandit answers HTTP/1.1 on port 4000 | ADR 0042, section 5 | verified |
| Release | `mix release` with `MIX_ENV=prod`, started by `bin/server` (`PHX_SERVER=true`) | https://phoenix.hexdocs.pm/releases.html (the page names `bin/server` and `bin/migrate`, but it does not show `PHX_SERVER=true`) and `priv/templates/phx.gen.release/rel/server.sh.eex` of Phoenix 1.8.17 (`PHX_SERVER=true exec ./<app> start`). The release starts in the embedded mode, which loads all modules at boot | verified (2026-11-28) |
| Schedulers, 1 core | `ELIXIR_ERL_OPTIONS="+S 1:1 +A 8"`. The app printed `schedulers_online=1 schedulers=1 dirty_cpu_schedulers_online=1` in the check container | https://www.erlang.org/doc/apps/erts/erl_cmd.html (`+S Schedulers:SchedulerOnline`) and the `fwbench:` line of `.check/app.log` (`schedulers_online=1 schedulers=1`) | verified (2026-11-28, measured) |
| Schedulers, 2 cores | `ELIXIR_ERL_OPTIONS="+S 2:2 +A 8"`. The flag is documented, and `fwbench.json` sets it. The log file in the lane worktree has only the 1 core line, so the 2 core print (`schedulers_online=2 schedulers=2`) is not in a file that the reviewer could read | same | verified (the documentation and the descriptor). The print is not checked |
| Dirty CPU schedulers | not set. The documentation says that the default count of dirty CPU schedulers equals the count of normal schedulers, so `+S 2:2` should give 2. The 1 core log line shows `dirty_cpu_schedulers_online=1`, which agrees with both readings. The Argon2 NIF call runs on these schedulers, but the hash work runs in 4 threads that the C code starts (see the password hash section) | https://www.erlang.org/doc/apps/erts/erl_cmd.html (`+SDcpu`) and the `fwbench:` line | not verified for 2 cores. Correction: the earlier claim that the count follows the CPUs and not `+S` (1 dirty CPU scheduler with `+S 2:2` in a 1 CPU cpuset) contradicts the documentation, and no log shows it. Read `dirty_cpu_schedulers_online` from the 2 core run before the report states it |
| Dirty I/O schedulers | 10 (the default). `+S` does not change it | https://www.erlang.org/doc/apps/erts/erl_cmd.html (`+SDio`) and the `fwbench:` line (`dirty_io_schedulers=10`) | verified (2026-11-28, measured) |
| `+A 8` | 8 async threads. The documented default is 1, with the range 1 to 1024. The value 8 is the choice of ADR 0042, section 19. It is not an Erlang default and not Phoenix advice | ADR 0042, section 19, and https://www.erlang.org/doc/apps/erts/erl_cmd.html (`+A size`) | verified (the flag, the default, and the descriptor). The effect is not measured |
| Busy wait | the default: `+sbwt medium`, and `+sbwtdcpu short` and `+sbwtdio short`. The sweep has a point with `+sbwt none +sbwtdcpu none +sbwtdio none`. The page says that these flags can change without notice | https://www.erlang.org/doc/apps/erts/erl_cmd.html | verified (2026-11-28). The effect is for the sweep to measure |
| Allocator flags | the default. The app sets no allocator flag, and the default `vm.args` of `mix release` (`mix release.init` in Elixir 1.20.3) has no scheduler or allocator flag. The sweep has a point with `+MBas aobf +MHas aobf` (`B` is `binary_alloc`, `H` is `eheap_alloc`, and `aobf` is address order best fit) | https://www.erlang.org/doc/apps/erts/erts_alloc.html | verified (the flag syntax and the meaning). The page does not state the default strategy, and the effect is for the sweep to measure |
| Pool | `POOL_SIZE=10`, the generated default in `runtime.exs`. The sweep uses 5, 10, 20, and 40, so the cap of 40 in ADR 0042, section 10, item 5 holds. One VM, one pool (`pool_count` is not set), so the total is the pool size | `config/runtime.exs` of the app and `installer/lib/phx_new/generator.ex` of Phoenix 1.8.17 (`System.get_env("POOL_SIZE") \|\| "10"`) | verified (2026-11-28) |
| Pool queue | the DBConnection defaults: `queue_target` 50 ms and `queue_interval` 2,000 ms. The app does not set them. Correction: the earlier value of 1,000 ms for `queue_interval` was wrong | https://db-connection.hexdocs.pm/DBConnection.html (Queue config) and `lib/db_connection/connection_pool.ex` of DBConnection 2.10.3 (`@queue_interval 2000`) | verified (2026-11-28) |
| Query protocol | Postgrex named prepared statements (the extended protocol), the default `prepare: :named`. Ecto caches the prepared query on each connection. This is true for the headline Ecto row. The `NOTES_DATA_PATH=raw` row calls `Ecto.Adapters.SQL.query!/3`, which calls `Postgrex.query/4`. With no `:cache_statement` option, that call uses an unnamed statement (`%Query{name: ""}`), so the server parses the statement on each request | https://postgrex.hexdocs.pm/Postgrex.html and `lib/postgrex.ex` of Postgrex 0.23.0 (`binary_query/4`) | verified (2026-11-28) for the Ecto row. The raw row differs, see the fairness notes below |
| `DATABASE_URL` | the app removes the query string (`?sslmode=disable`). The connection has no TLS, as before | `config/runtime.exs` | verified |
| Session store | the Plug cookie store (`store: :cookie`, key `_bench_app_key`, signed, `same_site: "Lax"`), the `phx.new` default | `lib/bench_app_web/endpoint.ex` | verified |
| Session token | the cookie holds the token of `phx.gen.auth`. The token row is in `users_tokens` (context `session`) | `lib/bench_app/accounts/user_token.ex` | verified |
| Session lifetime | 1,209,600 s (14 days, `@session_validity_in_days`), absolute from the sign-in. The cookie has no `max-age` | `lib/bench_app/accounts/user_token.ex` and `priv/templates/phx.gen.auth/schema_token.ex.eex` of Phoenix 1.8.17 (`@session_validity_in_days 14`) | verified (2026-11-28). The saved SQL in `.check/conformance.json` has the 14 day filter |
| Token reissue | after 7 days (`@session_reissue_age_in_days`). A list request then inserts a new token. A seed younger than 7 days has no write | `lib/bench_app_web/user_auth.ex` and `priv/templates/phx.gen.auth/auth.ex.eex` of Phoenix 1.8.17 (`@session_reissue_age_in_days 7`) | verified (2026-11-28) |
| Remember-me cookie | not set. The JSON sign-in sends no `remember_me` | `lib/bench_app_web/user_auth.ex` | verified |
| `SECRET_KEY_BASE` | a fixed value in the descriptor, shared by the seed run and the measured run (ADR 0042, section 8.6, item 3) | https://phoenix.hexdocs.pm/deployment.html (it says to set `SECRET_KEY_BASE`) and `config/runtime.exs` | verified (2026-11-28) |
| `force_ssl` | removed from `config/prod.exs`. The benchmark uses plain HTTP. The generated `prod.exs` sets `force_ssl` with `exclude: hosts: ["localhost", "127.0.0.1"]`, which redirects other host names to HTTPS | ADR 0042, section 5, and `installer/templates/phx_single/config/prod.exs.eex` of Phoenix 1.8.17 | verified (2026-11-28) |
| CSRF | the `:api` pipeline has no `protect_from_forgery`, as generated. The browser routes keep it | `lib/bench_app_web/router.ex` | verified |
| Logging | `config :logger, level: :warning`. Phoenix logs requests at `:info`, so no request line is written. The generated `prod.exs` has `level: :info`. ADR 0042, section 10, item 3 allows the warn level | `config/prod.exs` and `installer/templates/phx_single/config/prod.exs.eex` of Phoenix 1.8.17 | verified (2026-11-28) |
| Response compression | Bandit compresses only when the request has `Accept-Encoding`. The benchmark sends none. The Bandit option `compress` is true by default, with the threshold of 300 bytes. Bandit adds `vary: accept-encoding` to every answer except 204 when `compress` is true | https://bandit.hexdocs.pm/Bandit.html (compression options) and `lib/bandit/compression.ex` of Bandit 1.15.0 (`maybe_add_vary_header/3`) | verified (2026-11-28). The header check in the container is not saved in a file |
| Response cache and query cache | none. The Ecto statement cache (the prepared statement on each connection) is a framework default and stays on | ADR 0042, section 10, item 7, and the check `no response cache` in `.check/conformance.json` | verified (2026-11-28) |
| `PHX_HOST` | `localhost`. It sets the URL that the app writes in links, not the hosts that it accepts | `config/runtime.exs` | verified |

The sweep points are in `fwbench.json` (`sweep`). Each core count has six points: the pool sizes 5, 10, 20, and 40, and two points with a pool of 10 and other VM flags (`+sbwt none` and the `aobf` allocator strategy). A VM flag point sets `ELIXIR_ERL_OPTIONS` in its knobs, which overrides the value of `workers`.

## Session and authentication

The app uses `mix phx.gen.auth Accounts User users --no-live --hashing-lib argon2`.

- Tables: `users`, `users_tokens`, and `notes`. The command `migrate` creates them. The mapping says `"schema": "framework"`.
- The migration `20261128210000_create_notes.exs` makes `notes` with `id bigint GENERATED BY DEFAULT AS IDENTITY`, the foreign key `user_id`, `timestamptz` columns, and the unique index `notes_user_id_id_idx` on `(user_id, id)`.
- A list request with a session runs two statements. The session check is the first: the select on `users_tokens` joined to `users` (`fetch_current_scope_for_user`). The notes query is the second statement. A request never writes while the token is younger than 7 days.
- A sign-in runs one user select, one hash check, and one token insert. The session is renewed (`configure_session(renew: true)`).
- The phx.gen.auth sign-up of 1.8 takes an email only and sends a magic link. The JSON sign-up adds the generated `password_changeset`, so the user has a password at once. The password sign-in does not need a confirmed email.
- Not done: the email confirmation and the magic link. The app has no mailer. Phoenix has no sign-in rate limit, so `seed_env` is empty.

## Password hash

| Item | Value |
|---|---|
| Library | `argon2_elixir` 4.1.3 (through `comeonin` 5.5.1), called by `BenchApp.Accounts.PasswordHash` |
| Backend | the reference Argon2 C code that `argon2_elixir` bundles, built as a NIF for linux/arm64. The NIF call runs on a dirty CPU scheduler. The hash work runs in threads that the C code starts (see the row `Threads`). No test measured the threads at run time |
| Parameters | argon2id (`argon2_type: 2`), `m_cost 16` (2^16 = 65,536 KiB), `t_cost 3`, `parallelism 4`. These are the library defaults. `config.exs` writes them |
| Format | `$argon2id$v=19$m=65536,t=3,p=4$<salt>$<key>`. We checked this string in the database of the check |
| Table 2 | `PASSWORD_HASHER=bcrypt` gives `bcrypt_elixir` 3.3.2 with the default `log_rounds` 12, the `phx.gen.auth` default on Unix. We checked the string `$2b$12$...` in the database of a test run |
| Threads | 4 threads for each hash and each verify (from the source, not measured). `c_src/argon2_nif.c` sets `context.threads = parallelism`. The Makefile builds `thread.c` with `-pthread` and does not define `ARGON2_NO_THREADS`, so `core.c` uses `fill_memory_blocks_mt`. A verify decodes `p=4` from the stored hash, and `encoding.c` sets `threads = lanes`. These threads are not BEAM scheduler threads. The cpuset still limits them (ADR 0042, section 5), so a 1 core run cannot use more than one core. At 2 cores, one hash can use both cores. ADR 0042, section 9.3, item 4 asks for a test that asserts the parallelism that the library really used. No such test is in the app. See the fairness notes below |
| Source | https://argon2-elixir.hexdocs.pm/Argon2.Stats.html (the defaults 3, 16, 4, and type 2 for Argon2id), https://argon2-elixir.hexdocs.pm/ and `lib/argon2/base.ex`, `Makefile`, and `c_src/argon2_nif.c` of argon2_elixir 4.1.3 (`hash_opts/1`, `-pthread`, `ERL_NIF_DIRTY_JOB_CPU_BOUND`). The bcrypt default `log_rounds` 12 and the prefix `$2b$` are on https://bcrypt-elixir.hexdocs.pm/Bcrypt.html. The `phx.gen.auth` default of `bcrypt` is on https://phoenix.hexdocs.pm/mix_phx_gen_auth.html. Checked on 2026-11-28 |

The app verifies a password only with the hasher of `PASSWORD_HASHER`. The seed and the measured run must use the same value.

## Middleware that the routes pass

The endpoint plugs of `phx.new` 1.8.17 with the flag `--no-dashboard`, in this order. Correction: a default `phx.new` 1.8.17 app has one more plug, `Phoenix.LiveDashboard.RequestLogger`, before `Plug.RequestId`. The app does not have it, because the scaffold used `--no-dashboard`. The endpoint also has `socket "/live"` (the LiveView socket of the generator). The app does not use it. The list below matches `installer/templates/phx_web/endpoint.ex.eex` of Phoenix 1.8.17 for the other plugs.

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

The counts of the two auth routes are from the generated source and are not measured. The conformance run measures statements only for W1 and W2. It also sends one W3 sign-in and checks the status, the `Set-Cookie` header, and the user id (the check `W3` in `.check/conformance.json`).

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

Check note (2026-11-28): the block below is now a copy of `.check/summary.txt` in the lane worktree `bench-phoenix`. The earlier block showed `transactions per request: 1.259` and `WAL bytes per request: 38.2`. No saved file has these numbers, so the block now shows the saved values 2.032 and 38.5. Two statements in autocommit mode give about 2 transactions for each request. The text about the second run (raw, bcrypt, `+S 2:2 +sbwt none`, pool 40) has no saved file, so it is not checked.

```
statements per request: 2.000 (limit 6), rows per request: 51.0, transactions per request: 2.032, WAL bytes per request: 38.5 (read only)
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
- The scaffold flags `--no-dashboard`, `--no-mailer`, `--no-gettext`, and `--no-assets`. The flag `--no-dashboard` removes the plug `Phoenix.LiveDashboard.RequestLogger` from the endpoint (see the middleware list).

## Verification (2026-11-28)

Each row of the tables above was compared with its source page and with the code of the app. The column `Verified` says what was checked. The versions in the first table agree with the Hex API, the Docker Hub tags, and `otp_versions.table` of Erlang/OTP (OTP 29.0.5 has `erts-17.0.5`). The image size (185,694,349 bytes) and the architecture agree with `.check/summary.txt`.

Corrections made in this check:
- `queue_interval` of DBConnection is 2,000 ms, not 1,000 ms.
- The claim that the dirty CPU scheduler count ignores `+S` is not supported. The Erlang documentation says that the default equals the normal scheduler count. The row is now `not verified` for 2 cores.
- The default dirty scheduler busy wait values are `short`, not `medium`.
- `+A 8` is the ADR value. The Erlang default is 1.
- The source of the server row is `Phoenix.Endpoint` and the generator. The page `deployment.html` does not name Bandit.
- The middleware list is the list of a `--no-dashboard` app. A default app has one more plug.
- The transaction and WAL numbers of the conformance block differ from the saved files of the lane.

Second check (2026-11-28). A second reviewer opened the sources of the rows that matter most for performance again. The sources were the Hex tarballs of DBConnection 2.10.3, Postgrex 0.23.0, Ecto SQL 3.14.0, argon2_elixir 4.1.3, Bandit 1.15.0, and phx_new 1.8.17, plus `erl_cmd.html` and the release script of Elixir 1.20. These rows agree with their sources: the pool and `queue_interval` 2,000 ms, the scheduler and dirty scheduler defaults, the busy wait defaults, `+A`, the Argon2 defaults, the query protocol of both rows, the compression, the log level, the embedded release mode (`RELEASE_MODE` defaults to `embedded`), and the session lifetime and reissue. The `.check` files are in the lane worktree `bench-phoenix`, not in this worktree. Corrections of the second check:
- The Argon2 C code starts 4 threads for each hash and each verify. The earlier text said "can". The cpuset limits these threads, so the earlier claim that a 1 core run can use more than one core was wrong.
- The conformance block now shows the saved values (2.032 transactions and 38.5 WAL bytes for each request).
- The conformance run also sends one W3 sign-in.
- `fwbench.json` (`hash.backend`) says that the hash runs on a dirty CPU scheduler. Only the NIF call does. This sheet does not change `fwbench.json`.

Fairness notes for the reviewer (ADR 0042, sections 9.3, 10, and 19). These need a decision, and the app is not changed here:
1. Hash threads (section 9.3, item 4). The Argon2 NIF starts 4 threads for each hash and each verify, outside the BEAM schedulers. The cpuset limits these threads, so a 1 core run cannot use more than one core. The scheduler counts in the `fwbench:` line do not show these threads. The app has no test that asserts the threads that the library really used. Correction: an earlier version of this note said that a 1 core run can use more CPU time than one core. The cpuset of section 5 prevents that.
2. The raw SQL row sends an unnamed statement. `Postgrex.query/4` with no `:cache_statement` parses the statement on each request. The headline Ecto row uses a named and cached statement. A raw row with `cache_statement: "..."` would match the idiomatic raw use. The report must label the protocol of this row.
3. The default stack (section 10, item 3). The plug `Phoenix.LiveDashboard.RequestLogger` is missing from the endpoint. The cost is small, but a default `phx.new` app has the plug.
4. `GET /healthz` passes no pipeline, so it skips `fetch_session`, `put_secure_browser_headers`, and `protect_from_forgery`. This is the usual Phoenix way for a plain route. The report must say that W1 skips the `:browser` pipeline.
5. `+A 8` and `+S N:N` come from ADR section 19. The Phoenix guides do not give them. The report must say that they are benchmark settings.
6. The Phoenix `:api` pipeline has no CSRF protection. The browser routes keep it. If W4 is built, check section 9.4, item 3 against this.
7. The telemetry poller (`BenchAppWeb.Telemetry`, every 10 s) and `Plug.Telemetry` stay on as in a default app. Section 10, item 3 says "no telemetry", so the report must say that these are the framework defaults and that no reporter is attached.
