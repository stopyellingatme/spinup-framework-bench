# gonet: the Go control

This app is a hand-written Go server. It uses `net/http` of the standard library and `pgx` v5. It is a control, not a framework. The report labels it Control (hand-written).

## Build

```
docker build -t fwbench-app-gonet:1 .
```

The image is linux/arm64. The base images are pinned by digest. The build needs the network. The final image needs no network access to outside services.

## Commands of the image

- `serve` starts the server on `PORT`. This is the default.
- `migrate` creates the tables `users`, `sessions`, and `notes`.

## Environment

| Variable | Use |
|---|---|
| `DATABASE_URL` | A `postgres://` URL. |
| `PORT` | The port of the server. The default is 8080. |
| `DATABASE_MAX_CONNS` | The pool size, 1 to 40. |
| `GOMAXPROCS`, `GOGC`, `GOMEMLIMIT` | The Go runtime settings. The descriptor sets them. |

## What differs from a default app

There is no default app. The session layer is hand-written, and it follows the table design of spinup. The password hash is argon2id with the spinup parameters. The sheet `CONFIG.md` lists every setting with its source.

## Check

Run the conformance check of the harness. Build the image first.

```
bash appcheck.sh apps/gonet 0
```
