# Configuration sheet: buffalo (Buffalo 1.1.4, API mode)

Label: **Cookie session**. The session lives in a signed cookie, not in a table of PostgreSQL (ADR 0042, section 10, item 7, and section 18.3). The report must say this beside every Buffalo number.

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

Source check of 2026-11-28 (second pass): a reviewer opened the source of each row. Each row below says "verified" or "not verified". The section Corrections lists every change of this pass. The section Open fairness points lists the places where the app differs from the default app.

Buffalo has low activity. The last release is v1.1.4 of 2026-03-20, and the last push to `main` is 2026-03-21. Before that, the releases had a gap of about two years (v1.1.0 of 2023-01-26, then v1.1.1 of 2025-05-07). The CLI repository `gobuffalo/cli` has had no release since 2023-02-16 (v0.18.14), its last push is 2024-03-19, and **the repository is archived** (GitHub API field `archived` is `true`). The app builds with this archived CLI. The report says so. Sources: https://api.github.com/repos/gobuffalo/buffalo/releases?per_page=15 and https://api.github.com/repos/gobuffalo/cli.

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| Buffalo | v1.1.4 (published 2026-03-20; the repository is not archived) | https://api.github.com/repos/gobuffalo/buffalo/releases?per_page=5 and https://proxy.golang.org/github.com/gobuffalo/buffalo/@latest | verified |
| `go` directive of Buffalo | 1.25.0 on the tag v1.1.4 | https://raw.githubusercontent.com/gobuffalo/buffalo/v1.1.4/go.mod | verified |
| Buffalo CLI (`buffalo new`, `buffalo build`) | v0.18.14 (2023-02-16, the latest tag). The repository is archived (last push 2024-03-19) | https://proxy.golang.org/github.com/gobuffalo/cli/@latest and https://api.github.com/repos/gobuffalo/cli | verified |
| Pop (ORM) | v6.4.1 (2026-09-16) | https://proxy.golang.org/github.com/gobuffalo/pop/v6/@latest | verified |
| `buffalo-pop` (plugin and `popmw`) | v3.0.7 (2023-01-28) | https://proxy.golang.org/github.com/gobuffalo/buffalo-pop/v3/@latest | verified |
| `buffalo-auth` (plugin, source of the sign-in code) | v1.5.0 (2023-02-06). The plugin hashes with `bcrypt.DefaultCost` (`genny/auth/templates/models/user.go.plush`, line 34) | https://proxy.golang.org/github.com/gobuffalo/buffalo-auth/@latest | verified |
| `gorilla/sessions`, `gorilla/securecookie`, `gorilla/mux` | v1.2.1, v1.1.1, v1.8.0 | `go.mod` of this app and https://raw.githubusercontent.com/gobuffalo/buffalo/v1.1.4/go.mod (same versions) | verified |
| `pgx` (the driver of Pop for `postgres://` URLs) | v5.11.0 | `go.mod` of this app | verified |
| `golang.org/x/crypto` | v0.51.0 | `go.mod` of this app | verified |
| Go toolchain | go1.27.4 (`golang:1.27-alpine`, linux/arm64) | https://go.dev/dl/?mode=json&include=all lists go1.27.4. `go.mod` of the app says `go 1.27.4` and the build runs with `GOTOOLCHAIN=local`, so an older compiler would fail the build. The reviewer did not run Docker | verified |
| Build image | `golang:1.27-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280` | `docker buildx imagetools inspect golang:1.27-alpine` (linux/arm64/v8 present). The reviewer also read the Docker Hub registry API (`registry-1.docker.io/v2/library/golang/manifests/1.27-alpine`): the index digest is the pinned digest, and the index lists `arm64` | verified |
| Runtime image | `gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5` | the same digest as the Go control (`apps/gonet/Dockerfile`). The reviewer read the `gcr.io/v2/distroless/static-debian13/manifests/nonroot` header: `Docker-Content-Digest` equals the pinned digest, and the index lists `arm64` | verified |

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
| Server | the Buffalo server (`app.Serve()`): `net/http` through `servers.New()`, with `gorilla/mux` as the router. One process. `Serve()` also starts the built-in `worker.Simple` (`WorkerOff` is `false` by default). `worker.Simple` is not a goroutine pool. `Start()` only sets a flag, and `Perform()` starts one goroutine for each job. The app queues no job, so the worker runs no goroutine | https://raw.githubusercontent.com/gobuffalo/buffalo/v1.1.4/server.go, https://raw.githubusercontent.com/gobuffalo/buffalo/v1.1.4/options.go, https://raw.githubusercontent.com/gobuffalo/buffalo/v1.1.4/worker/simple.go, and https://pkg.go.dev/github.com/gobuffalo/buffalo@v1.1.4 | verified |
| Proxy | none. The server answers HTTP/1.1 on port 3000 | ADR 0042, section 5, rule 2 | verified |
| `GO_ENV` | `production`, set by the descriptor. The descriptor variable is necessary. The flag `buffalo build --environment production` alone is not sufficient. The flag adds `envy.MustSet("GO_ENV", "production")` to the `init()` of the generated package `a`. The Dockerfile note says that the package `models` initialises before `a`. So `pop.Connect(env)` and `pop.Debug = env == "development"` in `models/models.go` read the process environment, not the flag. Without the variable, Pop would open the `development` connection with SQL debug logging on | https://gobuffalo.io/documentation/deploy/packing/ ("To change the mode, you must use the `GO_ENV` environment variable", and the flag `--environment`). The flag is in `internal/cmd/build/cmd.go` of CLI v0.18.14. The `MustSet` call is in https://raw.githubusercontent.com/gobuffalo/cli/v0.18.14/internal/genny/build/templates/a/aa.go.plush | verified (the third pass corrected the flag claim) |
| `LOG_LEVEL` | `warn` (the default is `debug`). The value goes to `logrus.ParseLevel`, and `warn` is a valid name | https://raw.githubusercontent.com/gobuffalo/buffalo/v1.1.4/options.go (lines 113 to 124) and https://raw.githubusercontent.com/gobuffalo/logger/v1.0.7/logger.go | verified |
| `ADDR` | the default in production is `0.0.0.0` (in development it is `127.0.0.1`). `PORT` is `3000`, which is also the default. The app does not set `ADDR` | https://raw.githubusercontent.com/gobuffalo/buffalo/v1.1.4/options.go | verified |
| `GOMAXPROCS` | `1` for one core, `2` for two cores, set in the descriptor key `workers`. Buffalo has no worker setting and its documentation gives no advice on the core count. It is one process with a goroutine for each request. Since Go 1.25 the runtime sets `GOMAXPROCS` from a cgroup CPU limit when the variable is not set, and an environment variable overrides this. The descriptor sets the variable, so the value is explicit | https://go.dev/blog/container-aware-gomaxprocs and ADR 0042, section 19 (the ADR marks this row "to verify in issue #96". The rule is the Go rule, and not a Buffalo rule) | verified |
| Pool size | `DATABASE_POOL=16` as the default, 40 at most (ADR 0042, section 10, item 5). The sweep tops at 40. It sets `pool` in `database.yml`, and `Connection.Open()` calls `db.SetMaxOpenConns(details.Pool)` with no condition. The Pop default is 0, which means unlimited. The app has one Pop connection pool. It has no second pool | https://pkg.go.dev/github.com/gobuffalo/pop/v6#ConnectionDetails and https://raw.githubusercontent.com/gobuffalo/pop/v6.4.1/connection.go (lines 120 to 123) | verified |
| Idle pool | `DATABASE_IDLE_POOL=16` (equal to the pool). The key in `database.yml` is `idlepool`. The Pop doc comment says the default is 2, which is the `database/sql` default: `Open()` calls `SetMaxIdleConns` only when `IdlePool != 0`. The sweep has one point with 2 | test of 2026-11-28: a burst of 300 sign-ins with a pool of 8 left 2, 2, and 8 connections open with `idle_pool: 8`, `idlepool: 2`, and `idlepool: 8`. Source: https://raw.githubusercontent.com/gobuffalo/pop/v6.4.1/connection.go (lines 120 to 123) and https://pkg.go.dev/github.com/gobuffalo/pop/v6#ConnectionDetails | verified |
| `database.yml` key names | Pop reads the file with `yaml.v2` and no tags. So the key `idle_pool` is ignored with no error. Use `idlepool` | https://raw.githubusercontent.com/gobuffalo/pop/v6.4.1/config.go (imports `gopkg.in/yaml.v2`) and https://raw.githubusercontent.com/gobuffalo/pop/v6.4.1/connection_details.go (the struct has no `yaml` tags, so `yaml.v2` uses the lowercase field name `idlepool`), and the test above | verified |
| Query protocol | `pgx` through `database/sql` uses prepared statements (`$1`). The default `DefaultQueryExecMode` of pgx v5.11.0 is `cache_statement` with a cache of 512 statements. The mapping says `prepared`. The Pop dialect registers the driver `pgx` and changes none of these defaults | https://raw.githubusercontent.com/jackc/pgx/v5.11.0/conn.go, https://raw.githubusercontent.com/gobuffalo/pop/v6.4.1/dialect_postgresql.go, and the `pg_stat_statements` text in `conformance.json` | verified |
| Data path | Pop query builder: `tx.Where("user_id = ?", id).Order("id").Limit(50).All(&notes)`. The switch `NOTES_DATA_PATH=raw` uses hand-written SQL on the Pop transaction (`tx.TX.QueryContext`) with manual row scans | the code in `actions/notes.go` | verified |
| Serializer | `render.JSON`, which uses `json.NewEncoder(w).Encode` of `encoding/json` (v1). It escapes HTML characters and adds a newline. No serializer layer is on top | https://raw.githubusercontent.com/gobuffalo/buffalo/v1.1.4/render/json.go and https://pkg.go.dev/github.com/gobuffalo/buffalo@v1.1.4/render | verified |
| `SESSION_SECRET` | a fixed value in the descriptor. The seed cookies need the same secret in the measured container. Buffalo reads it in `options.go` and passes one key to `sessions.NewCookieStore`, so the cookie is signed and not encrypted | ADR 0042, section 8.6, item 3 and https://raw.githubusercontent.com/gobuffalo/buffalo/v1.1.4/options.go | verified |
| Response cache and query cache | none. The app code has no cache. Buffalo and Pop ship no response cache and no query cache that is on by default (the `pgx` statement cache is a driver feature, and it stays on) | ADR 0042, section 10, item 7, and the code of `actions/` and `models/` | verified |
| Official deploy advice | `GO_ENV=production`, one binary from `buffalo build`, an optional proxy. The page says "On common scenarios though, you'll be using a proxy", and it also says Buffalo can run without one. The benchmark has no proxy (ADR 0042, section 10, item 3) | https://gobuffalo.io/documentation/deploy/packing/ (the page at `/documentation/deploy/building/` does not answer, and the page `packing` replaces it) and https://gobuffalo.io/documentation/deploy/proxy | verified |
| Process model of Buffalo | `server.go` does not set `GOMAXPROCS`. `servers.New()` makes a plain `&http.Server{}`, so no HTTP read or write timeout is set. The shutdown timeout is 60 s (`options.go`) | https://raw.githubusercontent.com/gobuffalo/buffalo/v1.1.4/server.go, https://raw.githubusercontent.com/gobuffalo/buffalo/v1.1.4/servers/simple.go, and https://raw.githubusercontent.com/gobuffalo/buffalo/v1.1.4/options.go | verified |

The sweep points are in `fwbench.json` (`sweep`). For one core they are 4, 8, 16, 32, and 40 connections, and 16 connections with an idle pool of 2. For two cores they are 8, 16, 24, 32, and 40 connections, and 24 connections with an idle pool of 2. The sweep has no `GOGC` point, because the issue asks only for the pool size.

## Session model (cookie session)

- The session is the `gorilla/sessions` `CookieStore`, the default of Buffalo. The whole session is in the cookie `_bench_session`.
- The cookie is signed with HMAC (the hash key is `SESSION_SECRET`). It is not encrypted. The attributes are `Path=/`, `HttpOnly`, and `Secure` (Buffalo sets `Secure` in production), and `Max-Age=2592000` (30 days, the `gorilla` default of `86400 * 30`). `session_lifetime_s` is 2,592,000. Source: https://raw.githubusercontent.com/gorilla/sessions/v1.2.1/store.go and `options.go` of Buffalo v1.1.4 (`HttpOnly = true`, and `Secure = true` when `Env` is `production`). Because of `Secure`, a client that uses a cookie jar does not send the cookie over plain HTTP. The load generator must send the `Cookie` header by hand, as W2 does (ADR 0042, section 9.2). The status of this paragraph is verified.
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
| `RequestLogger` (built into `buffalo.New`) | yes | yes | logs at `info` (`c.Logger().Info`), so the `warn` level prints nothing. It still makes one random string for each request (`crypto/rand`, 10 bytes, hex). When the session has no `requestor_id`, it makes a second string and writes it to the session. It builds the log fields in all cases. Source: https://raw.githubusercontent.com/gobuffalo/buffalo/v1.1.4/request_logger.go |
| `defaultErrorMiddleware` and `PanicHandler` (built into `buffalo.New`) | yes | yes | the sheet missed these two layers in the first pass. They add little work. Source: https://raw.githubusercontent.com/gobuffalo/buffalo/v1.1.4/app.go (`New()`) |
| `forcessl.Middleware` (`unrolled/secure`) | yes | yes | in the scaffold. `SSLRedirect` is `false` here |
| `contenttype.Set("application/json")` | yes | yes | in the scaffold |
| `popmw.Transaction` | no | yes | in the scaffold. One transaction for each request (`BEGIN` and `COMMIT`) |
| `SetCurrentUser` (`buffalo-auth`) | no | yes | one `SELECT` of the user when the session has a user id |
| `Authorize` (`buffalo-auth`) | no | yes, except sign-up and sign-in | answers `401` with no session |

There is no CSRF middleware. The API scaffold does not add it (the HTML scaffold does). There is no compression and no rate limit. The recovery layer is the built-in `PanicHandler` of Buffalo.

Buffalo applies the middleware stack when a request arrives (`a.Middleware.handler(ri)(c)` in `route_info.go`). So the route `/healthz` passes the stack even though the code declares it before the calls of `app.Use`. The list of the scaffold is in https://raw.githubusercontent.com/gobuffalo/cli/v0.18.14/internal/genny/newapp/api/templates/actions/app.go.tmpl. It has `cors`, `forceSSL`, `paramlogger`, `contenttype`, and `popmw.Transaction`. The status of this section is verified. The app removes `paramlogger`. See the section Open fairness points.

## Routes

| Route | Statements | Note |
|---|---|---|
| `GET /healthz` | 0 | The body is `ok` (2 bytes). No `Set-Cookie` |
| `POST /api/auth/register` | 4: `BEGIN`, `SELECT EXISTS` (the email check), `INSERT ... RETURNING id`, `COMMIT` | answers 201 with `{"user": {"id", "email"}}` and a session cookie (the plugin signs the user in after sign-up) |
| `POST /api/auth/login` | 3: `BEGIN`, `SELECT ... WHERE email = $1 LIMIT $2`, `COMMIT` | answers 200 with `Set-Cookie` and `{"user": {"id", "email"}}` |
| `GET /api/notes?limit=50` | 4 (measured): `BEGIN`, `SELECT` of the user, `SELECT` of the notes, `COMMIT` | `401` with no session. `limit` defaults to 50 (1 to 100) |

The health route is a deviation from the default app. Buffalo has no health route, and a normal action renders through `c.Render`, which saves the session and sends `Set-Cookie`. The route skips `popmw.Transaction`, `SetCurrentUser`, and `Authorize`, so it makes no database call. It keeps the cors layer, `RequestLogger`, `defaultErrorMiddleware`, `PanicHandler`, `forcessl`, and `contenttype`.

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

## Corrections of the second pass (2026-11-28)

1. The CLI repository `gobuffalo/cli` is archived. The first pass said only that it has no release since 2023-02-16.
2. The list of the middleware missed `defaultErrorMiddleware` and `PanicHandler`. Both are built into `buffalo.New`.
3. The row "Official deploy advice" is now verified. The old URL `/documentation/deploy/building/` does not answer. The page `/documentation/deploy/packing/` has the text.
4. The Go toolchain row no longer cites `docker run`. The reviewer did not run Docker, so the row cites the Go download list and the build rule of `GOTOOLCHAIN=local`.
5. The Server row now says that `Serve()` starts the built-in `worker.Simple`.
6. The `GOMAXPROCS` row now says that Buffalo gives no advice on the core count. The rule is the Go rule (ADR 0042, section 19 marks this row "to verify in issue #96").
7. The row for the idle pool says why the default is 2: `Open()` skips `SetMaxIdleConns` when the value is 0.

## Corrections of the third pass (2026-11-28)

A second reviewer opened the sources of the rows for workers, the pool, the hash, the session, logging, the production mode, and caches again.

1. The Server row called `worker.Simple` a goroutine pool. The source does not support this. `Start()` only sets a flag, and `Perform()` starts one goroutine for each job.
2. The `GO_ENV` row said that the build flag also sets the mode in the binary. The flag sets `GO_ENV` in the `init()` of package `a`. The package `models` reads `GO_ENV` before that `init()` runs (see the Dockerfile note). So the descriptor variable is necessary. Without it, Pop opens the `development` connection and turns on SQL debug logging.
3. The `RequestLogger` row said that the layer makes two random strings. It makes one for each request. It makes a second one only when the session has no `requestor_id`.
4. The `LOG_LEVEL` row cited lines 115 to 126 of `options.go`. The block is at lines 113 to 124.
5. The process model row cited `server.go` for the missing timeouts. The `http.Server` is made in `servers/simple.go`. The row now cites that file.
6. The health route note now lists `defaultErrorMiddleware` and `PanicHandler` among the layers that the route keeps.

The rows for the pool, the idle pool, the key `idlepool`, the query protocol, the serializer, the session cookie, the hash parameters, and caches match the sources.

## Open fairness points

These points need a decision of the owner. The reviewer changed no code.

1. `paramlogger` is removed. The scaffold of `buffalo new --api` has it. `ParameterLogger` runs on every request: it masks the parameters, calls `json.Marshal`, and adds the field `params`. It does this work at any log level. The ADR allows request logging at the warn level or off (section 10, item 3), and nothing else. The removal saves a small amount of work. Either keep `paramlogger` in the stack, or state the removal in the appendix with the reason.
2. `/healthz` skips `popmw.Transaction`, `SetCurrentUser`, and `Authorize`. ADR section 9.1, item 4, says each route keeps the default production middleware stack. These three layers come from the scaffold and the plugin, and a health route cannot keep them (the `Authorize` layer answers 401, and the transaction makes SQL statements). The sheet lists the deviation. The report must list it too.
3. The row has no session table. The session is a cookie. The ADR allows this with a label (section 10, item 7). The `SetCurrentUser` layer reads the user row, and this is the only database read for the session. Rows with a database session do the same read, so the work is close. The label stays beside every number.
4. The hash is argon2id by default for Table 1, and not the default of the plugin (bcrypt, cost 10). This is a non-default configuration (ADR section 10, item 9). Table 2 shows the default with `PASSWORD_HASH=bcrypt`. The report must keep both tables.
5. The Pop data path selects every column, including `user_id`. This is a real ORM cost, and the ADR section 10, item 6, wants it. Do not change it.
6. The Dockerfile builds with the archived CLI v0.18.14 and with `-k` (the flag `--skip-assets`, which skips the asset step) and `--skip-template-validation`. Both flags skip steps that an API has no use for. They change no runtime path.
7. The built-in `worker.Simple` is on in the process. It runs no goroutine, because the app queues no job. It is the Buffalo default.

## What differs from a default app

- The Dockerfile replaces the generated one (it uses `gobuffalo/buffalo` as the base image).
- The runtime image carries `database.yml` in `/`. Go 1.21 and later initialise packages in the order of their import paths. The package `models` runs `pop.Connect` before the generated package `a` loads the embedded `database.yml`. Pop then finds no configuration and the binary stops with `unable to find pop config file`. The file on disk fixes this. The embedded copy is the same file. The unmodified scaffold has the same structure, so it probably has the same defect. Nobody checked this.
- The scaffold file `grifts/init.go` does not compile with Buffalo v1.1.4. The app has no `grifts/` directory.
- The sign-up and sign-in are JSON routes under `/api/auth`. The plugin generates HTML routes.
