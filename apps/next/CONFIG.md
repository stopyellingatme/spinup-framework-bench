# Configuration sheet: next (Next.js 16.4.6, standalone server)

Label: `custom topology` (the cluster wrapper for two cores). Tier 2, headline data path: Drizzle ORM.

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

Next.js is a React framework with a Node.js server. It is not a Go API with a static SPA, so the architecture differs from spinup. The report must say so. No public benchmark numbers for Next.js exist (the research did not find a Next.js entry in TechEmpower Round 23, and that project is archived). The results rely on our own measurement only.

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| next | 16.4.6 (npm `latest`, published 2026-11-09) | https://registry.npmjs.org/next | verified |
| create-next-app | 16.4.6 (published 2026-11-09). It made the skeleton | https://registry.npmjs.org/create-next-app | verified |
| react, react-dom | 19.3.0 (the pin of create-next-app 16.4.6. npm `latest` is 19.3.1) | https://registry.npmjs.org/react | verified |
| better-auth | 1.7.29 (npm `latest`, published 2026-11-28) | https://registry.npmjs.org/better-auth | verified |
| auth (the Better Auth CLI) | 1.7.29. It made `db/auth-schema.ts` | https://registry.npmjs.org/auth | verified |
| drizzle-orm | 0.45.4 (published 2026-10-08) | https://registry.npmjs.org/drizzle-orm | verified |
| drizzle-kit | 0.31.11 (published 2026-09-21). It made `drizzle/0000_init.sql` | https://registry.npmjs.org/drizzle-kit | verified |
| pg (node-postgres) | 8.23.1 (published 2026-09-30) | https://registry.npmjs.org/pg | verified |
| @node-rs/argon2 | 2.2.2 (published 2026-10-06) | https://registry.npmjs.org/@node-rs/argon2 | verified |
| TypeScript | 5.9.3 (`^5` from create-next-app. TypeScript 7 is npm `latest`, but the skeleton pins 5) | `package-lock.json` | verified |
| Node.js | 24.22.3 (2026-11-10), the version in the base image | https://nodejs.org/dist/index.json | verified |
| Base image | `node:24.22.3-bookworm-slim@sha256:873f586f3794f52281bd039bf02c048a0be08fde619338f9941bad1eb6b34530` (the image index, linux/arm64 present) | `docker buildx imagetools inspect node:24.22.3-bookworm-slim` and https://hub.docker.com/_/node | verified |
| npm | 11.19.1 (in the base image). The lockfile is `package-lock.json`, lockfile version 3 | `package-lock.json` | verified |

## Settings

| Setting | Value | Source | Verified |
|---|---|---|---|
| Server | the standalone output: `output: "standalone"`, then `node server.js` | https://nextjs.org/docs/app/api-reference/config/next-config-js/output | verified |
| Proxy | none. The Next.js server answers HTTP/1.1 on port 3000. The self-hosting guide advises a reverse proxy. The benchmark does not use one (ADR 0042, section 5) | https://nextjs.org/docs/app/guides/self-hosting | verified |
| `NODE_ENV` | `production` (in the image). The build runs `next build` | https://nextjs.org/docs/app/guides/self-hosting | verified |
| `HOSTNAME` | `0.0.0.0`. Docker sets `HOSTNAME` to the container id, and `server.js` binds to it | https://github.com/vercel/next.js/tree/canary/examples/with-docker | verified |
| Process model, 1 core | `WEB_CONCURRENCY=1`: `cluster.cjs` loads `server.js` in the same process. One process, no cluster | ADR 0042, section 19, and the research | verified (`docker top`: one `next-server` process) |
| Process model, 2 cores | `WEB_CONCURRENCY=2`: `cluster.cjs` forks two workers with the Node cluster module and `cluster.SCHED_NONE`. The kernel gives each connection to one worker. No round-robin proxy | https://nodejs.org/api/cluster.html#clusterschedulingpolicy and ADR 0042, section 5, rule 3 | verified (`docker top`: the primary and two `next-server` workers. The conformance check passed with this setting) |
| `NEXT_SERVER_ACTIONS_ENCRYPTION_KEY` | a fixed base64 key of 32 bytes in the descriptor. All workers share it. The app has no server actions | https://nextjs.org/docs/app/guides/self-hosting | verified |
| `compress` | `false`. The workloads send no `Accept-Encoding` header | https://nextjs.org/docs/app/api-reference/config/next-config-js/compress | verified |
| `cacheComponents`, `partialPrefetching` | `true`, the create-next-app 16.4.6 default. Both stay on | `next.config.ts` from create-next-app | verified |
| Dynamic routes | `cacheComponents` refuses `export const dynamic`. The list route reads the request headers, so it is dynamic. The health route calls `connection()`. The build output marks the three routes `ƒ (Dynamic)` | https://nextjs.org/docs/app/api-reference/functions/connection | verified (build output) |
| `Cache-Control` | absent on the answers of the dynamic route handlers. The issue asks for `no-store`. The app keeps the default and adds no header. No cache is in the path, and the conformance step 4 passes | the response headers in the image | verified |
| Telemetry | `NEXT_TELEMETRY_DISABLED=1`. Better Auth telemetry is off by default, and `BETTER_AUTH_TELEMETRY=0` keeps it off | https://nextjs.org/telemetry and the `@better-auth/telemetry` source | verified |
| Logging | the Next.js production server writes no request log. It prints the start lines only | `app.log` of the check | verified |
| Pool library | the node-postgres `Pool`, one pool for each process, through `drizzle(pool)` | https://orm.drizzle.team/docs/get-started-postgresql | verified |
| Pool size | `DATABASE_POOL_MAX=10`, the node-postgres default (`max: 10` in `pg/lib/defaults.js`). The total is workers times that value. The sweep keeps the total at 40 or less | https://node-postgres.com/apis/pool | verified |
| `UV_THREADPOOL_SIZE` | 4, the libuv default. Only the hash uses the pool (the argon2 binding and scrypt) | https://nodejs.org/api/cli.html#uv_threadpool_sizesize | verified |
| Heap | the Node default. The sweep adds `NODE_OPTIONS=--max-old-space-size=1536` (1 core) and `768` for each worker (2 cores) | https://nodejs.org/api/cli.html#--max-old-space-sizesize-in-mib | not verified (no measured effect yet) |
| Query protocol | node-postgres sends a query with parameters in the extended protocol with an unnamed statement. The mapping says `prepared` | https://node-postgres.com/features/queries#parameterized-query | verified |
| Response cache and query cache | none. No `use cache`, no `fetch` cache, no Drizzle cache | ADR 0042, section 10, item 7 | verified |
| Raw SQL row | `NOTES_DATA_PATH=raw`: the same query through `pool.query`, with the id cast to a number | `app/api/notes/route.ts` | verified (conformance passed on 2026-11-28) |

The sweep points are in `fwbench.json` (`sweep`). Each core count has six points: the pool sizes 10, 5, 20, and 40 (1 core) or 10, 5, and 20 for each worker (2 cores), one heap point, one point with `UV_THREADPOOL_SIZE=8`, and for 2 cores one point with three workers. A point with three workers sets `WEB_CONCURRENCY` in its knobs, which overrides the value of `workers`.

## Session and authentication

Next.js has no built-in authentication. The app uses Better Auth with the Drizzle adapter, as the issue says. Better Auth stores the session in PostgreSQL.

- Tables: `user`, `session`, `account`, `verification` (made by the Better Auth CLI `auth generate`), and `notes`. The command `migrate` applies `drizzle/0000_init.sql` with the Drizzle migrator. The mapping says `"schema": "framework"`.
- `advanced.database.generateId: "serial"`: the ids are database identity integers. The seed needs integer user ids for `notes.user_id`. The Better Auth default is a random string id.
- The `notes` table has a `bigint GENERATED ALWAYS AS IDENTITY` key and the index `notes_user_id_id_idx` on `(user_id, id)`. It has no foreign key.
- Routes: Better Auth keeps its default routes, `POST /api/auth/sign-up/email` and `POST /api/auth/sign-in/email`, through `toNextJsHandler` in `app/api/auth/[...all]/route.ts`.
- The sign-up of Better Auth needs a `name`. The mapping sends `"name": "user {n}"` in the sign-up body. The sign-in body is `{"email", "password"}`.
- The sign-in answers 200 with `Set-Cookie: better-auth.session_token=<token>.<signature>; Max-Age=604800; Path=/; HttpOnly; SameSite=Lax` and `{"redirect", "token", "user": {..., "id": "1"}}`. The id is a JSON string. The seed reads it as an integer.
- Session lifetime: `expiresIn` 604,800 s (7 days, the default), with `updateAge` 86,400 s (1 day, the default). A request refreshes the expiry when the session is older than one day. This writes one session row once each day. The seeded sessions are new, so the windows write nothing.
- `session.cookieCache.enabled: false` (the default, set in the code for clarity). Each list request reads the session row and the user row.
- Rate limit: on in production by default (100 requests in 10 s, and 3 in 10 s on `/sign-in` and `/sign-up`, in memory). `AUTH_RATE_LIMIT=off` sets `rateLimit.enabled: false`. The mapping sets it in `seed_env`. W3 also needs it off (ADR 0042, section 9.3, item 3), so the runner must give W3 the same setting.
- Origin check: Better Auth checks the `Origin` header on a POST with a cookie. The seed and W3 send no cookie on the sign-in, so the check does not apply. `BETTER_AUTH_URL` is `http://localhost:{port}`.

## Password hash

| Item | Value |
|---|---|
| Library | `@node-rs/argon2` 2.2.2, through the options `emailAndPassword.password.hash` and `verify` of Better Auth |
| Backend | the Rust `argon2` crate in the prebuilt NAPI-RS binary `@node-rs/argon2-linux-arm64-gnu`. It runs on the libuv thread pool. We did not measure the threads that one hash uses |
| Parameters | argon2id, `m=65536` KiB, `t=3`, `p=4` |
| Format | `$argon2id$v=19$m=65536,t=3,p=4$<salt>$<key>` in `account.password`. We checked this string in the database of the check |
| Table 2 | `PASSWORD_HASHER=default` removes the override. Better Auth then uses its default, scrypt from `@better-auth/utils` 0.5.1 with `N=16384`, `r=16`, `p=1`, `dkLen=64`. The conformance check passed with this setting |
| Source | https://www.better-auth.com/docs/authentication/email-password (verified), and the `@better-auth/utils` source for the scrypt values (verified) |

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
