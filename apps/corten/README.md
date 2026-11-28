# corten: Corten 0.3.0 (hand-written reference)

This app is a hand-written Rust server on Corten 0.3.0 (crate `corten-run`), tokio, hyper, and sqlx 0.9. Corten has no data layer, no sign-in, and no generator for resources. Thus the author wrote the app by hand. The report labels the row Reference (hand-written). It is not like for like with the generated apps (issue #97).

## Build

```
docker build -t fwbench-app-corten:1 .
```

The image is linux/arm64. The base images are pinned by digest. The build needs the network. The final image needs no network access to outside services. The build uses two cargo jobs.

## Commands of the image

- `serve` starts the server on `PORT`. This is the default.
- `migrate` runs the sqlx migrations in `migrations/`. They create the tables `users`, `sessions`, and `notes`.

## Environment

| Variable | Use |
|---|---|
| `DATABASE_URL` | A `postgres://` URL. |
| `HOST`, `PORT` | The address of the server. The image sets `0.0.0.0` and `8080`. |
| `HOSTS` | The host names that Corten accepts, in addition to `localhost` and IP addresses. Set it if the load generator sends a host name. |
| `DATABASE_MAX_CONNS` | The pool size, 1 to 40. The default is 10 (the sqlx default). |
| `TOKIO_WORKER_THREADS` | The worker threads of tokio. The descriptor sets it for each core count. |

## What differs from a default app

There is no default app. The session layer follows the Corten guide ("Who is asking") and the session design of spinup. The password hash is argon2id with the spinup parameters. The health route is the own route of Corten, `/health/live`. The pool waits 5 s for a connection, not 30 s. The Dockerfile follows the template of `corten new` 0.3.0 (jemalloc, user 10001). The sheet `CONFIG.md` lists every setting with its source.

## Check

Build the image first. Then run the conformance check of the harness.

```
bash appcheck.sh apps/corten 1
```
