# Configuration sheet: gonet (Go control)

Label: **Control (hand-written)**. This row is not a framework. It shows what Go and PostgreSQL do with no framework. The report must not claim the cost of the spinup kit from this row, unless a profile supports the claim (ADR 0042, section 10, item 15).

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet. The source check of 2026-11-28 is done. Its corrections are in the section "Corrections of the source check" at the end of this sheet.

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| Go toolchain and `net/http` | go1.27.4 (`golang:1.27-alpine`, linux/arm64) | https://go.dev/dl/?mode=json (go1.27.4 is the newest stable release) and https://raw.githubusercontent.com/docker-library/official-images/master/library/golang (`1.27.4-alpine`, `1.27-alpine`, with `arm64v8`) | verified |
| `github.com/jackc/pgx/v5` | v5.13.0 | https://proxy.golang.org/github.com/jackc/pgx/v5/@latest (published 2026-11-11, and `go.mod` pins this version) | verified |
| `golang.org/x/crypto` | v0.59.0 | https://proxy.golang.org/golang.org/x/crypto/@latest (published 2026-11-11, and `go.mod` pins this version) | verified |
| Build image | `golang:1.27-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280` | https://hub.docker.com/v2/repositories/library/golang/tags/1.27-alpine (the tag digest is equal, `linux/arm64/v8` is present) | verified |
| Runtime image | `gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5` | https://gcr.io/v2/distroless/static-debian13/manifests/nonroot (the index digest is equal, `linux/arm64/v8` is present) | verified |

Spinup uses Go 1.27.x. The control uses the same minor version. The spinup pin of the build image is an older digest of the same tag (`internal/stackversions/stackversions.yaml`), so the patch version can differ.

## Settings

| Setting | Value | Source | Verified |
|---|---|---|---|
| Server | `net/http` `http.Server` with `ServeMux` and method patterns | https://pkg.go.dev/net/http#ServeMux (a pattern can start with a method, as in `GET /path`) | verified |
| Proxy | none. The server answers HTTP/1.1 on port 8080 | ADR 0042, section 5, rule 2 | verified |
| `GOMAXPROCS` | `1` for one core, `2` for two cores, set in the descriptor key `workers` | https://pkg.go.dev/runtime (the variable sets the value, and the default uses the affinity mask and the cgroup quota), https://go.dev/blog/container-aware-gomaxprocs (the new defaults apply only if `GOMAXPROCS` is not set), and ADR 0042, section 19 | verified |
| `GOGC` | `100` (the Go default). The sweep uses `200` in one point for each core count | https://pkg.go.dev/runtime ("The default is GOGC=100") | verified |
| `GOMEMLIMIT` | `off` (the Go default, which is `math.MaxInt64`) | https://pkg.go.dev/runtime ("The default setting is math.MaxInt64, which effectively disables the memory limit") | verified |
| Pool library | `pgxpool` | https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool | verified |
| Pool size | `DATABASE_MAX_CONNS=16` as the default, 40 at most (ADR 0042, section 10, item 5). The app refuses a value above 40. The pgxpool default is the greater of 4 and `runtime.NumCPU()`. The app does not read the CPU count, so the descriptor sets the number | https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool#Config ("The default is the greater of 4 or runtime.NumCPU()") | verified |
| Query protocol | pgx default `QueryExecModeCacheStatement` (prepared statements). The mapping says `prepared` | https://pkg.go.dev/github.com/jackc/pgx/v5#ConnConfig ("By default pgx uses the extended protocol and automatically prepares and caches prepared statements") | verified |
| `ReadHeaderTimeout` | 10 s | https://pkg.go.dev/net/http#Server (the default is zero, which means no timeout when `ReadTimeout` is zero) | not verified (a choice of the author, no official source gives this value, and it has no effect on the hot path. The spinup kit uses 5 s in `kit/app/app.go`) |
| `IdleTimeout` | 120 s | https://pkg.go.dev/net/http#Server (the default is zero, which falls back to `ReadTimeout`, then no timeout) | not verified (a choice of the author, no official source gives this value, and it has no effect on the hot path. The spinup kit also uses 120 s in `kit/app/app.go`) |
| `ReadTimeout`, `WriteTimeout` | not set (zero, no timeout). The spinup kit sets 30 s and a request timeout | https://pkg.go.dev/net/http#Server | verified (the zero value is the documented default) |
| Logging | `log` to stderr for errors only. No request log | ADR 0042, section 10, item 3 (request logging stays at the warn level or off) | verified (code check of `main.go`: only `log.Printf` on an error path) |
| Session lifetime | 7 days, absolute (the spinup value) | `kit/auth/auth.go` `DefaultLifetime = 7 * 24 * time.Hour` in the spinup repository | verified (spinup repository file, not an official web page) |
| Cookie | name `session`, `HttpOnly`, `Path=/`, `SameSite=Lax`, no `Secure` (the benchmark uses HTTP with no TLS) | `kit/auth/auth.go` in the spinup repository (`CookieName`, `HttpOnly`, `Path`, `SameSite`). The kit default is `Secure: true`, and `WithSecureCookie(false)` turns it off | verified (spinup repository file. The spinup row must turn `Secure` off for the same hot path) |
| Response cache and query cache | none | ADR 0042, section 10, item 7 | verified (code check: no cache in `main.go`) |

The sweep points are in `fwbench.json` (`sweep`). For one core they are 4, 8, 16, 32, and 40 connections, and 16 connections with `GOGC=200`. For two cores they are 8, 16, 24, 32, and 40 connections, and 24 connections with `GOGC=200`. Each core count has 6 points, as ADR section 16 item 1 requires.

## Session and authentication (hand-written)

Go has no built-in authentication. The app has its own small session layer. The design follows spinup, as the issue asks.

- Tables: `users` (the spinup columns), `sessions` (the scs pgxstore layout `token`, `data`, `expiry`, plus `user_id`), and `notes` (ADR 0042, section 8.6). The migration command `migrate` creates them. The mapping says `"schema": "framework"`.
- The cookie holds a random token of 32 bytes (base64url). The `sessions.token` column holds the SHA-256 of the token in lower-case hex. scs with `HashTokenInStore` stores the SHA-256 as unpadded base64url, so the encoding differs. The cost is the same, and the text is 64 characters instead of 43.
- A request with a session reads the session and its user in one query (a join of `sessions` and `users`). No session cache exists.
- A sign-in inserts one session row. A request never writes.
- Not done, because the route set is small: the cleanup of expired sessions, the lockout of failed logins, the rate limit, and CSRF protection. The sign-in and the sign-up are the only routes that change state, and the benchmark does not measure the lockout.
- Not done: a limit on parallel hashes. The control hashes with no limit. The spinup kit runs at most `max(1, GOMAXPROCS/10)` hashes at the same time. At 1 and 2 cores that is 1 hash. At most 4 more logins wait, for at most 2 s (`DefaultHashQueue`, `DefaultHashWait` in `kit/auth/auth.go`). A login that finds the queue full gets 503. In W3 run (b) with 8 connections, the control runs 8 hashes in parallel, and spinup can answer some logins with 503. The report must state this difference beside the W3 numbers.
- Not done: the response header `Content-Security-Policy`, the rate-limit check, the CSRF check, and the auth version check of the spinup kit (`Middleware` in `kit/auth/auth.go`). Spinup reads the role and the auth version in the same session query, so the check adds no statement. Spinup also decodes the scs session data on each request. The control stores empty session data and decodes nothing. These items make the control do less CPU work than spinup on each request.

## Password hash

| Item | Value |
|---|---|
| Library | `golang.org/x/crypto/argon2` v0.59.0 (`argon2.IDKey`) |
| Backend | pure Go on arm64. The library has assembly for the BLAMKA step on amd64 and on loong64 only (`blamka_amd64.s` and `blamka_loong64.s` in v0.59.0). The arm64 build uses the generic Go code. The report notes that hash code differs by architecture |
| Parameters | argon2id, `m=65536` KiB, `t=3`, `p=4`, 16-byte salt, 32-byte key (the spinup defaults, RFC 9106 second recommended option) |
| Format | the PHC string `$argon2id$v=19$m=65536,t=3,p=4$<salt>$<key>` |
| Parallelism | `argon2.IDKey` uses `p` goroutines for the lanes. They share the cores that `GOMAXPROCS` allows |
| Source | https://pkg.go.dev/golang.org/x/crypto/argon2 (the second option is `time=3`, `memory=64*1024`, `threads=4`) and https://datatracker.ietf.org/doc/html/rfc9106#section-4 (second option: t=3, p=4, m=2^16, 128-bit salt, 256-bit tag). Verified |

An unknown email verifies a dummy hash, so the time equals the time of a real check. The dummy hash is made once at start. Spinup uses a fixed dummy hash string, so the start of the control takes one more hash time.

## Middleware that the routes pass

None. `ServeMux` calls the handler. There is no recovery, request id, logging, compression, or CORS layer. `net/http` itself recovers a panic of a handler for each connection.

## Routes

| Route | Statements | Note |
|---|---|---|
| `GET /healthz` | 0 | The body is `ok`. No `Set-Cookie` |
| `POST /api/auth/register` | 1 | answers 201 with `{"user": {"id", "email"}}` |
| `POST /api/auth/login` | 2 (one select, one insert) | answers 200 with `Set-Cookie` and `{"user": {"id", "email"}}` |
| `GET /api/notes?limit=50` | 2 | 401 with no valid session. `limit` defaults to 50 (1 to 100). The answer is `{items}` with no `total` |

## Image

| Item | Value | Verified |
|---|---|---|
| Tag | `fwbench-app-gonet:1` | verified (`Dockerfile` comment and `fwbench.json`) |
| Architecture | linux/arm64 | verified for the base images (both digests have `linux/arm64/v8`). The built image was not inspected in this check |
| Size | 12,926,029 bytes (12.9 MB) | not verified (a local measure. The check ran no Docker command, so it could not read the size) |
| User | `nonroot` | verified (`USER nonroot` in the `Dockerfile`, and the `nonroot` tag) |
| Binary | `/app` (static, `CGO_ENABLED=0`, `-trimpath`, `-ldflags "-s -w"`) | verified (`Dockerfile`) |

## Conformance (appcheck, slot 0, one core settings, 2026-11-28)

The block below is the output of the harness. This source check did not run it again, because the check runs no Docker command.

```
statements per request: 2.000 (limit 6), rows per request: 51.0, transactions per request: 2.038, WAL bytes per request: 29.1 (read only)
conformance passed
label: read only, protocol: prepared
```

| Request | Statements |
|---|---|
| W1 `GET /healthz` | 0 |
| W2 `GET /api/notes?limit=50` | 2: `SELECT s.user_id, u.email FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.token = $1 AND current_timestamp < s.expiry` and `SELECT id, title, body, created_at, updated_at FROM notes WHERE user_id = $1 ORDER BY id LIMIT $2` |

The two queries match the code in `main.go`. The plan of the list query is a `Limit` over an `Index Scan using notes_user_id_id_idx`. The label is `read only`.

## What differs from a default app

- The app is a control, so it has no framework default to keep. Every choice above is the choice of the author.
- The app role is `postgres`, because the harness gives that URL. The mapping says `"app_role": null`.

## Corrections of the source check (2026-11-28)

1. The session token hash is lower-case hex of SHA-256. The scs library (v2.9.0, `hashToken` in `data.go`) stores unpadded base64url. The old text said "in hex, as scs does". The text now states the difference.
2. The assembly of argon2 exists for amd64 and for loong64. The old text said amd64 only. The arm64 statement is unchanged and correct.
3. `GOGC` and `GOMEMLIMIT` defaults are documented in https://pkg.go.dev/runtime. The page https://go.dev/doc/gc-guide does not state them, so the source changed.
4. The `GOMAXPROCS` source now includes https://pkg.go.dev/runtime. The Go blog covers the cgroup quota and does not describe cpuset. The runtime page names the affinity mask, which a cpuset sets. The harness still sets the value by hand, as ADR section 4 item 4 requires.
5. The logging row cited "no source". It now cites ADR 0042, section 10, item 3.
6. The pool default text said `max(4, NumCPU)`. The page says "the greater of 4 or runtime.NumCPU()". The meaning is the same.
7. The cookie row now states that the kit default is `Secure: true`. The spinup row must turn it off to match.
8. The `ReadTimeout` and `WriteTimeout` row is new. The control sets no value. The spinup kit sets 30 s and a request timeout.
9. The image size and the conformance output stay as the harness reported them, because the check could not run Docker.
10. Second check (2026-11-28). The `ReadHeaderTimeout` row now names the kit value of 5 s. The old text did not say that it differs.
11. Second check. The text "the user lookup of auth versions" was not correct. The kit reads the auth version in the session query (`sessionUser` in `kit/auth/auth.go`), so no extra lookup runs. The text now names the real extra work: the middleware checks and the decode of the session data.
12. Second check. The hash limit text now gives the kit numbers. At 1 and 2 cores the kit runs one hash at a time, so W3 run (b) is not the same between the control and spinup.
