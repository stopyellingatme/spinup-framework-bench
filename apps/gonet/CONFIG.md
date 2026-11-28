# Configuration sheet: gonet (Go control)

Label: **Control (hand-written)**. This row is not a framework. It shows what Go and PostgreSQL do with no framework. The report must not claim the cost of the spinup kit from this row, unless a profile supports the claim (ADR 0042, section 10, item 15).

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| Go toolchain and `net/http` | go1.27.4 (`golang:1.27-alpine`, linux/arm64) | https://go.dev/dl/ and `docker run golang:1.27-alpine go version` | verified |
| `github.com/jackc/pgx/v5` | v5.13.0 | https://proxy.golang.org/github.com/jackc/pgx/v5/@latest (published 2026-11-11) | verified |
| `golang.org/x/crypto` | v0.59.0 | https://proxy.golang.org/golang.org/x/crypto/@latest (published 2026-11-11) | verified |
| Build image | `golang:1.27-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280` | `docker buildx imagetools inspect golang:1.27-alpine` (linux/arm64/v8 present) | verified |
| Runtime image | `gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5` | `docker buildx imagetools inspect` (linux/arm64/v8 present) | verified |

Spinup uses Go 1.27.x. The control uses the same minor version.

## Settings

| Setting | Value | Source | Verified |
|---|---|---|---|
| Server | `net/http` `http.Server` with `ServeMux` and method patterns | https://pkg.go.dev/net/http | verified |
| Proxy | none. The server answers HTTP/1.1 on port 8080 | ADR 0042, section 5, rule 2 | verified |
| `GOMAXPROCS` | `1` for one core, `2` for two cores, set in the descriptor key `workers` | https://go.dev/blog/container-aware-gomaxprocs and ADR 0042, section 19 | verified |
| `GOGC` | `100` (the Go default). The sweep uses `200` in one point for each core count | https://go.dev/doc/gc-guide | verified |
| `GOMEMLIMIT` | `off` (the Go default) | https://go.dev/doc/gc-guide | verified |
| Pool library | `pgxpool` | https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool | verified |
| Pool size | `DATABASE_MAX_CONNS=16` as the default, 40 at most (ADR 0042, section 10, item 5). The app refuses a value above 40. The pgxpool default is `max(4, NumCPU)`. The app does not read the CPU count, so the descriptor sets the number | https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool#Config | verified |
| Query protocol | pgx default `QueryExecModeCacheStatement` (prepared statements). The mapping says `prepared` | https://pkg.go.dev/github.com/jackc/pgx/v5#QueryExecMode | verified |
| `ReadHeaderTimeout` | 10 s | https://pkg.go.dev/net/http#Server | not verified (a choice of the author, no effect on the hot path) |
| `IdleTimeout` | 120 s | https://pkg.go.dev/net/http#Server | not verified (a choice of the author, no effect on the hot path) |
| Logging | `log` to stderr for errors only. No request log | no source | verified |
| Session lifetime | 7 days, absolute (the spinup value) | `kit/auth/auth.go` `DefaultLifetime` in the spinup repository | verified |
| Cookie | name `session`, `HttpOnly`, `Path=/`, `SameSite=Lax`, no `Secure` (the benchmark uses HTTP with no TLS) | `kit/auth/auth.go` in the spinup repository | verified |
| Response cache and query cache | none | ADR 0042, section 10, item 7 | verified |

The sweep points are in `fwbench.json` (`sweep`). For one core they are 4, 8, 16, 32, and 40 connections, and 16 connections with `GOGC=200`. For two cores they are 8, 16, 24, 32, and 40 connections, and 24 connections with `GOGC=200`.

## Session and authentication (hand-written)

Go has no built-in authentication. The app has its own small session layer. The design follows spinup, as the issue asks.

- Tables: `users` (the spinup columns), `sessions` (the scs pgxstore layout `token`, `data`, `expiry`, plus `user_id`), and `notes` (ADR 0042, section 8.6). The migration command `migrate` creates them. The mapping says `"schema": "framework"`.
- The cookie holds a random token of 32 bytes (base64url). The `sessions.token` column holds the SHA-256 of the token in hex, as scs does with `HashTokenInStore`.
- A request with a session reads the session and its user in one query (a join of `sessions` and `users`). No session cache exists.
- A sign-in inserts one session row. A request never writes.
- Not done, because the route set is small: the cleanup of expired sessions, the lockout of failed logins, the rate limit, and CSRF protection. The sign-in and the sign-up are the only routes that change state, and the benchmark does not measure the lockout.
- Not done: a limit on parallel hashes. Spinup limits them. The control hashes with no limit.

## Password hash

| Item | Value |
|---|---|
| Library | `golang.org/x/crypto/argon2` v0.59.0 (`argon2.IDKey`) |
| Backend | pure Go. The library has assembly for the BLAMKA step on amd64 only. The arm64 build uses the generic Go code. The report notes that hash code differs by architecture |
| Parameters | argon2id, `m=65536` KiB, `t=3`, `p=4`, 16-byte salt, 32-byte key (the spinup defaults, RFC 9106 second option) |
| Format | the PHC string `$argon2id$v=19$m=65536,t=3,p=4$<salt>$<key>` |
| Parallelism | `argon2.IDKey` uses `p` goroutines for the lanes. They share the cores that `GOMAXPROCS` allows |
| Source | https://pkg.go.dev/golang.org/x/crypto/argon2 (verified) |

An unknown email verifies a dummy hash, so the time equals the time of a real check. The dummy hash is made once at start.

## Middleware that the routes pass

None. `ServeMux` calls the handler. There is no recovery, request id, logging, compression, or CORS layer. `net/http` itself recovers a panic of a handler for each connection.

## Routes

| Route | Statements | Note |
|---|---|---|
| `GET /healthz` | 0 | The body is `ok`. No `Set-Cookie` |
| `POST /api/auth/register` | 1 | answers 201 with `{"user": {"id", "email"}}` |
| `POST /api/auth/login` | 2 (one select, one insert) | answers 200 with `Set-Cookie` and `{"user": {"id", "email"}}` |
| `GET /api/notes?limit=50` | 2 | 401 with no valid session. `limit` defaults to 50 (1 to 100) |

## Image

| Item | Value |
|---|---|
| Tag | `fwbench-app-gonet:1` |
| Architecture | linux/arm64 |
| Size | 12,926,029 bytes (12.9 MB) |
| User | `nonroot` |
| Binary | `/app` (static, `CGO_ENABLED=0`, `-trimpath`) |

## Conformance (appcheck, slot 0, one core settings, 2026-11-28)

```
statements per request: 2.000 (limit 6), rows per request: 51.0, transactions per request: 2.038, WAL bytes per request: 29.1 (read only)
conformance passed
label: read only, protocol: prepared
```

| Request | Statements |
|---|---|
| W1 `GET /healthz` | 0 |
| W2 `GET /api/notes?limit=50` | 2: `SELECT s.user_id, u.email FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.token = $1 AND current_timestamp < s.expiry` and `SELECT id, title, body, created_at, updated_at FROM notes WHERE user_id = $1 ORDER BY id LIMIT $2` |

The plan of the list query is a `Limit` over an `Index Scan using notes_user_id_id_idx`. The label is `read only`.

## What differs from a default app

- The app is a control, so it has no framework default to keep. Every choice above is the choice of the author.
- The app role is `postgres`, because the harness gives that URL. The mapping says `"app_role": null`.
