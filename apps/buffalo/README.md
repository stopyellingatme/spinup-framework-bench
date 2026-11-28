# buffalo: Buffalo 1.1.4 in API mode

This app is the Buffalo row of the framework benchmark (ADR 0042, issue #96). It started as `buffalo new bench --api --db-type postgres`, with the plugins `buffalo-auth` and `buffalo-pop`. The sheet `CONFIG.md` lists every change and every setting with its source.

The session is a signed cookie (the Buffalo default), so the report labels the row **Cookie session**.

## Build

```
docker build -t fwbench-app-buffalo:1 .
```

The image is linux/arm64. The base images are pinned by digest. The build needs the network. It installs the Buffalo CLI v0.18.14 and runs `buffalo build --environment production`. The final image needs no network access to outside services.

## Commands of the image

- No argument starts the server on `PORT`. This is the default.
- `migrate` runs the SQL migrations in `migrations/` (the tables `users` and `notes`).

## Environment

| Variable | Use |
|---|---|
| `DATABASE_URL` | A `postgres://` URL. |
| `PORT` | The port of the server. The default is 3000. |
| `GO_ENV` | `production`. |
| `LOG_LEVEL` | `warn`. |
| `SESSION_SECRET` | The key that signs the session cookie. The seed and the measured container share it. |
| `PASSWORD_HASH` | `argon2id` (default, the spinup parameters) or `bcrypt` (the default of `buffalo-auth`). |
| `NOTES_DATA_PATH` | `pop` (default, the Pop query builder) or `raw` (hand-written SQL on the Pop transaction). |
| `DATABASE_POOL`, `DATABASE_IDLE_POOL` | The pool size, 1 to 40, and the idle connections. They go into `database.yml`. |
| `GOMAXPROCS` | The Go runtime setting. The descriptor sets it for each core count. |

## What differs from a default app

See the last section of `CONFIG.md`. The main points are the health route, the JSON sign-in routes, the SQL migrations, the pool settings, the missing param logger and TLS redirect, and the file `database.yml` in the root of the runtime image.
