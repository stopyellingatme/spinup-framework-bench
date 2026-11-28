# Configuration sheet: adonis (AdonisJS 7.7.1 on Node 24.22.3)

Label: `writes on each request` (from the conformance run). Tier 2, headline data path: Lucid ORM. The 2 core row has the label `custom topology`.

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

Review of 2026-11-28 (source check): a reviewer compared each row with the official page, the npm package source, and the app code. The reviewer ran no Docker command. The image rows and the conformance numbers are not run again. The review made these corrections:
- The session data in the database store is plain JSON. It is not signed. The sheet said "signed". The cookie that holds the session id is signed (row "Session data").
- Two source URLs were dead or did not cover the claim. The row "Auth guard" and the row "Database" now have the right pages.
- The row "Query protocol" now has a source: the code of node-postgres 8.23.1 and knex 3.3.0.
- The review lists three fairness issues in the review result. The first one is the `/healthz` route (see "Middleware that the routes pass").

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| @adonisjs/core | 7.7.1 (GitHub release and npm, 2026-11-27) | https://github.com/adonisjs/core/releases/tag/v7.7.1 and https://registry.npmjs.org/@adonisjs/core | verified |
| create-adonisjs | 3.4.1 (npm, 2026-11-27). It downloaded the `api` kit of `adonisjs/starter-kits` at commit `093107baec2c437abcf080968d2476ee6e470d48` (2026-11-27) | https://registry.npmjs.org/create-adonisjs and https://github.com/adonisjs/starter-kits/tree/main/api | verified |
| @adonisjs/lucid | 22.5.1 (npm, 2026-11-27) | https://registry.npmjs.org/@adonisjs/lucid | verified |
| @adonisjs/session | 8.4.0 (npm, 2026-11-19) | https://registry.npmjs.org/@adonisjs/session | verified |
| @adonisjs/auth | 10.1.1 (npm, 2026-11-19) | https://registry.npmjs.org/@adonisjs/auth | verified |
| @adonisjs/http-server | 9.4.0 | `package-lock.json` | verified |
| @adonisjs/hash | 10.1.1 | `package-lock.json` | verified |
| @adonisjs/shield, @adonisjs/cors, @adonisjs/bodyparser | 9.0.1, 3.0.1, 11.1.0 | `package-lock.json` | verified |
| knex, tarn | 3.3.0, 3.1.2 | `package-lock.json` | verified |
| pg (node-postgres) | 8.23.1 (npm latest, 2026-09-30) | https://registry.npmjs.org/pg | verified |
| argon2 (npm) | 0.45.2 (npm latest, 2026-11-03). The package has a prebuilt `linux-arm64` binary | https://registry.npmjs.org/argon2 | verified |
| luxon | 3.7.2 | `package-lock.json` | verified |
| Node | 24.22.3, npm 11.19.1, libuv 1.52.1 (`node -v` in the image). AdonisJS 7 needs Node 24 or newer. The docs page says "Node.js >= 24.x" and the `engines` field of `@adonisjs/core` 7.7.1 says `>=24.0.0`. The tag `24.22.3-slim` has the digest of the base image. The npm and libuv versions come from the image run and the review did not check them again | https://docs.adonisjs.com/guides/getting-started/installation | verified |
| Base image | `node:24-slim@sha256:873f586f3794f52281bd039bf02c048a0be08fde619338f9941bad1eb6b34530` (the image index, Debian 12.15, linux/arm64 present). The tags `24-slim`, `24.22.3-slim`, and `24.22.3-bookworm-slim` have this digest, so the Debian release is bookworm (12). The review checked the digest again on 2026-11-28 and it is unchanged | https://hub.docker.com/v2/repositories/library/node/tags/24-slim | verified |

## Settings

| Setting | Value | Source | Verified |
|---|---|---|---|
| Server | `node bin/server.js` of the `node ace build` output, through `bin/cluster.js` (see Process model). The Node `http` server of `@adonisjs/http-server`. The deployment page says to build, run `npm ci --omit=dev` in `build`, and start with `node bin/server.js`. The Dockerfile follows this. The only change is `bin/cluster.js`, which imports `bin/server.js` | https://docs.adonisjs.com/guides/getting-started/deployment | verified |
| Proxy | none. Node answers HTTP/1.1 on port 3333 | ADR 0042, section 5 | verified |
| Process model, 1 core | `WEB_CONCURRENCY=1`: `bin/cluster.js` only imports `bin/server.js`. One Node process | https://docs.adonisjs.com/guides/getting-started/deployment (one process) and ADR 0042, section 19. The deployment page does not mention clustering, PM2, or many processes. A web search found no AdonisJS cluster guide. This closes the "to verify" mark of issue #93 | verified |
| Process model, 2 cores | `WEB_CONCURRENCY=2`: the primary forks 2 workers with `node:cluster` and `cluster.schedulingPolicy = cluster.SCHED_NONE`. The workers share the listen socket and the kernel gives each connection to one worker. This is a custom topology. AdonisJS documents no cluster recipe. The Node page says `SCHED_NONE` leaves the distribution to the operating system, and `SCHED_RR` is the default on every system except Windows. The code of `bin/cluster.ts` sets `SCHED_NONE` before the first fork and never reads the CPU count. The split of 58 and 42 percent comes from the author test of the image. The review did not run it. A split that is not equal may leave one core with less work, so the sweep and the report must show the CPU use of each worker | https://nodejs.org/api/cluster.html and ADR 0042, section 19 | verified (the test of the split is not run again) |
| `keepAliveTimeout` | the Node default, 5 s (the answer has `Keep-Alive: timeout=5`). The guide sets 55 s only behind a proxy. The code of `@adonisjs/http-server` 9.4.0 uses `config.keepAliveTimeout ?? server.keepAliveTimeout`, and `config/app.ts` sets no value | https://docs.adonisjs.com/guides/getting-started/deployment | verified |
| `NODE_ENV` | `production` | https://docs.adonisjs.com/guides/getting-started/deployment | verified |
| `LOG_LEVEL` | `warn`. AdonisJS writes no access log. The logger page describes a logger for each request with the request id, and it does not describe an automatic access log. The code of `@adonisjs/http-server` 9.4.0 and `@adonisjs/core` 7.7.1 has no request log call. The conformance run wrote no log line. The file `config/logger.ts` is identical to the kit file | https://docs.adonisjs.com/guides/digging-deeper/logger | verified |
| `TZ` | `UTC` (the `.env.example` of the kit has the same value) | https://github.com/adonisjs/starter-kits/blob/093107baec2c437abcf080968d2476ee6e470d48/api/.env.example | verified |
| `APP_KEY` | a fixed value in the descriptor, shared by the seed run and the measured run. It signs the session cookie. It does not sign the session data in the database (see "Session data"). The docs say `APP_KEY` is for encrypting cookies and signing sessions | https://docs.adonisjs.com/guides/getting-started/environment-variables and ADR 0042, section 8.6, item 3 | verified |
| `APP_URL`, `HOST`, `PORT` | `http://127.0.0.1:{port}`, `0.0.0.0`, `3333` | `start/env.ts` and `.env.example` of the kit (the example has `HOST=localhost`, so the descriptor sets `HOST` on purpose) | verified |
| Database | `DATABASE_URL` as the `connectionString` of the `pg` client. The kit default is SQLite, so the app has the PostgreSQL connection of `config/database.ts`. The Lucid page says `connectionString` inside `connection` is parsed and merged with the other fields. The installation page says the API kit uses SQLite | https://lucid.adonisjs.com/docs/configuration | verified |
| Pool | knex and tarn defaults: `min` 2, `max` 10 (`poolDefaults()` in `knex/lib/client.js`). `DB_POOL_MAX` sets `max`. The default knob is `DB_POOL_MAX=10`, the same as the default. Each process has its own pool. The knex page and the Lucid configuration page both give `min: 2, max: 10`. The code of `config/database.ts` sets only `pool.max` and keeps `min` 2. The second review checked the code: `poolDefaults()` in knex 3.3.0 returns `{ min: 2, max: 10, propagateCreateError: true }`, and Lucid 22.5.1 (`build/src/connection/index.js`) only merges the `pool` object of the config and adds no default | https://knexjs.org/guide/#pool and https://lucid.adonisjs.com/docs/configuration | verified |
| Connections | 10 for one process. With 2 workers the total is 2 times `DB_POOL_MAX` (cap 40). The largest sweep point is 40 connections (`p40` and `c2-p20`) | ADR 0042, section 10, item 5 | verified |
| int8 parser | `pg.types.setTypeParser(INT8, parseInt)`. node-postgres returns `bigint` as a string, and the W2 contract needs an integer `id`. The `pg-types` README gives this exact recipe for `int8`. The `pg.types.builtins.INT8` name exists in `pg-types` 2.2.0, which `pg` 8.23.1 uses | https://github.com/brianc/node-pg-types (README) and https://node-postgres.com/features/types (a type without a parser becomes a string) | verified |
| Query protocol | node-postgres sends a query with parameters through the extended protocol with an unnamed statement (parse, bind, execute each time). The mapping says `prepared`. The docs page does not state this. The code of `pg` 8.23.1 shows it: `requiresPreparation()` is true when `values` has items, and `prepare()` calls `connection.parse` with `name` empty. The `_query` function of knex 3.3.0 passes only `text` and `values`, so no query has a name. There is no packet capture | https://github.com/brianc/node-postgres/blob/master/packages/pg/lib/query.js (`pg` 8.23.1) | verified (from the driver source) |
| `UV_THREADPOOL_SIZE` | `4` (the Node default). The Node page says "greater than 4 (its current default value)". The scrypt hash runs on this pool. The argon2 hash starts on this pool, but it does not stay on it (second review). The `argon2` 0.45.2 binding (`argon2.cpp`, `HashWorker`, an `AsyncWorker`) sets `ctx.threads = parallelism`. The build (`binding.gyp`) does not define `ARGON2_NO_THREADS`. So `argon2/src/core.c` starts 4 extra OS threads (`argon2_thread_create`) for each hash with `p=4`. The pool size limits the number of argon2 hashes at the same time. It does not limit the threads that do the hash work. The sweep point `UV_THREADPOOL_SIZE=2` therefore allows up to 8 hash threads, not 2. W2 does not use the pool | https://nodejs.org/api/cli.html#uv_threadpool_sizesize and the `argon2` 0.45.2 package (`argon2.cpp`, `binding.gyp`, `argon2/src/core.c`) | verified (corrected in the second review) |
| Node heap | the Node default. The sweep has one point with `NODE_OPTIONS=--max-old-space-size=512`. The Node page gives no default value, so the sheet states none. The Dockerfile sets no heap flag | https://nodejs.org/api/cli.html#--max-old-space-sizesize-in-mib | verified |
| Session store | `SESSION_DRIVER=database` (`stores.database()` of the kit config), table `sessions` from `node ace make:session-table` | https://docs.adonisjs.com/guides/basics/session | verified |
| Session age | `7d` (604,800 s). The kit default is `2h` (checked in the kit at the commit of the sheet). The docs say the age is the time of inactivity before the session expires. Each request that does not change the session runs `touch`, which moves `expires_at` (see "Session write") | https://docs.adonisjs.com/guides/basics/session | verified |
| Session write | the store reads the row on each request and runs one `update "sessions" set "expires_at"` at the end of a request that did not change the session. This is the default and has no setting. In `commit`, an empty session is destroyed, a changed session is written, and an unchanged session with data runs `touch`. The docs page does not describe `touch`, so the source of `@adonisjs/session` 8.4.0 is the evidence | `@adonisjs/session` 8.4.0, `build/session-*.js` (`commit`) and `build/database-*.js` (`touch`) | verified (from the package source) |
| Session garbage collection | `gcProbability` 2 (the default, 2 percent of the writes). The docs say "Defaults to 2". The code runs it only inside `write`, not inside `touch`, so W2 has no delete | https://docs.adonisjs.com/guides/basics/session and `build/database-*.js` | verified |
| Session data | plain JSON in the `data` column, not signed and not encrypted (`encrypt` is off by default, and the docs say so). `MessageBuilder.build` only adds the session id as the `purpose` and does not sign the text. The earlier text of this sheet said "signed". That was wrong. Only the cookie that holds the session id is signed | https://docs.adonisjs.com/guides/basics/session and `build/database-*.js` (`#serializeSessionData`) with `@poppinss/utils` `MessageBuilder` | verified (corrected) |
| Cookie | `adonis-session`, signed with `APP_KEY`, `Max-Age=604800`, `Path=/`, `HttpOnly`, `Secure` (the kit sets `secure: app.inProduction`), `SameSite=Lax`. Every answer that passes the session middleware sets the cookie again (`refreshCookie` default). The docs say the default is `true`. The code of `commit` sends the cookie when `refreshCookie` is not `false`. The `maxAge` is the parsed `age` when `clearWithBrowser` is false. The docs say the cookies are signed by default and that `APP_KEY` signs sessions | https://docs.adonisjs.com/guides/basics/session, https://docs.adonisjs.com/guides/basics/cookies, and https://docs.adonisjs.com/guides/getting-started/environment-variables | verified |
| Auth guard | `web`, the session guard of the kit, now the default guard. The kit default was `api` (access tokens). `useRememberMeTokens: false` (the kit value). The docs example has `default: 'web'` and `useRememberMeTokens: false`. The old URL `/guides/authentication/session-guard` returns the docs home page | https://docs.adonisjs.com/guides/auth/session-guard | verified |
| Shield | the kit values: CSRF off, CSP off, `X-Frame-Options: DENY`, HSTS 180 days, `nosniff`. The file is identical to `config/shield.ts` of the kit at the commit `093107b` | `config/shield.ts` and https://github.com/adonisjs/starter-kits/blob/093107baec2c437abcf080968d2476ee6e470d48/api/config/shield.ts | verified |
| `generateRequestId` | `true` (the kit value). Each answer has `x-request-id` | `config/app.ts` and the kit `config/app.ts` at the same commit | verified |
| Response compression | none. The app adds no compression middleware, and the kernel lists none. The review found no official page about a compression middleware, so this row follows the ADR rule | ADR 0042, section 10, item 3 | verified (the app code and the ADR rule. No docs page) |
| Response cache and query cache | none | ADR 0042, section 10, item 7 | verified |

The sweep points are in `fwbench.json` (`sweep`). One core: pool 10, 5, 20, and 40, pool 10 with a heap of 512 MiB, and pool 10 with `UV_THREADPOOL_SIZE=2`. Two cores: 2 workers with pool 10, 5, and 20, 2 workers with a heap of 512 MiB, 2 workers with `UV_THREADPOOL_SIZE=2`, and one process with pool 10 (the documented default topology). A point sets `WEB_CONCURRENCY` in its knobs, which overrides the value of `workers`. The connections of a point are the worker count times the pool size.

## Session and authentication

The `api` kit has the session guard `web`, the session middleware, and the database store in its config. Its own sign-up and sign-in routes (`/api/v1/auth/*`) use the access token guard. The app adds one controller, `app/controllers/session_controller.ts`, for the session routes.

- Tables: `users` and `auth_access_tokens` (the kit migrations), `sessions` (`node ace make:session-table`), and `notes`. The command `migrate` (`node ace migration:run --force`) creates them. The mapping says `"schema": "framework"`.
- The migration `database/migrations/1795900411132_create_notes_table.ts` makes `notes` with `bigint generated always as identity`, the foreign key `user_id`, `timestamptz` columns, and the unique index `notes_user_id_id_idx` on `(user_id, id)`.
- `database/schema.ts` comes from the schema generation of Lucid (`migration:run` in development mode against PostgreSQL 18.6). The model `app/models/note.ts` extends `NoteSchema`.
- Sign-up: `User.create({ email, password })`. The `withAuthFinder` mixin hashes the password. The validator `app/validators/bench.ts` has the email and password rules of the kit, without the full name and the password confirmation.
- Sign-in: `User.verifyCredentials(email, password)`, then `auth.use('web').login(user)`. The login makes a new session id.
- A list request runs one select on `sessions` (session middleware), one select on `users` (`silent_auth` and `auth` share one check), the list select on `notes`, and one update on `sessions` (`touch`).
- Not done: a rate limit (the kit has none), a sign-out route, and the email check.

## Password hash

| Item | Value |
|---|---|
| Library | the `argon2` driver of `@adonisjs/hash` 10.1.1 on the npm package `argon2` 0.45.2 |
| Backend | the reference C implementation (phc-winner-argon2) in the prebuilt `linux-arm64` glibc binary of the package. On arm64 the build uses `argon2/src/ref.c` (portable C). The `opt.c` file with SSE is for x86 only (`binding.gyp`). A hash starts as a job on the libuv thread pool. That job then starts `p` (4) OS threads, one for each lane, because the binding sets `threads = parallelism`. So the parallelism that the library really uses is 4 (ADR section 9.3, item 4) |
| Parameters | argon2id, `m=65536` KiB, `t=3`, `p=4`, salt 16 bytes, hash 32 bytes (`HASH_DRIVER=argon`). These are also the defaults of the AdonisJS argon2 driver |
| Format | `$argon2id$v=19$m=65536,t=3,p=4$<salt>$<hash>`. We checked this string in the database after a sign-up in the image |
| Table 2 | `HASH_DRIVER=scrypt` gives the kit default: scrypt with `cost` 16384, `blockSize` 8, `parallelization` 1, `maxMemory` 32 MiB |
| Source | https://docs.adonisjs.com/guides/security/hashing (verified) |

The kit default is scrypt. The seed and the measured run must use the same driver. `verifyCredentials` with a hash of the other driver fails.

## Middleware that the routes pass

The default stacks of the `api` kit. The app adds one server middleware for `/healthz` and removes nothing.

Server (every request, `/healthz` too): `force_json_response`, `container_bindings`, `@adonisjs/cors` (the kit config), `healthz` (added).

Router (every route): `@adonisjs/core/bodyparser_middleware`, `@adonisjs/session/session_middleware`, `@adonisjs/shield/shield_middleware`, `@adonisjs/auth/initialize_auth_middleware`, `silent_auth`. The list route adds the named middleware `auth`.

`/healthz` is answered by the server middleware `app/middleware/healthz_middleware.ts`. The router middleware runs on every route, and the database session store runs one select on each request, also with no cookie. It also sets a `Set-Cookie` header on each answer. A route in the router cannot have 0 statements and no cookie. So the health answer comes before the router middleware. The kit has no health route. Its `/` route answers `{"hello":"world"}` through the router stack.

## Routes

| Route | Statements | Note |
|---|---|---|
| `GET /healthz` | 0 | The body is `ok` (`text/plain`). No `Set-Cookie` |
| `POST /api/auth/register` | the unique check, one insert, and the session select with a new id | answers 201 with `{"user": {"id", "email"}}` |
| `POST /api/auth/login` | the session select, the user select, then one insert of the new session | answers 200 with `Set-Cookie: adonis-session=...` and `{"user": {"id", "email"}}`. It also clears `remember_web` |
| `GET /api/notes?limit=50` | 4.000 (measured) | 401 JSON with no valid session. `limit` defaults to 50 (1 to 100) |

The counts of the two auth routes are from the AdonisJS source and are not measured. The conformance run measures only W1 and W2.

## Image

| Item | Value |
|---|---|
| Tag | `fwbench-app-adonis:1` |
| Image ID | `sha256:0be819d629c224bf235a1c22175cb776d5e639f6a75899ea5e0698347daebc03` |
| Architecture | linux/arm64 |
| Size | 335,537,783 bytes (336 MB) |
| User | `node` (uid 1000, from the base image) |
| Binary | `/usr/local/bin/node`. `docker/entrypoint.sh` runs `exec node bin/cluster.js`, so Node is PID 1 |
| Build | a stage with all dependencies runs `node ace build`. A second stage runs `npm ci --omit=dev` on the build output. The runtime stage has no dev dependencies |

## Conformance (appcheck, slot 0, one core settings, 2026-11-28)

```
statements per request: 4.000 (limit 6), rows per request: 53.0, transactions per request: 3.811, WAL bytes per request: 718.7 (writes on each request)
conformance passed
statements per request: 4.0 label: writes on each request protocol: prepared
PASS: conformance of adonis
```

An earlier run of the same image source gave 3.901 transactions and 413.8 WAL bytes per request. The WAL bytes change from run to run. The update of `expires_at` writes on each request in both runs.

| Request | Statements |
|---|---|
| W1 `GET /healthz` | 0 |
| W2 `GET /api/notes?limit=50` | 4.000: `select * from "sessions" where "id" = $1 limit $2`, `select * from "users" where "id" = $1 limit $2`, `select "id", "title", "body", "created_at", "updated_at" from "notes" where "user_id" = $1 order by "id" asc limit $2`, and `update "sessions" set "expires_at" = $1 where "id" = $2` |

The plan of the list query is a `Limit` over an `Index Scan using notes_user_id_id_idx`.

Two more runs on 2026-11-28 used a copy of the descriptor:
- The raw SQL row (`NOTES_DATA_PATH=raw`, `db.rawQuery` on the same Lucid connection) passed: 4.000 statements per request, 3.959 transactions per request, 441.1 WAL bytes per request, label `writes on each request`.
- The cluster (`WEB_CONCURRENCY=2`, on the one core cpuset of the check) passed: 4.000 statements per request, 3.506 transactions per request, 404.8 WAL bytes per request.

## What differs from a default app

- The PostgreSQL connection from `DATABASE_URL`, the int8 parser, and no SQLite package.
- The session guard `web` as the default guard, the database session store, and a session age of 7 days.
- argon2id for Table 1. The kit default is scrypt (Table 2).
- One session controller, one notes controller, one validator, one model, one migration, and the sessions migration.
- The `/healthz` server middleware.
- `serializeAs: 'created_at'` and `serializeAs: 'updated_at'` on the two date columns of `Note`. Lucid serializes with camel case names by default.
- `bin/cluster.js` for the 2 core topology.

## Review notes (2026-11-28)

The hash row is verified. The docs page gives the argon2 defaults `id`, 3, 65536, 4, 16, and 32, and the scrypt defaults 16384, 8, 1, and 32 MiB. The docs say scrypt is the default driver. The `argon2` 0.45.2 package has `prebuilds/linux-arm64/argon2.armv8.glibc.node`. The driver in `@adonisjs/hash` 10.1.1 imports `argon2id` from this package. The kit `config/hash.ts` has default `scrypt`, and the app changes the default to `argon` (`HASH_DRIVER`, default `argon`).

Fairness points for the ADR reviewer:
- `/healthz` is a server middleware. ADR section 9.1 item 4 says the route keeps the default production middleware stack. It also says the route has 0 statements and no `Set-Cookie`. The kit stack cannot do both, because the router middleware reads the `sessions` table and sets the cookie. The app skips the router stack (bodyparser, session, shield, auth) for this one path. W1 therefore measures less than the full stack. The report must say so beside W1.
- The list query selects five columns with `.select(...)`. A plain `Note.query()` selects all columns and the answer would have the extra field `user_id`. W2 allows five fields only, so the select is needed.
- The session age is `7d`. The kit value is `2h`. The change affects the value of `expires_at` only. It does not change the work for each request.
- Second review (2026-11-28): each argon2 hash starts 4 OS threads outside the libuv pool (rows "`UV_THREADPOOL_SIZE`" and "Backend"). The W3 report must count the CPU time of these threads. The sweep point `UV_THREADPOOL_SIZE=2` does not limit W3 to 2 hash threads.
- The `touch` update makes W2 write on each request. This is the default behavior of AdonisJS and the label `writes on each request` is correct.
- The cookie has `Secure` in production, and the benchmark uses HTTP. The load generator sends the cookie by hand, so this has no effect on the result.
