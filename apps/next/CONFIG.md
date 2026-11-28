# Configuration sheet: next (Next.js 16.4.6, standalone server)

Label: `custom topology` (the cluster wrapper for two cores). Tier 2, headline data path: Drizzle ORM.

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

Source check of 2026-11-28 (second reviewer): each row was compared with the official page and with the code of the app. The column "Verified" now has three values. `verified` means that an official page or the package source supports the value and that the app uses it. `not verified` means that no official source confirms the row. The section "Corrections of the source check" lists every change. The review did not run Docker, so the rows that rest on a run of the image (headers, sizes, `docker top`, conformance output) keep their earlier evidence.

Next.js is a React framework with a Node.js server. It is not a Go API with a static SPA, so the architecture differs from spinup. The report must say so. The repository of TechEmpower does hold a Next.js test (`frameworks/TypeScript/nextjs`, added on 2025-01-06, https://github.com/TechEmpower/FrameworkBenchmarks/tree/master/frameworks/TypeScript/nextjs). That project is archived, and its hardware, database, and tuning differ from this test (ADR 0042, section 18.4). The results rely on our own measurement only.

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| next | 16.4.6 (npm `latest`, published 2026-11-09) | https://registry.npmjs.org/next | verified |
| create-next-app | 16.4.6 (published 2026-11-09). It made the skeleton | https://registry.npmjs.org/create-next-app | verified |
| react, react-dom | 19.3.0 (the pin of create-next-app 16.4.6. npm `latest` is 19.3.1) | https://registry.npmjs.org/react and the constant `19.3.0` in `dist/index.js` of the create-next-app 16.4.6 tarball | verified |
| better-auth | 1.7.29 (npm `latest`, published 2026-11-28) | https://registry.npmjs.org/better-auth | verified |
| auth (the Better Auth CLI) | 1.7.29. It made `db/auth-schema.ts` | https://registry.npmjs.org/auth | verified |
| drizzle-orm | 0.45.4 (published 2026-10-08) | https://registry.npmjs.org/drizzle-orm | verified |
| drizzle-kit | 0.31.11 (published 2026-09-21). It made `drizzle/0000_init.sql` | https://registry.npmjs.org/drizzle-kit | verified |
| pg (node-postgres) | 8.23.1 (published 2026-09-30) | https://registry.npmjs.org/pg | verified |
| @node-rs/argon2 | 2.2.2 (published 2026-10-06) | https://registry.npmjs.org/@node-rs/argon2 | verified |
| TypeScript | 5.9.3 (`^5` from create-next-app. TypeScript 7 is npm `latest` (7.0.2), but the skeleton pins 5) | `package-lock.json`, https://registry.npmjs.org/typescript, and `typescript:"^5"` in `dist/index.js` of create-next-app 16.4.6 | verified |
| Node.js | 24.22.3 (2026-11-10), the version in the base image | https://nodejs.org/dist/index.json | verified |
| Base image | `node:24.22.3-bookworm-slim@sha256:873f586f3794f52281bd039bf02c048a0be08fde619338f9941bad1eb6b34530` (the image index, linux/arm64 present) | https://hub.docker.com/v2/repositories/library/node/tags/24.22.3-bookworm-slim (the index digest matches, and `linux/arm64/v8` is listed) | verified |
| npm | 11.19.1 (in the base image). The lockfile is `package-lock.json`, lockfile version 3 | https://nodejs.org/dist/index.json (the `npm` field of v24.22.3) and `package-lock.json` | verified |

## Settings

| Setting | Value | Source | Verified |
|---|---|---|---|
| Server | the standalone output: `output: "standalone"`, then `node server.js`. The page says that `server.js` replaces `next start`, and that `.next/static` is copied by hand. The Dockerfile copies it. The app has no `public/` folder | https://nextjs.org/docs/app/api-reference/config/next-config-js/output | verified |
| Proxy | none. The Next.js server answers HTTP/1.1 on port 3000. The self-hosting guide advises a reverse proxy in front of the server. The benchmark does not use one (ADR 0042, section 5, rule 2). The report must say that this differs from the vendor advice | https://nextjs.org/docs/app/guides/self-hosting#reverse-proxy | verified |
| `NODE_ENV` | `production` (in the run stage of the image). `next build` and `next start` assign `production` when the variable is unset, and the build stage keeps it unset so that `npm ci` installs the dev dependencies | https://nextjs.org/docs/app/guides/environment-variables ("Good to know") and https://github.com/vercel/next.js/blob/canary/examples/with-docker/Dockerfile | verified |
| `HOSTNAME` | `0.0.0.0` in the image. The page names `PORT` and `HOSTNAME` as the variables of `server.js`, and the Next.js Docker example sets both. The behavior of Docker that sets `HOSTNAME` to the container id has no official page that this review found, so the sheet does not rely on it | https://nextjs.org/docs/app/api-reference/config/next-config-js/output and https://github.com/vercel/next.js/blob/canary/examples/with-docker/Dockerfile | verified |
| Process model, 1 core | `WEB_CONCURRENCY=1`: `cluster.cjs` loads `server.js` in the same process. One process, no cluster. `WEB_CONCURRENCY` is the variable of this wrapper. It is not a Next.js setting. No vendor page describes a process model for Next.js | `cluster.cjs` (read in this review), ADR 0042, section 5 rule 3 and section 19 | verified (code read. Earlier `docker top`: one `next-server` process) |
| Process model, 2 cores | `WEB_CONCURRENCY=2`: `cluster.cjs` forks two workers with the Node cluster module and its default policy. On Linux the default is `SCHED_RR` (round robin): the primary accepts each connection and gives it to the next worker. The wrapper does not set `cluster.schedulingPolicy` or `NODE_CLUSTER_SCHED_POLICY`. Until 2026-11-28 the wrapper set `cluster.SCHED_NONE`. The Node page says that `SCHED_NONE` leaves the distribution to the operating system and that the distribution can be very unbalanced. The default spreads the keep-alive connections of the load tool evenly over the two workers, and it is what a user of the cluster module gets with no setting. No other proxy | https://nodejs.org/api/cluster.html#clusterschedulingpolicy, https://nodejs.org/api/cluster.html#how-it-works, and ADR 0042, section 5, rule 3 | verified (code read. The appcheck of 2026-11-28 passed with the new wrapper) |
| `NEXT_SERVER_ACTIONS_ENCRYPTION_KEY` | a fixed base64 key of 32 bytes in the descriptor (decoded length checked: 32 bytes). All workers share it. The app has no server actions, so the key has no effect. The page shows the variable set at build time (`NEXT_SERVER_ACTIONS_ENCRYPTION_KEY=... next build`). The app sets it only at run time | https://nextjs.org/docs/app/guides/self-hosting#server-functions-encryption-key | verified |
| `compress` | `false`. The workloads send no `Accept-Encoding` header (ADR 0042, section 9), and section 10 item 3 asks for no compression. The page says that Next.js compresses with gzip by default and that disabling it is not recommended unless another layer compresses | https://nextjs.org/docs/app/api-reference/config/next-config-js/compress | verified |
| `cacheComponents`, `partialPrefetching` | `true`. These are the defaults that create-next-app 16.4.6 writes into `next.config.ts` (its code adds both keys when the option `cacheComponents` is on, and the default of that option is `true`). They are not defaults of Next.js. The docs treat Cache Components as opt-in, and the upgrade guide says that enabling it is not a rename-only change. Both stay on (see the fairness note in the section "Corrections of the source check") | https://nextjs.org/docs/app/api-reference/config/next-config-js/cacheComponents and `dist/index.js` of the create-next-app 16.4.6 tarball | verified |
| Dynamic routes | `cacheComponents` refuses `export const dynamic`. The list route reads the request headers, so it is dynamic. The health route calls `connection()`. The page lists `request.headers` and `connection()` as calls that stop the prerender of a `GET` handler. The build output marks the three routes `ƒ (Dynamic)` | https://nextjs.org/docs/app/getting-started/route-handlers#with-cache-components and https://nextjs.org/docs/app/api-reference/functions/connection | verified (build output not repeated in this review) |
| `Cache-Control` | absent on the answers of the dynamic route handlers. The issue asks for `no-store`. The app keeps the default and adds no header. No cache is in the path, and the conformance step 4 passes. The self-hosting page names the `Cache-Control` value of dynamic pages only (`private, no-cache, no-store, max-age=0, must-revalidate`). The Route Handlers page says that handlers are not cached by default. No official page states the header of a route handler | the response headers in the image, https://nextjs.org/docs/app/guides/self-hosting#automatic-caching and https://nextjs.org/docs/app/getting-started/route-handlers#caching | not verified (no official page for the header of a route handler. The review did not run the image) |
| Telemetry | `NEXT_TELEMETRY_DISABLED=1` (set in both stages of the Dockerfile). Better Auth telemetry is off by default (page and source: `enabled` defaults to `false`), and `BETTER_AUTH_TELEMETRY=0` keeps it off | https://nextjs.org/telemetry, https://www.better-auth.com/docs/reference/telemetry, and the `@better-auth/telemetry` 1.7.29 source | verified |
| Logging | the Next.js production server writes no request log. The page says that `logging.incomingRequests` is logged only in development. The server prints the start lines only | https://nextjs.org/docs/app/api-reference/config/next-config-js/logging and `app.log` of the check | verified |
| Pool library | the node-postgres `Pool`, one pool for each process (`lib/db.ts`), through `drizzle(pool, { schema })`. The Drizzle page shows `drizzle({ client: pool })`. The positional form that the app uses is also accepted by `drizzle-orm` 0.45.4 (`node-postgres/driver.js`). The Better Auth adapter and the raw path use the same pool | https://orm.drizzle.team/docs/get-started-postgresql and `drizzle-orm` 0.45.4 `node-postgres/driver.js` | verified |
| Pool size | `DATABASE_POOL_MAX=10`, the node-postgres default (the page says "By default this is set to 10". The code has `max: 10` in `pg/lib/defaults.js` and `max \|\| poolSize \|\| 10` in `pg-pool` 3.14.0). `lib/db.ts` passes `max` only when `DATABASE_POOL_MAX` is set. The total is workers times that value. The sweep keeps the total at 40 or less: 40 (1 core, `p40`) and 40 (2 cores, `p20`) | https://node-postgres.com/apis/pool | verified |
| `UV_THREADPOOL_SIZE` | 4, the libuv default (the page says "greater than 4 (its current default value)"). The hash is the main user of the pool: the argon2 binding and scrypt. The page also lists `fs`, `dns.lookup()`, `zlib`, and `crypto.randomBytes()` as users, so the pool is not used by the hash alone. The sheet earlier said "only the hash" | https://nodejs.org/api/cli.html#uv_threadpool_sizesize | verified |
| Heap | the Node default. The sweep adds `NODE_OPTIONS=--max-old-space-size=1536` (1 core) and `768` for each worker (2 cores). The Node page gives `1536` as the example for a machine with 2 GiB of memory, which is the memory limit of the app container (ADR 0042, section 5). The value `768` for each worker is the same total split in two, and no page states it. The effect is not measured yet | https://nodejs.org/api/cli.html#--max-old-space-sizesize-in-mib | verified (the value 1536 only. `768` is derived and the effect is not measured) |
| Query protocol | node-postgres sends a query with parameters in the extended protocol with an unnamed statement. In `pg/lib/query.js`, `requiresPreparation()` is true when `values` is not empty, and a statement with no `name` is unnamed. Drizzle passes a `name` only for a prepared query that the code names, and the app names none. The mapping says `prepared` | https://node-postgres.com/features/queries (parameterized queries and named statements) and `pg` 8.23.1 `lib/query.js` | verified (the page does not use the words "extended" or "unnamed". The source does the job) |
| Response cache and query cache | none. No `use cache`, no `fetch` cache, no Drizzle cache (the code has none of them). Next.js does not cache a dynamic route handler | ADR 0042, section 10, item 7, and https://nextjs.org/docs/app/getting-started/route-handlers#caching | verified |
| Raw SQL row | `NOTES_DATA_PATH=raw`: the same query through `pool.query`, with the id cast to a number (the code does this in `app/api/notes/route.ts`) | `app/api/notes/route.ts` | verified (code read. Conformance passed on 2026-11-28) |

The sweep points are in `fwbench.json` (`sweep`). One core has six points: the pool sizes 10, 5, 20, and 40, one heap point, and one point with `UV_THREADPOOL_SIZE=8`. Two cores have five points: the pool sizes 10, 5, and 20 for each worker, one heap point, and one point with `UV_THREADPOOL_SIZE=8`. Every point uses two workers on two cores (ADR 0042, section 19). The point `w3-p10` with three workers was removed on 2026-11-28.

## Session and authentication

Next.js has no built-in authentication. The app uses Better Auth with the Drizzle adapter, as the issue says. Better Auth stores the session in PostgreSQL.

- Tables: `user`, `session`, `account`, `verification` (made by the Better Auth CLI `auth generate`), and `notes`. The command `migrate` applies `drizzle/0000_init.sql` with the Drizzle migrator. The mapping says `"schema": "framework"`.
- `advanced.database.generateId: "serial"`: the ids are database identity integers. The seed needs integer user ids for `notes.user_id`. The Better Auth default is a random string id. Source: https://www.better-auth.com/docs/concepts/database (the page documents `"serial"`, the numeric `id` column from the CLI, and the string form of the returned id). Verified.
- The `notes` table has a `bigint GENERATED ALWAYS AS IDENTITY` key and the index `notes_user_id_id_idx` on `(user_id, id)`. It has no foreign key.
- Routes: Better Auth keeps its default routes, `POST /api/auth/sign-up/email` and `POST /api/auth/sign-in/email`, through `toNextJsHandler` in `app/api/auth/[...all]/route.ts`.
- The sign-up of Better Auth needs a `name`. The mapping sends `"name": "user {n}"` in the sign-up body. The sign-in body is `{"email", "password"}`.
- The sign-in answers 200 with `Set-Cookie: better-auth.session_token=<token>.<signature>; Max-Age=604800; Path=/; HttpOnly; SameSite=Lax` and `{"redirect", "token", "user": {..., "id": "1"}}`. The id is a JSON string. The seed reads it as an integer.
- Session lifetime: `expiresIn` 604,800 s (7 days, the default), with `updateAge` 86,400 s (1 day, the default). A request refreshes the expiry when the session is older than one day. This writes one session row once each day. The seeded sessions are new, so the windows write nothing. (Checked: the page gives 7 days and says that `GET /get-session` writes to refresh the session. The `updateAge` default of 86,400 comes from `context/create-context.mjs` of `better-auth` 1.7.29, because the page does not state it.) Source: https://www.better-auth.com/docs/concepts/session-management. Verified.
- `session.cookieCache.enabled: false` (the default, set in the code for clarity). Each list request reads the session row and the user row. The page presents the cookie cache as an opt-in. Verified.
- Rate limit: on in production by default (100 requests in 10 s, and 3 in 10 s on `/sign-in` and `/sign-up`, in memory). `AUTH_RATE_LIMIT=off` sets `rateLimit.enabled: false`. The mapping sets it in `seed_env`. W3 also needs it off (ADR 0042, section 9.3, item 3), and the runner gives it: the W3 run passes `seed_env` of the mapping to the W3 container (`scripts/perf/fw/runner/protocol.py`, the W3 run). `fwbench.json` does not hold it in `env`, and does not need it. Checked: the page gives 100 in 10 s in production and 3 in 10 s on `/sign-in/email`. The code (`api/rate-limiter/index.mjs`) applies 3 in 10 s to every path that starts with `/sign-in` or `/sign-up`, and `enabled` defaults to the production flag. Source: https://www.better-auth.com/docs/concepts/rate-limit. Verified.
- The `getSession` call of the list route is a direct function call. It does not pass the rate limiter or the origin check of the HTTP handler. This is the documented server pattern of Better Auth.
- Origin check: Better Auth checks the `Origin` header on a POST with a cookie. The seed and W3 send no cookie on the sign-in, so the check does not apply (checked in `api/middlewares/origin-check.mjs`: the check runs when the request has a `cookie` header). `BETTER_AUTH_URL` is `http://localhost:{port}`.

## Password hash

| Item | Value |
|---|---|
| Library | `@node-rs/argon2` 2.2.2, through the options `emailAndPassword.password.hash` and `verify` of Better Auth |
| Backend | the Rust `argon2` crate in the prebuilt NAPI-RS binary `@node-rs/argon2-linux-arm64-gnu`. The task runs on the libuv thread pool. The build script of `@node-rs/argon2` (`packages/argon2/build.ts`) adds the Cargo feature `parallel` for every target except wasm, and the README says that `parallelism` is the number of threads that compute one hash. So `p=4` gives four lanes (the `p=4` in the hash string). The number of threads is not always four. The 2.2.2 source (`packages/argon2/src/lib.rs` at the tag `@node-rs/argon2@2.2.2`) sets `.lanes(parallelism).threads(thread_budget(parallelism))`, and `thread_budget` returns `min(lanes, std::thread::available_parallelism())`. In a container with one vCPU in the cpuset, one hash thus uses one thread. With two vCPUs it uses two threads. (Third check: the earlier text "p=4 uses real threads" is not supported by the source.) We did not measure the threads that one hash really uses, and ADR 0042, section 9.3, item 4 asks for a test of this |
| Parameters | argon2id, `m=65536` KiB, `t=3`, `p=4` |
| Format | `$argon2id$v=19$m=65536,t=3,p=4$<salt>$<key>` in `account.password`. We checked this string in the database of the check |
| Table 2 | `PASSWORD_HASHER=default` removes the override. Better Auth then uses its default, scrypt from `@better-auth/utils` 0.5.1 with `N=16384`, `r=16`, `p=1`, `dkLen=64`. The conformance check passed with this setting |
| Source | https://www.better-auth.com/docs/authentication/email-password (verified: the page says that the default is `scrypt`, and it shows the `emailAndPassword.password.hash` and `verify` options with `verify({ password, hash })`, as the app uses them), https://github.com/napi-rs/node-rs/blob/main/packages/argon2/README.md (verified: `Algorithm.Argon2id = 2`, `memoryCost` in KiB, `timeCost`, and `parallelism`. The package defaults are 19456, 2, and 1, so the app sets all three), and the `@better-auth/utils` 0.5.1 source for the scrypt values (verified in `dist/password.node.mjs`: `N=16384`, `r=16`, `p=1`, `dkLen=64`) |

Open point: `@better-auth/utils` has two builds of `password`. The `node` condition gives `password.node.mjs` (`node:crypto` scrypt on the libuv pool), and the default gives `password.mjs` (the `@noble/hashes` JavaScript scrypt). The server bundle of Next.js picks one by its resolve conditions. This review did not check which build runs in the image. The run of Table 2 must print it. (Third check: `better-auth` 1.7.29 imports `@better-auth/utils/password` in `dist/crypto/password.mjs`, and its comment expects the `node` condition. `better-auth` is not in the default `server-external-packages.jsonc` of Next.js 16.4.6, so Turbopack bundles it, and the bundler picks the condition. `@node-rs/argon2` and `pg` are in that list, so they load from `node_modules`.) The format string `$argon2id$v=19$m=65536,t=3,p=4$...` is the standard PHC form, and the earlier check of the database holds it. This review did not repeat it.

The seed and the measured run must use the same setting, because the hash is in the `account` row.

## Middleware that the routes pass

| Route | Layers |
|---|---|
| `GET /healthz` | the Next.js standalone server (routing, the `Vary` header), the route handler. No session, no database |
| `GET /api/notes` | the same server, the route handler, `auth.api.getSession` of Better Auth (the session and the user select) |
| `POST /api/auth/*` | the same server, the Better Auth handler (rate limit, origin check, the endpoint) |

The app has no `proxy.ts` (the Next.js 16 name of `middleware.ts`). The answers have the headers `vary`, `content-type`, `Date`, `Connection`, `Keep-Alive`, and `Transfer-Encoding: chunked`. They have no `X-Powered-By` header.

## Image

| Item | Value |
|---|---|
| Tag | `fwbench-app-next:1` |
| Architecture | linux/arm64 |
| Size | 299,699,582 bytes (300 MB) |
| User | `node` (uid 1000) |
| Binary | `/usr/local/bin/node` |
| Build | `npm ci`, then `next build` with Turbopack. The run stage holds `.next/standalone`, `.next/static`, the whole `drizzle-orm` package (for the migrator), and `drizzle/` |

## Conformance (appcheck, slot 2, one core settings, 2026-11-28)

```
seeded 100 users, 10000 notes, digest 69a9a792ac745df11645a6247f7eec49
statements per request: 3.000 (limit 6), rows per request: 52.0, transactions per request: 2.471, WAL bytes per request: 53.1 (read only)
conformance passed
statements per request: 3.0 label: read only protocol: prepared
PASS: conformance of next
```

| Request | Statements |
|---|---|
| W1 `GET /healthz` | 0 |
| W2 `GET /api/notes?limit=50` | 3: the select on `session` by token, the select on `user` by id, and the select on `notes` with `LIMIT` |

The plan of the list query is a `Limit` over an `Index Scan using notes_user_id_id_idx`.

The label changed between runs of the same image. Three runs gave `read only` (53.1 WAL bytes for each request in the run above). Four runs gave `writes on each request` (338 to 362 WAL bytes for each request): the first and the last default run, the raw SQL run, and the scrypt run. In each run the window held only the three selects, with no `UPDATE` and no `INSERT`. A separate test after one check sent 4,000 list requests and measured 0 WAL bytes. The WAL is thus not from the app. It is probably autovacuum or hint bits on the restored database. The headline label is `read only`.

Other runs that passed on 2026-11-28: `NOTES_DATA_PATH=raw` (3 statements), `WEB_CONCURRENCY=2` (3 statements, two workers), and `PASSWORD_HASHER=default` (3 statements).

## What differs from a default app

- `output: "standalone"` and `compress: false` in `next.config.ts`. The optional `NEXT_BUILD_CPUS` key limits the build workers. It has no effect at run time.
- The skeleton page, its CSS, the fonts, and the `public/` files are removed. The app has route handlers only. The root layout stays without fonts.
- `cluster.cjs`, a wrapper of about 30 lines for two cores (custom topology).
- `migrate.mjs` and `entrypoint.sh` for the `migrate` command.
- Better Auth: argon2id for Table 1, serial ids, and the switch `AUTH_RATE_LIMIT=off`.
- The build uses Turbopack, the default bundler of `next build` in Next.js 16 (https://nextjs.org/docs/app/guides/upgrading/version-16#turbopack-by-default).
- `cacheComponents: true` and `partialPrefetching: true` stay on, as create-next-app writes them. See the fairness note below.

## Corrections of the source check (2026-11-28)

1. TechEmpower: the sheet said that the research found no Next.js entry. The repository has the test `frameworks/TypeScript/nextjs` (added on 2025-01-06). Nobody checked here if its results are in Round 23. The text now says that the test exists.
2. `UV_THREADPOOL_SIZE`: the sheet said that only the hash uses the pool. The Node page lists `fs`, `dns.lookup()`, `zlib`, and `crypto.randomBytes()` too. The text is corrected.
3. `cacheComponents` and `partialPrefetching`: they are defaults of create-next-app 16.4.6, not defaults of Next.js. The text now says this. Next.js docs call Cache Components opt-in.
4. `NODE_ENV` and `HOSTNAME`: the source URL was the self-hosting page, which does not mention either variable. The sources are now the environment variables page, the output page, and the Next.js Docker example. The claim that Docker sets `HOSTNAME` to the container id has no official page, so the sheet no longer relies on it.
5. Process model rows: `WEB_CONCURRENCY` is a variable of the wrapper, not of Next.js. The Next.js row of ADR 0042, section 19 cites the output page for the two-core rule. That page has no cluster recipe, and no vendor page gives one. The Node page says that `SCHED_NONE` leaves the distribution to the operating system and that it can be unbalanced. The Linux default is `SCHED_RR`.
6. `Cache-Control`: changed from `verified` to `not verified`. The only official page names the header of dynamic pages, not of route handlers. The evidence is the earlier run of the image.
7. Heap: changed from `not verified` to `verified` for the value 1536 (the Node page gives it as the example for a 2 GiB machine). The value 768 for each worker is derived, and the effect is not measured.
8. Query protocol: the node-postgres page does not use the words "extended" or "unnamed". The `pg` source (`requiresPreparation()`) supports the row, and the source is now the cited evidence.
9. Rate limit: the page lists only `/sign-in/email` for the 3 in 10 s rule. The source code applies it to `/sign-up` too, so the sheet stays correct.
10. Pool size sums: 1 core up to 40 (`p40`) and 2 cores up to 40 (`p20`). All stay at or below the cap of 40 (ADR 0042, section 10, item 5).

11. Password hash backend (third check, 2026-11-28): the second review said that the Cargo feature `parallel` makes `p=4` use real threads. The `@node-rs/argon2` 2.2.2 source caps the threads at `std::thread::available_parallelism()` (`thread_budget` in `src/lib.rs`). On one vCPU a hash uses one thread, and on two vCPUs two threads. The lanes stay at four, so the hash string and the work are the same as `p=4`. The row is corrected. A measured test is still needed (ADR 0042, section 9.3, item 4).
12. Third check, rows confirmed again from the source: the pool default (`pg-pool` 3.14.0 line 89, `pg/lib/defaults.js` `max: 10`), the query protocol (`pg` 8.23.1 `requiresPreparation()`), the scrypt values (`password.node.mjs`), the rate limit (`create-context.mjs` line 173, `rate-limiter/index.mjs` `getDefaultSpecialRules`), `updateAge` 86400 and `expiresIn` 604800 (`create-context.mjs` lines 148 and 149), `cookieCache` off unless `enabled === true` (`api/routes/session.mjs`), telemetry off by default (`@better-auth/telemetry` 1.7.29), request logs only in `dist/server/dev/log-requests.js` of Next.js, `NODE_ENV` (the environment variables page), the cluster policy text, `UV_THREADPOOL_SIZE`, and the heap example (the Node pages).

### Changes of 2026-11-28 (unit AF)

- Closed: the W3 rate limit. The runner passes `seed_env` of the mapping (`AUTH_RATE_LIMIT=off`) to the W3 container. The descriptor needs no change.
- Removed: the sweep point `w3-p10` (three workers on two cores). ADR 0042, section 19 gives two processes for Next.js. A point with two workers and a pool of 10 is the same as `p10`, so the point is removed, not changed.
- Changed: `cluster.cjs` no longer sets `cluster.SCHED_NONE`. The workers use the Linux default, round robin. `SCHED_NONE` is not the default, and the Node page warns that it can be very unbalanced.
- Check: the appcheck (slot 2) passed after the rebuild with 3.000 statements per request. A copy of the descriptor with `WEB_CONCURRENCY=2` for one core also passed (two `next-server` workers in `app.log`, 3.000 statements per request). With the dataset tools of the integration worktree both runs gave `0.0 net` WAL bytes per request and the label `read only`. The older tools of `fw/int` gave 362.3 WAL bytes per request (`writes on each request`), because they count all WAL of the cluster in the window with no idle window.
- Kept: `cacheComponents: true` and `partialPrefetching: true`. create-next-app 16.4.6 writes both into `next.config.ts` by default, and ADR 0042, section 10 asks for the default app. The note below stays as a known cost.

- Fairness note on `cacheComponents`: with the option on, Next.js builds a static shell and uses its prerender model. The upgrade guide says not to enable it only to finish an upgrade. An API-only app that leaves it off is a plausible production setup. The sweep does not test this. A labelled run with the option off (and no `connection()` call) would show the cost.
