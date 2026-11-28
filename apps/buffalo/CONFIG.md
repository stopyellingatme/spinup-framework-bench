# Configuration sheet: buffalo (Buffalo 1.1.4, API mode)

Label: **Cookie session**. The session lives in a signed cookie, not in a table of PostgreSQL (ADR 0042, section 10, item 7, and section 18.3). The report must say this beside every Buffalo number.

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

Buffalo has low activity. The last release is v1.1.4 of 2026-03-20, and the last push to `main` is 2026-03-21. Before that, the releases had a gap of about two years (the CLI repository has had no release since 2023-02-16). The report says so.

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| Buffalo | v1.1.4 (published 2026-03-20; the repository is not archived) | https://api.github.com/repos/gobuffalo/buffalo/releases?per_page=5 and https://proxy.golang.org/github.com/gobuffalo/buffalo/@latest | verified |
| `go` directive of Buffalo | 1.25.0 on the tag v1.1.4 | https://raw.githubusercontent.com/gobuffalo/buffalo/v1.1.4/go.mod | verified |
| Buffalo CLI (`buffalo new`, `buffalo build`) | v0.18.14 (2023-02-16, the latest tag) | https://proxy.golang.org/github.com/gobuffalo/cli/@latest | verified |
| Pop (ORM) | v6.4.1 (2026-09-16) | https://proxy.golang.org/github.com/gobuffalo/pop/v6/@latest | verified |
| `buffalo-pop` (plugin and `popmw`) | v3.0.7 | https://proxy.golang.org/github.com/gobuffalo/buffalo-pop/v3/@latest | verified |
| `buffalo-auth` (plugin, source of the sign-in code) | v1.5.0 (2023-02-06) | https://proxy.golang.org/github.com/gobuffalo/buffalo-auth/@latest | verified |
| `gorilla/sessions`, `gorilla/securecookie`, `gorilla/mux` | v1.2.1, v1.1.1, v1.8.0 | `go.mod` of this app | verified |
| `pgx` (the driver of Pop for `postgres://` URLs) | v5.11.0 | `go.mod` of this app | verified |
| `golang.org/x/crypto` | v0.51.0 | `go.mod` of this app | verified |
| Go toolchain | go1.27.4 (`golang:1.27-alpine`, linux/arm64) | `docker run golang:1.27-alpine go version` | verified |
| Build image | `golang:1.27-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280` | `docker buildx imagetools inspect golang:1.27-alpine` (linux/arm64/v8 present) | verified |
| Runtime image | `gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5` | the same digest as the Go control (`apps/gonet`) | verified |

Go 1.27 differs from the issue, which names `golang:1.25-alpine`. The Go control and spinup use Go 1.27. The same toolchain keeps the compiler out of the comparison. Buffalo compiles and passes the check with Go 1.27.4.

## How the app came from the scaffold

1. `buffalo new bench --api --db-type postgres --skip-docker --vcs none` (CLI v0.18.14).
2. `buffalo plugins` finds `buffalo-auth` and `buffalo-pop` on the path. `buffalo g auth` made the user model, `actions/auth.go`, and `actions/users.go`. `buffalo g resource notes title body:text user_id:int --skip-templates` made the note model. The generator `g resource` has no `--api` flag. The flag `--skip-templates` is the nearest one.
3. The generated code renders HTML, redirects, uses UUID ids, and uses bcrypt. The edits below changed it to JSON, `bigint` ids, and the settings of the benchmark.

| Change from the scaffold | Reason |
|---|---|
| `SessionStore: sessions.Null{}` removed | The API scaffold has no session. Sign-in needs one. Buffalo then uses its default store (`gorilla` `CookieStore`) |
| `forcessl` kept with `SSLRedirect: false` | The scaffold redirects every request in production. The benchmark has no TLS (ADR 0042, section 10, item 3) |
| `paramlogger` removed | The issue asks for it. The param logger is request logging. Logging is at the `warn` level |
| `translations()` and the `locales` package removed | The API scaffold never calls them |
| `grifts/` removed, `with_grifts = false` | The scaffold file `grifts/init.go` calls `buffalo.Grifts`, which v1.1.4 no longer has. The package does not compile |
| `GET /healthz` added | Buffalo has no health route. See the section Routes |
| Migrations written in SQL, not in `fizz` | The tables need `bigint GENERATED ... AS IDENTITY` and `timestamptz` (ADR 0042, section 8.6). `fizz` makes `uuid` ids and `timestamp` columns. Pop runs both kinds with `bin/app migrate` |
| The resource action `List` replaced | The generated action calls `PaginateFromParams`, which adds a `COUNT` query. The new action uses `Limit`, so the route runs one `SELECT` |
| Authorize and SetCurrentUser answer `401` JSON | The generated code redirects to an HTML sign-in page |
| Password hash set by `PASSWORD_HASH` | See the section Password hash |
| `database.yml` gets `pool` and `idlepool` | See the section Settings |

## Settings

| Setting | Value | Source | Verified |
|---|---|---|---|
| Server | the Buffalo server (`app.Serve()`): `net/http` with `gorilla/mux`. One process | https://pkg.go.dev/github.com/gobuffalo/buffalo@v1.1.4 and `server.go` of the tag | verified |
| Proxy | none. The server answers HTTP/1.1 on port 3000 | ADR 0042, section 5, rule 2 | verified |
| `GO_ENV` | `production` (the `buffalo build --environment production` flag also sets it in the binary) | https://pkg.go.dev/github.com/gobuffalo/buffalo@v1.1.4#Options | verified |
| `LOG_LEVEL` | `warn` (the default is `debug`) | `options.go` of the tag v1.1.4 | verified |
| `ADDR` | the default in production is `0.0.0.0`. `PORT` is `3000` | `options.go` of the tag v1.1.4 | verified |
| `GOMAXPROCS` | `1` for one core, `2` for two cores, set in the descriptor key `workers`. Buffalo has no worker setting. It is one process with a goroutine for each request | https://go.dev/blog/container-aware-gomaxprocs and ADR 0042, section 19 | verified |
| Pool size | `DATABASE_POOL=16` as the default, 40 at most (ADR 0042, section 10, item 5). It sets `pool` in `database.yml` (`SetMaxOpenConns`). The Pop default is 0, which means unlimited | https://pkg.go.dev/github.com/gobuffalo/pop/v6#ConnectionDetails | verified |
| Idle pool | `DATABASE_IDLE_POOL=16` (equal to the pool). The key in `database.yml` is `idlepool`. The Pop default is 2 (`database/sql`). The sweep has one point with 2 | test of 2026-11-28: a burst of 300 sign-ins with a pool of 8 left 2, 2, and 8 connections open with `idle_pool: 8`, `idlepool: 2`, and `idlepool: 8` | verified |
| `database.yml` key names | Pop reads the file with `yaml.v2` and no tags. So the key `idle_pool` is ignored with no error. Use `idlepool` | `config.go` and `connection_details.go` of Pop v6.4.1, and the test above | verified |
| Query protocol | `pgx` through `database/sql` uses prepared statements (`$1`). The mapping says `prepared` | the `pg_stat_statements` text in `conformance.json` | verified |
| Data path | Pop query builder: `tx.Where("user_id = ?", id).Order("id").Limit(50).All(&notes)`. The switch `NOTES_DATA_PATH=raw` uses hand-written SQL on the Pop transaction (`tx.TX.QueryContext`) with manual row scans | the code in `actions/notes.go` | verified |
| Serializer | `render.JSON`, which uses `encoding/json` (v1) | https://pkg.go.dev/github.com/gobuffalo/buffalo@v1.1.4/render | verified |
| `SESSION_SECRET` | a fixed value in the descriptor. The seed cookies need the same secret in the measured container | ADR 0042, section 8.6, item 3 | verified |
| Response cache and query cache | none | ADR 0042, section 10, item 7 | verified |
| Official deploy advice | `GO_ENV=production`, one binary from `buffalo build`, an optional proxy | https://gobuffalo.io/documentation/deploy/building/ | not verified (the page was not fetched. The research gave a summary only) |
| Process model of Buffalo | `server.go` does not set `GOMAXPROCS` | `server.go` of the tag v1.1.4 | verified |

The sweep points are in `fwbench.json` (`sweep`). For one core they are 4, 8, 16, 32, and 40 connections, and 16 connections with an idle pool of 2. For two cores they are 8, 16, 24, 32, and 40 connections, and 24 connections with an idle pool of 2. The sweep has no `GOGC` point, because the issue asks only for the pool size.

## Session model (cookie session)

- The session is the `gorilla/sessions` `CookieStore`, the default of Buffalo. The whole session is in the cookie `_bench_session`.
- The cookie is signed with HMAC (the hash key is `SESSION_SECRET`). It is not encrypted. The attributes are `Path=/`, `HttpOnly`, and `Secure` (Buffalo sets `Secure` in production), and `Max-Age=2592000` (30 days, the `gorilla` default). `session_lifetime_s` is 2,592,000.
- The cookie holds `current_user_id` and `requestor_id` (the built-in `RequestLogger` adds a random value).
- A request does not read a session table. The plugin `buffalo-auth` loads the user row for each request (`SetCurrentUser`), so the list request has one query for the user. This is the default behaviour of the plugin. It is not a session lookup.
- Every rendered response saves the session, so it carries a `Set-Cookie` header. This is a cost of the default store. The health route writes the response directly, so it sends none.
- Sign-out clears the cookie. A stolen cookie works until it expires, because the server keeps no session state. This is a feature difference, and the report says so.

## Password hash

| Item | Value |
|---|---|
| Library | `golang.org/x/crypto/argon2` v0.51.0 (`argon2.IDKey`), the default of this descriptor (`PASSWORD_HASH=argon2id`, Table 1) |
| Backend | pure Go. The library has assembly for the BLAMKA step on amd64 only. The arm64 build uses the generic Go code |
| Parameters | argon2id, `m=65536` KiB, `t=3`, `p=4`, 16-byte salt, 32-byte key (the spinup defaults). The PHC string is `$argon2id$v=19$m=65536,t=3,p=4$<salt>$<key>` |
| Table 2 | `PASSWORD_HASH=bcrypt` gives `bcrypt` with `bcrypt.DefaultCost` (10). This is the hash of the plugin `buffalo-auth` |
| Parallelism | `argon2.IDKey` uses `p` goroutines. They share the cores that `GOMAXPROCS` allows |
| Not done | A limit on parallel hashes. The app hashes with no limit |

An unknown email verifies a dummy hash, so the time equals the time of a real check. The check reads the algorithm from the prefix of the stored hash.

## Middleware that the routes pass

The list in order, from the outside to the inside:

| Layer | Route `/healthz` | Routes `/api/*` | Note |
|---|---|---|---|
| `cors.Default().Handler` (PreWare, `rs/cors`) | yes | yes | in the scaffold. Adds `Vary: Origin` |
| `RequestLogger` (built into `buffalo.New`) | yes | yes | logs at `info`, so the `warn` level prints nothing. It still builds the request id and the fields |
| `forcessl.Middleware` (`unrolled/secure`) | yes | yes | in the scaffold. `SSLRedirect` is `false` here |
| `contenttype.Set("application/json")` | yes | yes | in the scaffold |
| `popmw.Transaction` | no | yes | in the scaffold. One transaction for each request (`BEGIN` and `COMMIT`) |
| `SetCurrentUser` (`buffalo-auth`) | no | yes | one `SELECT` of the user when the session has a user id |
| `Authorize` (`buffalo-auth`) | no | yes, except sign-up and sign-in | answers `401` with no session |

There is no CSRF middleware. The API scaffold does not add it (the HTML scaffold does). There is no compression, rate limit, or recovery layer beyond the built-in error handler of Buffalo.

## Routes

| Route | Statements | Note |
|---|---|---|
| `GET /healthz` | 0 | The body is `ok` (2 bytes). No `Set-Cookie` |
| `POST /api/auth/register` | 4: `BEGIN`, `SELECT EXISTS` (the email check), `INSERT ... RETURNING id`, `COMMIT` | answers 201 with `{"user": {"id", "email"}}` and a session cookie (the plugin signs the user in after sign-up) |
| `POST /api/auth/login` | 3: `BEGIN`, `SELECT ... WHERE email = $1 LIMIT $2`, `COMMIT` | answers 200 with `Set-Cookie` and `{"user": {"id", "email"}}` |
| `GET /api/notes?limit=50` | 4 (measured): `BEGIN`, `SELECT` of the user, `SELECT` of the notes, `COMMIT` | `401` with no session. `limit` defaults to 50 (1 to 100) |

The health route is a deviation from the default app. Buffalo has no health route, and a normal action renders through `c.Render`, which saves the session and sends `Set-Cookie`. The route skips `popmw.Transaction`, `SetCurrentUser`, and `Authorize`, so it makes no database call. It keeps the cors layer, `RequestLogger`, `forcessl`, and `contenttype`.

## Image

| Item | Value |
|---|---|
| Tag | `fwbench-app-buffalo:1` |
| Architecture | linux/arm64 |
| Size | 19,873,618 bytes (19.9 MB) |
| User | `nonroot` |
| Binary | `/app` (static, `CGO_ENABLED=0`, built by `buffalo build --environment production`) |
| Commands | no argument starts the server. `migrate` runs the embedded migrations |

The binary prints a build time in `version`. The build time changes with each build.

## Conformance (appcheck, slot 1, one core settings, 2026-11-28)

```
statements per request: 4.000 (limit 6), rows per request: 51.0, transactions per request: 0.527, WAL bytes per request: 0.1 (read only)
conformance passed
label: read only, protocol: prepared
```

The transaction count changed between runs (1.02, 1.03, and 0.53). The statement count stayed at 4.000. The cause is probably the delay of the statistics of PostgreSQL, because each request makes one `BEGIN` and one `COMMIT` in `pg_stat_statements`. Nobody checked this.

| Request | Statements |
|---|---|
| W1 `GET /healthz` | 0 |
| W2 `GET /api/notes?limit=50` | 4: `begin`, `SELECT users.created_at, users.email, users.id, users.password_hash, users.updated_at FROM users AS users WHERE users.id = $1 LIMIT 1`, `SELECT notes.body, notes.created_at, notes.id, notes.title, notes.updated_at, notes.user_id FROM notes AS notes WHERE user_id = $1 ORDER BY id LIMIT 50`, `commit` |

The plan of the list query is a `Limit` over an `Index Scan using notes_user_id_id_idx`. The label is `read only`. The list query selects the column `user_id`, which the neutral query does not need. Pop selects every column of the model. This is a real cost of the ORM. The raw switch (`NOTES_DATA_PATH=raw`) selects five columns and passed the same check.

## What differs from a default app

- The Dockerfile replaces the generated one (it uses `gobuffalo/buffalo` as the base image).
- The runtime image carries `database.yml` in `/`. Go 1.21 and later initialise packages in the order of their import paths. The package `models` runs `pop.Connect` before the generated package `a` loads the embedded `database.yml`. Pop then finds no configuration and the binary stops with `unable to find pop config file`. The file on disk fixes this. The embedded copy is the same file. The unmodified scaffold has the same structure, so it probably has the same defect. Nobody checked this.
- The scaffold file `grifts/init.go` does not compile with Buffalo v1.1.4. The app has no `grifts/` directory.
- The sign-up and sign-in are JSON routes under `/api/auth`. The plugin generates HTML routes.
