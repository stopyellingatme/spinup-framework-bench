# next: Next.js 16.4.6 with the standalone server (issue #95)

This app is a Tier 2 row of the framework benchmark (ADR 0042). It is a create-next-app 16.4.6 skeleton with App Router route handlers, Better Auth, and Drizzle ORM on node-postgres.

## Build and run

```
docker build -t fwbench-app-next:1 .
```

The image entrypoint takes two commands. `serve` (the default) starts the server through `cluster.cjs`. `migrate` applies the Drizzle migrations in `drizzle/`. The environment sets the rest. The descriptor `fwbench.json` lists every variable.

## Routes

| Route | Use |
|---|---|
| `GET /healthz` | Answers `{"status":"ok"}`. It runs no SQL statement and sets no cookie. |
| `POST /api/auth/sign-up/email` | Better Auth. JSON `{"name", "email", "password"}`. Answers 200. |
| `POST /api/auth/sign-in/email` | Better Auth. JSON `{"email", "password"}`. Answers 200 with the `better-auth.session_token` cookie and `{"user": {"id", ...}}`. |
| `GET /api/notes?limit=50` | The first notes of the session user in `id` order, as `{"items": [...]}`. Answers 401 with no session. |

## What differs from a default app

- `next.config.ts` adds `output: "standalone"` and `compress: false`.
- The skeleton page, its CSS, the fonts, and the `public/` files are removed. The app has no pages.
- `cluster.cjs` runs one process when `WEB_CONCURRENCY` is 1. For a larger value it forks the workers with the Node cluster module and its default policy (round robin on Linux). This is a custom topology. Next.js has no built-in cluster mode.
- Better Auth uses argon2id (`m=65536`, `t=3`, `p=4`) through `@node-rs/argon2` for Table 1. `PASSWORD_HASHER=default` gives the Better Auth default, scrypt, for Table 2.
- Better Auth uses serial integer ids (`advanced.database.generateId: "serial"`), so `notes.user_id` is a bigint.
- `AUTH_RATE_LIMIT=off` turns off the Better Auth rate limit for the seed and for W3.
- `NOTES_DATA_PATH=raw` selects the raw SQL row (node-postgres with the same query).
- The health route and the list route are dynamic. `cacheComponents` (the skeleton default) refuses `export const dynamic`, so the health route calls `connection()`.

See `CONFIG.md` for every value with its source.

## Files from tools

- `db/auth-schema.ts`: made by the Better Auth CLI, `npx auth@1.7.29 generate --config lib/auth.ts --output db/auth-schema.ts`.
- `drizzle/`: made by `npx drizzle-kit generate --name init`.
- `package-lock.json`: made by `npm install` in the base image.

Run each tool in a container of the base image with this directory mounted.
