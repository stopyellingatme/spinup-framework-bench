# Configuration sheet: adonis (AdonisJS 7.7.1 on Node 24.22.3)

Label: `writes on each request` (from the conformance run). Tier 2, headline data path: Lucid ORM. The 2 core row has the label `custom topology`.

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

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
| Node | 24.22.3, npm 11.19.1, libuv 1.52.1 (`node -v` in the image). AdonisJS 7 needs Node 24 or newer | https://docs.adonisjs.com/guides/getting-started/installation | verified |
| Base image | `node:24-slim@sha256:873f586f3794f52281bd039bf02c048a0be08fde619338f9941bad1eb6b34530` (the image index, Debian 12.15, linux/arm64 present) | the Docker Hub API (`/v2/repositories/library/node/tags/24-slim`, updated 2026-11-24) | verified |

## Settings

| Setting | Value | Source | Verified |
|---|---|---|---|
| Server | `node bin/server.js` of the `node ace build` output, through `bin/cluster.js` (see Process model). The Node `http` server of `@adonisjs/http-server` | https://docs.adonisjs.com/guides/getting-started/deployment | verified |
| Proxy | none. Node answers HTTP/1.1 on port 3333 | ADR 0042, section 5 | verified |
| Process model, 1 core | `WEB_CONCURRENCY=1`: `bin/cluster.js` only imports `bin/server.js`. One Node process | https://docs.adonisjs.com/guides/getting-started/deployment (one process) and ADR 0042, section 19 | verified |
| Process model, 2 cores | `WEB_CONCURRENCY=2`: the primary forks 2 workers with `node:cluster` and `cluster.schedulingPolicy = cluster.SCHED_NONE`. The workers share the listen socket and the kernel gives each connection to one worker. This is a custom topology. AdonisJS documents no cluster recipe | https://nodejs.org/api/cluster.html and ADR 0042, section 19 | verified (3 processes in the container. A test of 3,000 new connections gave 58 percent and 42 percent of the CPU time to the two workers) |
| `keepAliveTimeout` | the Node default, 5 s (the answer has `Keep-Alive: timeout=5`). The guide sets 55 s only behind a proxy | https://docs.adonisjs.com/guides/getting-started/deployment | verified |
| `NODE_ENV` | `production` | https://docs.adonisjs.com/guides/getting-started/deployment | verified |
| `LOG_LEVEL` | `warn`. AdonisJS writes no access log. The conformance run wrote no log line | https://docs.adonisjs.com/guides/digging-deeper/logger | verified |
| `TZ` | `UTC` (the `.env.example` of the kit has the same value) | the starter kit | verified |
| `APP_KEY` | a fixed value in the descriptor, shared by the seed run and the measured run. It signs the session cookie and the session data | https://docs.adonisjs.com/guides/getting-started/environment-variables and ADR 0042, section 8.6, item 3 | verified |
| `APP_URL`, `HOST`, `PORT` | `http://127.0.0.1:{port}`, `0.0.0.0`, `3333` | `start/env.ts` of the kit | verified |
| Database | `DATABASE_URL` as the `connectionString` of the `pg` client. The kit default is SQLite, so the app has the PostgreSQL connection of `config/database.ts` | https://lucid.adonisjs.com/docs/introduction | verified |
| Pool | knex and tarn defaults: `min` 2, `max` 10 (`poolDefaults()` in `knex/lib/client.js`). `DB_POOL_MAX` sets `max`. The default knob is `DB_POOL_MAX=10`, the same as the default. Each process has its own pool | https://knexjs.org/guide/#pool | verified |
| Connections | 10 for one process. With 2 workers the total is 2 times `DB_POOL_MAX` (cap 40) | ADR 0042, section 10, item 5 | verified |
| int8 parser | `pg.types.setTypeParser(INT8, parseInt)`. node-postgres returns `bigint` as a string, and the W2 contract needs an integer `id` | https://node-postgres.com/features/types | verified |
| Query protocol | node-postgres sends a query with parameters through the extended protocol with an unnamed statement (parse, bind, execute each time). The mapping says `prepared` | https://node-postgres.com/features/queries | not verified (from the driver docs, no packet capture) |
| `UV_THREADPOOL_SIZE` | `4` (the Node default). The argon2 hash and the scrypt hash run on this pool. W2 does not use it | https://nodejs.org/api/cli.html#uv_threadpool_sizesize | verified |
| Node heap | the Node default. The sweep has one point with `NODE_OPTIONS=--max-old-space-size=512` | https://nodejs.org/api/cli.html#--max-old-space-sizesize-in-mib | verified |
| Session store | `SESSION_DRIVER=database` (`stores.database()` of the kit config), table `sessions` from `node ace make:session-table` | https://docs.adonisjs.com/guides/basics/session | verified |
| Session age | `7d` (604,800 s). The kit default is `2h`. This is an idle lifetime: each request runs `touch`, which moves `expires_at` | https://docs.adonisjs.com/guides/basics/session | verified |
| Session write | the store reads the row on each request and runs one `update "sessions" set "expires_at"` at the end of a request that did not change the session. This is the default and has no setting | `node_modules/@adonisjs/session/build/session-*.js` (`commit`) | verified |
| Session garbage collection | `gcProbability` 2 (the default). It runs only after a `write`, not after a `touch`, so W2 has no delete | `node_modules/@adonisjs/session/build/database-*.js` | verified |
| Session data | signed, not encrypted (`encrypt` is off by default) | `node_modules/@adonisjs/session/build/session-*.js` (`stores.database`) | verified |
| Cookie | `adonis-session`, signed with `APP_KEY`, `Max-Age=604800`, `Path=/`, `HttpOnly`, `Secure` (the kit sets `secure: app.inProduction`), `SameSite=Lax`. Every answer that passes the session middleware sets the cookie again (`refreshCookie` default) | `config/session.ts` | verified |
| Auth guard | `web`, the session guard of the kit, now the default guard. The kit default was `api` (access tokens). `useRememberMeTokens: false` (the kit value) | https://docs.adonisjs.com/guides/authentication/session-guard | verified |
| Shield | the kit values: CSRF off, CSP off, `X-Frame-Options: DENY`, HSTS 180 days, `nosniff` | `config/shield.ts` | verified |
| `generateRequestId` | `true` (the kit value). Each answer has `x-request-id` | `config/app.ts` | verified |
| Response compression | none. AdonisJS has no compression middleware | ADR 0042, section 10, item 3 | verified |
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
| Backend | the reference C implementation (phc-winner-argon2) in the prebuilt `linux-arm64` glibc binary of the package. It runs on the libuv thread pool |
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
