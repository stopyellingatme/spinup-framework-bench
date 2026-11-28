# adonis: AdonisJS 7 on Node 24 (issue #93)

This app is a Tier 2 row of the framework benchmark (ADR 0042). It is the `api` starter kit of AdonisJS 7, made with `npm init adonisjs@3.4.1 -- adonis --kit=api --pkg=npm --skip-migrations`. It uses Lucid, the session guard, and the database session store.

## Build and run

```
docker build -t fwbench-app-adonis:1 .
```

The image entrypoint takes two commands. `serve` starts `node bin/cluster.js`. `migrate` runs `node ace migration:run --force`. The environment sets the rest. The descriptor `fwbench.json` lists every variable.

## Routes

| Route | Use |
|---|---|
| `GET /healthz` | Answers `ok`. A server middleware answers it before the router middleware, so it starts no session, sets no cookie, and runs no SQL statement. |
| `POST /api/auth/register` | JSON `{"email", "password"}`. Answers 201 with `{"user": {"id", "email"}}`. |
| `POST /api/auth/login` | Same body. `User.verifyCredentials`, then `auth.use('web').login(user)`. Answers 200 with the `adonis-session` cookie and `{"user": {"id", "email"}}`. |
| `GET /api/notes?limit=50` | The first notes of the session user in `id` order, as `{"items": [...]}`. Answers 401 with no session. |

## Process model

- One core: `WEB_CONCURRENCY=1`. `bin/cluster.js` imports `bin/server.js`, so the app is one Node process. This is the process model of the AdonisJS deployment guide.
- Two cores: `WEB_CONCURRENCY=2`. `bin/cluster.js` forks two workers with the Node cluster module and the scheduling policy `none`. The kernel gives each connection to one worker. AdonisJS documents no cluster recipe, so this row has the label `custom topology`. The kernel does not balance the connections evenly: a test gave 58 percent and 42 percent of the work to the two workers.
- Each worker has its own pool, so the connections are the worker count times `DB_POOL_MAX`.
- The app never reads the CPU count of the host.

## What differs from a default app

- The kit uses SQLite. The app uses PostgreSQL with `DATABASE_URL` as the connection string, and the `pg` package replaces `better-sqlite3`.
- `config/database.ts` makes node-postgres return `bigint` values as numbers. The W2 contract needs an integer `id`.
- The default auth guard is `web` (session). The kit default is `api` (access tokens). `SESSION_DRIVER=database` selects the database store of the kit config. The session age is 7 days, not 2 hours, because the seed runs long before the measured run.
- The hash driver is argon2id with `m=65536`, `t=3`, `p=4` (Table 1). The kit default is scrypt (Table 2, `HASH_DRIVER=scrypt`).
- The server middleware `app/middleware/healthz_middleware.ts` answers `/healthz`. In the router, the session middleware reads the database and sets a cookie on every route.
- The app adds `app/controllers/session_controller.ts`, `app/controllers/notes_controller.ts`, `app/validators/bench.ts`, the `Note` model, and two migrations (`sessions` and `notes`). The routes of the kit stay.
- The `Note` model sets `serializeAs` on its two date columns, because Lucid serializes `createdAt` by default. The list returns the Lucid models with no transformer. `NOTES_DATA_PATH=raw` selects the labelled raw SQL row (`db.rawQuery` on the same connection).
- `bin/cluster.ts` is the cluster wrapper of the 2 core row.

See `CONFIG.md` for every value with its source.

## Dependencies

`package.json` and `package-lock.json` pin the npm packages. The image installs them with `npm ci`. The build stage runs `node ace build`, and the runtime stage installs only the production dependencies of the build output.
