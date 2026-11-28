# loco: Loco 1.3.1 (axum and SeaORM 2.0)

This app is the Loco row of the framework benchmark (ADR 0042, issue #94). It started as `loco new -n bench_loco --db postgres --bg async --assets none` (the SaaS starter of the loco CLI 1.3.1). The sheet `CONFIG.md` lists every change and every setting with its source.

The sign-in uses the first-party session store of Loco (`auth_session`, `store: database`) in place of the JWT of the starter. The report labels the row **Session sign-in wired by hand**.

## Build

```
docker build -t fwbench-app-loco:1 .
```

The image is linux/arm64. The base images are pinned by digest. The build needs the network for the crates. It runs `cargo build --release --locked -j 2`. The final image needs no network access to outside services.

## Commands of the image

- No argument runs `start`: the server on `PORT` (default 5150).
- `db migrate` runs the SeaORM migrations (the tables `users` and `notes`). The session store creates `loco_sessions` on first use.

## Environment

| Variable | Use |
|---|---|
| `DATABASE_URL` | A `postgres://` URL. |
| `PORT` | The port of the server. The default is 5150. |
| `LOCO_ENV` | `production` (also set in the image). |
| `LOG_LEVEL` | `warn`. |
| `HOST` | `http://localhost`. The production configuration needs it. |
| `SESSION_SECRET` | The key that signs the session cookie. The seed and the measured container share it. |
| `JWT_SECRET` | Needed by the production configuration. The benchmark routes do not use it. |
| `PASSWORD_HASH` | `argon2id` (default, the spinup parameters) or `loco` (the default hash of Loco). |
| `NOTES_DATA_PATH` | `seaorm` (default, the SeaORM entity query) or `raw` (hand-written SQL through the SeaORM statement API). |
| `DB_MAX_CONNECTIONS`, `DB_MIN_CONNECTIONS` | The pool size (1 to 40) and the minimum pool. The defaults are 10 and 1. |
| `TOKIO_WORKER_THREADS` | The worker threads of the tokio runtime. The descriptor sets it for each core count. |

## What differs from a default app

See the sections "How the app came from the scaffold", "Hand-written parts", and "What differs from a default app" of `CONFIG.md`. The main points are the session sign-in, the list with one `SELECT`, the Table 1 hash, the request logger off, the stub mailer, and the line `fwbench: tokio worker threads = <n>` at start.
