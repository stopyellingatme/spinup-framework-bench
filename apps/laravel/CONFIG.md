# Configuration sheet: laravel (Laravel 13.44.1 with Octane 2.26.0 on FrankenPHP 1.14.0)

Label: `writes on each request` (from the conformance run). Tier 1, headline data path: Eloquent.

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

## Review of 2026-11-28

A reviewer checked every row against the official page and the code of the app. The checks that need Docker (`php -i`, the log line about HTTP/2, the image ID, the thread counts, the statement counts) were not run again. The sheet marks them.

Corrections:
- The global middleware list missed `ValidatePathEncoding`. It is added in the section "Middleware that the routes pass". The `middleware` key of `fwbench.json` now has it too, as the first global middleware (fixed on 2026-11-28, no change of behavior). The order comes from `getGlobalMiddleware` in `src/Illuminate/Foundation/Configuration/Middleware.php` of v13.44.1 (GitHub tag and the vendor copy in the image).
- The row "Query protocol" named the wrong source. `PostgresConnector` overrides the options of `Connector`, so Laravel does not set `PDO::ATTR_EMULATE_PREPARES` for pgsql. The effect is the same (native prepared statements). The text in `mapping.json` notes has the same wrong reason.
- The row "Autoloader" had a dead anchor. The Laravel 13 docs no longer have an autoloader section. The row now cites the Composer docs.
- The row "Connections" said "Laravel has no pool". No page says it, so the text is removed.
- The password hash source is the file `config/hashing.php`, not the docs page. The docs page shows other example values.
- The row "`GOMAXPROCS`" stays "not verified" (the reason is in the row).

Second review of 2026-11-28 (the rows for workers, the pool, the hash, the session, logging, the production mode, and the caches). The reviewer opened the sources again: `config/hashing.php` and `PostgresConnector.php` of framework v13.44.1, `StartFrankenPhpCommand.php`, the Caddyfile stub, `bin/frankenphp-worker.php`, and `InteractsWithServers.php` of Octane v2.26.0, the Octane, session, and logging docs of 13.x, and the PHP manual. These sources support the rows, with two exceptions and one added source:
- The row "Logging": `LOG_LEVEL=error` is not a default, and it drops warning lines. ADR 0042, section 9.1, item 4 allows only the removal of logs below the warn level. The row now says so.
- The sweep point `w16` for 2 cores is outside the range of ADR 0042, section 19 (2, 4, and 8). The paragraph after the settings table now says so.
- The row "`--max-requests`" now also cites the Octane worker file, which reads `MAX_REQUESTS`.

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| laravel/framework | v13.44.1 (GitHub release 2026-11-24, Packagist 2026-11-24) | https://github.com/laravel/framework/releases/tag/v13.44.1 and https://repo.packagist.org/p2/laravel/framework.json | verified |
| laravel/octane | v2.26.0 (GitHub release 2026-11-24, Packagist 2026-11-18) | https://github.com/laravel/octane/releases/tag/v2.26.0 and https://repo.packagist.org/p2/laravel/octane.json | verified |
| laravel/laravel (skeleton) | v13.11.0 (Packagist 2026-09-30) | https://repo.packagist.org/p2/laravel/laravel.json | verified |
| FrankenPHP | v1.14.0 (GitHub release 2026-11-21), Caddy v2.11.9. Octane needs 1.13.2 or newer | https://github.com/php/frankenphp/releases/tag/v1.14.0, https://github.com/php/frankenphp/blob/v1.14.0/caddy/go.mod (Caddy v2.11.9), and `$requiredFrankenPhpVersion = '1.13.2'` in https://github.com/laravel/octane/blob/v2.26.0/src/Commands/Concerns/InstallsFrankenPhpDependencies.php | verified |
| PHP | 8.5.13 ZTS (Laravel 13 supports PHP 8.3 to 8.5) | The Docker Hub tag `1.14.0-php8.5.13-trixie` has the same digest as `1-php8.5-trixie` (https://hub.docker.com/v2/repositories/dunglas/frankenphp/tags/1.14.0-php8.5.13-trixie). The base image builds PHP with `--enable-zts` (https://github.com/docker-library/php/blob/master/8.5/trixie/zts/Dockerfile). FrankenPHP needs ZTS (https://github.com/php/frankenphp/blob/v1.14.0/docs/performance.md). Laravel 13 needs PHP 8.3 or newer (https://laravel.com/docs/13.x/deployment#laravel-php-requirements). The release notes page was not opened: the Packagist `require.php` of framework v13.44.1 is `^8.3` | verified |
| Base image | `dunglas/frankenphp:1-php8.5-trixie@sha256:b8e0919047838ea32771ef573d74df9a9128de1e908a999366e26c11bc6e7ba4` (the image index, linux/arm64 present) | https://hub.docker.com/v2/repositories/dunglas/frankenphp/tags/1-php8.5-trixie (digest `sha256:b8e09190...`, images amd64, arm64, 386, arm) and https://frankenphp.dev/docs/docker/ (tags with the pattern `<version>-php<version>-<os>`, Debian variants recommended) | verified |
| Composer (build stage only) | 2.11.3, `composer:2@sha256:5b2137f112f939a92788ceb5e55f54859d9dbf467a44037cf7760bdda949f365` (linux/arm64 present) | https://hub.docker.com/v2/repositories/library/composer/tags/2 (digest matches, arm64 present) and the tag `2.11.3` has the same digest | verified |
| Other packages | in `composer.lock`: symfony/http-kernel v8.2.0, nesbot/carbon 3.15.1, laravel/serializable-closure v2.2.0, laravel/prompts v0.3.28 | `composer.lock` | verified |

## Settings

| Setting | Value | Source | Verified |
|---|---|---|---|
| Server | Octane with FrankenPHP in worker mode (`octane:start --server=frankenphp`) | https://laravel.com/docs/13.x/octane (the Supervisor example uses `octane:start --server=frankenphp`) and https://frankenphp.dev/docs/laravel/ | verified |
| Proxy | none. FrankenPHP (Caddy) answers HTTP/1.1 on port 8000. HTTP/2 and HTTP/3 are off with no TLS (the log says so: not re-checked, no Docker run) | ADR 0042, section 5, rule 2, and https://caddyserver.com/docs/caddyfile/options (the default protocols are `h1 h2 h3`, and the descriptor uses a plain `http://:8000` site, so TLS-based h2 and h3 do not apply, and h2c is not enabled in the Octane Caddyfile) | verified |
| Workers | `OCTANE_WORKERS=1` for one core and `2` for two cores (`--workers`), set in the descriptor key `workers`. The value is never `auto`. The admin endpoint `/frankenphp/threads` showed 1 worker thread with `--workers=1` and 8 worker threads with `--workers=8` on one cpuset core, plus 1 regular thread | https://laravel.com/docs/13.x/octane#specifying-the-worker-count (default: one worker for each CPU core), https://frankenphp.dev/docs/laravel/ (`--workers` default `auto`), https://github.com/php/frankenphp/blob/v1.14.0/docs/metrics.md (the `/frankenphp/threads` endpoint), and ADR 0042, section 19. The thread counts are a measured result of the run, not in a document | verified |
| `GOMAXPROCS` | equal to the core count (`workers` key). FrankenPHP is a Go program | https://go.dev/blog/container-aware-gomaxprocs | not verified: no Laravel, Octane, or FrankenPHP page recommends this variable, and ADR 0042, section 19 lists no `GOMAXPROCS` for Laravel. The value matches the Go default for the cpuset, so it has no measured effect. It is harmless but it is an extra setting |
| `--max-requests` | `OCTANE_MAX_REQUESTS=500` (the Octane default). The sweep has one labelled point with 1,000,000. A restart opens a new database connection: the window of 1,000 requests showed 2 `set search_path` statements | https://laravel.com/docs/13.x/octane#specifying-the-max-request-count (500 requests by default) and https://github.com/php/frankenphp/blob/v1.14.0/docs/worker.md (the example worker reads `MAX_REQUESTS`). Octane sets `MAX_REQUESTS` from `--max-requests` (`StartFrankenPhpCommand.php`), and its worker `bin/frankenphp-worker.php` stops after that count (https://github.com/laravel/octane/blob/v2.26.0/bin/frankenphp-worker.php). The 2 `set search_path` statements are a measured result | verified |
| Octane log level | not set, so the Caddy log level is `WARN` in production. Caddy writes no access log line at this level | https://github.com/laravel/octane/blob/v2.26.0/src/Commands/StartFrankenPhpCommand.php (`CADDY_SERVER_LOG_LEVEL` is `--log-level`, or `INFO` for the `local` environment, or else `WARN`) | verified |
| Octane `warm`, `flush`, `garbage` (50 MB), `max_execution_time` (30 s) | the defaults of `config/octane.php` from `octane:install`. The file of the app has no difference from the file of Octane v2.26.0. The `garbage` value has no effect, because the listener `CollectGarbage` is commented out in the default file | https://github.com/laravel/octane/blob/v2.26.0/config/octane.php and https://laravel.com/docs/13.x/octane#specifying-the-max-execution-time (30 s) | verified |
| Response compression | the Octane Caddyfile has `encode @compressible zstd br gzip`. It is not used, because the load tool sends no `Accept-Encoding` | https://github.com/laravel/octane/blob/v2.26.0/src/Commands/stubs/Caddyfile | verified |
| `APP_ENV` | `production` | https://github.com/laravel/octane/blob/v2.26.0/src/Commands/StartFrankenPhpCommand.php (Octane reads `app()->environment()` for the log level) and https://laravel.com/docs/13.x/configuration#environment-configuration. The Laravel docs do not name the value `production`. It is the conventional value | verified |
| `APP_DEBUG` | `false` | https://laravel.com/docs/13.x/deployment#debug-mode | verified |
| `APP_KEY` | a fixed value in the descriptor, shared by the seed run and the measured run. It encrypts the session cookie. The value decodes to 32 bytes, which `AES-256-CBC` needs | https://laravel.com/docs/13.x/encryption and ADR 0042, section 8.6, item 3 | verified |
| Caches | `route:cache`, `event:cache`, and `view:cache` at build time. `config:cache` at the start of `serve`. The docs name `php artisan optimize` for all four and say to run each one in the deployment. The start of the container is the first moment when the environment values exist, so this follows the intent | https://laravel.com/docs/13.x/deployment#optimization | verified |
| Autoloader | `composer install --no-dev`, `dump-autoload --optimize --classmap-authoritative` | https://getcomposer.org/doc/articles/autoloader-optimization.md (the old anchor `deployment#autoloader-optimization` does not exist in the Laravel 13 docs) | verified |
| OPcache | `opcache.enable=1`, `opcache.enable_cli=1`, `opcache.validate_timestamps=0`, `opcache.memory_consumption=128`, `opcache.interned_strings_buffer=16`, `opcache.max_accelerated_files=20000`. The file `docker/php.ini` sets these values. The PHP defaults are: `enable=1`, `enable_cli=0`, `validate_timestamps=1`, `memory_consumption=128`, `interned_strings_buffer=8`, `max_accelerated_files=10000`. So three values are tuned, and `enable_cli=1` has no effect on the FrankenPHP server. It affects only the `php artisan` commands. The `php -i` output was not re-checked (no Docker run) | https://www.php.net/manual/en/opcache.configuration.php and https://github.com/php/php-src/blob/PHP-8.5/php.ini-production (the opcache lines are comments) | verified |
| JIT | off (`opcache.jit=disable`, the PHP 8.5 default) | https://www.php.net/manual/en/opcache.configuration.php (`opcache.jit` default `disable` since PHP 8.4, and `opcache.jit_buffer_size` default `64M`, so the mode `disable` is what turns it off). `php.ini-production` has no `jit` line | verified |
| `php.ini` | `php.ini-production` of the image, plus `docker/php.ini` | https://github.com/docker-library/docs/blob/master/php/README.md (the image ships `php.ini-production`, and the page shows `mv "$PHP_INI_DIR/php.ini-production" "$PHP_INI_DIR/php.ini"`). The ini value `${PHP_MEMORY_LIMIT}` reads an environment variable | verified |
| `memory_limit` | `PHP_MEMORY_LIMIT=128M` (the PHP default). The sweep has one point with 256M | https://www.php.net/manual/en/ini.core.php#ini.memory-limit (default `128M`) | verified |
| Logging | `LOG_CHANNEL=stderr`, `LOG_LEVEL=error`. The default level of the `stderr` channel is `debug` (`config/logging.php`), and the skeleton `.env.example` has `LOG_LEVEL=debug`. So `error` is a choice of the app, not a default. It also drops `warning` lines. ADR 0042, section 9.1, item 4 allows only the removal of logs below the warn level, and the spinup row uses `LOG_LEVEL=warn`. The equal value is `LOG_LEVEL=warning`. Laravel writes no log line for each request, so the measured effect is expected to be zero. Octane reads the stderr of the FrankenPHP process and prints each line that is not JSON (`writeServerOutput`) | https://laravel.com/docs/13.x/logging (the `stderr` channel and `LOG_LEVEL`), https://github.com/laravel/laravel/blob/v13.11.0/.env.example, and `writeServerOutput` in https://github.com/laravel/octane/blob/v2.26.0/src/Commands/StartFrankenPhpCommand.php | verified (value). Deviation: `error` instead of `warning` (see the review of the second reviewer) |
| Database | `DB_CONNECTION=pgsql`. The entrypoint sets `DB_URL` from `DATABASE_URL` | https://laravel.com/docs/13.x/database#configuration-using-urls (`DB_URL`) | verified |
| Connections | one connection for each Octane worker, kept between requests. The default `config/octane.php` has the listener `DisconnectFromDatabases` commented out, and the session, cache, and Eloquent use the default connection. The total equals the worker count, 16 at most in the sweep (cap 40). No page states that Laravel has no pool, so the sheet no longer says it | https://github.com/laravel/octane/blob/v2.26.0/config/octane.php and ADR 0042, section 10, item 5 | verified |
| Query protocol | PDO pgsql with native (server-side) prepared statements. Correction: `PostgresConnector` has its own `$options` and does not set `PDO::ATTR_EMULATE_PREPARES => false`. The base `Connector` sets it, but the Postgres class overrides the property. The result is the same, because PDO uses native prepared statements unless emulation is on, and the attribute is documented only for OCI, Firebird, and MySQL. The conformance run recorded `prepared` | https://github.com/laravel/framework/blob/v13.44.1/src/Illuminate/Database/Connectors/PostgresConnector.php and https://www.php.net/manual/en/pdo.setattribute.php | verified (value), corrected (reason) |
| Session driver | `SESSION_DRIVER=database` (the default of the skeleton), table `sessions` | https://laravel.com/docs/13.x/session#configuration ("By default, Laravel is configured to use the `database` session driver") | verified |
| Session lifetime | `SESSION_LIFETIME=10080` minutes (604,800 s). This is an idle lifetime: each request updates `last_activity`. Laravel has no absolute lifetime. The default is 120 minutes | https://github.com/laravel/laravel/blob/v13.11.0/config/session.php (the comment says "remain idle", the default is 120). The session docs page does not give the lifetime | verified |
| Session garbage collection | the lottery `[2, 100]` (the default). About 2 percent of the requests run one `delete from "sessions"` | https://github.com/laravel/laravel/blob/v13.11.0/config/session.php and `StartSession::collectGarbage` in https://github.com/laravel/framework/blob/v13.44.1/src/Illuminate/Session/Middleware/StartSession.php | verified |
| Session write | the database handler writes the session row at the end of each request (one `update`). This is the default and cannot be turned off by a setting | https://github.com/laravel/framework/blob/v13.44.1/src/Illuminate/Session/DatabaseSessionHandler.php (`write` calls `performUpdate` when the row exists) | verified |
| Cookie | `laravel-session` (from `APP_NAME=Laravel`), encrypted, `HttpOnly`, `Path=/`, `SameSite=Lax`, no `Secure`. The web group also sets `XSRF-TOKEN` | https://github.com/laravel/laravel/blob/v13.11.0/config/session.php (name from `Str::slug(APP_NAME)`, `http_only` true, `same_site` lax, `secure` null), https://laravel.com/docs/13.x/encryption (cookies are encrypted), and https://laravel.com/docs/13.x/csrf#csrf-x-xsrf-token | verified |
| `CACHE_STORE` | `database` (the default). No route of the benchmark uses the cache | `config/cache.php` of the app (default `database`) and https://github.com/laravel/laravel/blob/v13.11.0/config/cache.php | verified |
| Response cache and query cache | none | ADR 0042, section 10, item 7 | verified |

The sweep points are in `fwbench.json` (`sweep`). Each core count has six points. One core: 1, 2, 4, and 8 workers, 2 workers with `--max-requests=1000000`, and 2 workers with `memory_limit=256M`. Two cores: 2, 4, 8, and 16 workers, 4 workers with `--max-requests=1000000`, and 4 workers with `memory_limit=256M`. A point sets `OCTANE_WORKERS` in its knobs, which overrides the value of `workers`. The connections of a point equal its worker count.

Not verified: the 2-core point `w16`. ADR 0042, section 19 gives the Laravel sweep for 2 cores as 2, 4, and 8 workers. The same section says that the sweep may change a knob only inside the stated range. So 16 workers is outside the rule. The 16 connections are inside the cap of 40 (section 10, item 5), but that does not change the worker range. Drop the point, or get an amendment of the ADR (section 2) that adds 16.

## Session and authentication

The skeleton has the session guard and the `users` and `sessions` tables, but no sign-in route. The app adds one controller, `app/Http/Controllers/AuthController.php`, as the issue says.

- Tables: `users`, `password_reset_tokens`, `sessions`, `cache`, `cache_locks`, `jobs`, `job_batches`, `failed_jobs` (the skeleton migrations), and `notes`. The command `migrate` creates them. The mapping says `"schema": "framework"`.
- The migration `database/migrations/2026_11_28_000000_create_notes_table.php` makes `notes` with `bigint GENERATED ALWAYS AS IDENTITY`, the foreign key `user_id`, `timestamptz` columns, and the index `notes_user_id_id_idx` on `(user_id, id)`.
- Sign-up: `User::create`. The `hashed` cast of the model hashes the password. The `name` column gets the email.
- Sign-in: `Auth::attempt($credentials)`, then `$request->session()->regenerate()`. `rehash_on_login` is on (the default). It does not rehash, because the stored parameters match.
- A list request runs one select on `sessions` (`StartSession`), one select on `users` (the `auth` middleware), the list select on `notes`, and one update on `sessions` (the end of `StartSession`).
- Not done: a rate limit, a sign-out route, and the email check.

## Password hash

| Item | Value |
|---|---|
| Library | PHP `password_hash` with `PASSWORD_ARGON2ID`, through `Illuminate\Hashing\Argon2IdHasher` |
| Backend | libargon2. PHP is built with `--with-password-argon2`, and `PASSWORD_ARGON2_PROVIDER` is `standard`, not `sodium`. So the parallelism is real |
| Parameters | argon2id, `m=65536` KiB, `t=3`, `p=4` (`HASH_DRIVER=argon2id`, `ARGON_MEMORY=65536`, `ARGON_TIME=3`, `ARGON_THREADS=4`). The Laravel default for argon is `t=4`, `p=1` |
| Format | `$argon2id$v=19$m=65536,t=3,p=4$<salt>$<hash>`. We checked this string in the image |
| Table 2 | `HASH_DRIVER=bcrypt` (the default), `BCRYPT_ROUNDS=12` |
| Source | https://laravel.com/docs/13.x/hashing (the driver names, `HASH_DRIVER`, `HASH_VERIFY`) and https://github.com/laravel/framework/blob/v13.44.1/config/hashing.php (the defaults: bcrypt 12 rounds, argon `memory` 65536, `threads` 1, `time` 4, `rehash_on_login` true). The docs page shows only the example values 1024, 2, and 2, so it is not the source of the defaults. The libargon2 backend and `--enable-zts` are in https://github.com/docker-library/php/blob/master/8.5/trixie/zts/Dockerfile (`--with-password-argon2`, `--with-sodium=shared`). Status: verified |

`HASH_VERIFY` is on (the default). A user row with another algorithm then fails to verify. The seed and the measured run must use the same driver.

## Middleware that the routes pass

The default stacks of Laravel 13.44.1. No middleware is added or removed.

Correction of 2026-11-28: the global stack of v13.44.1 starts with `ValidatePathEncoding`. The first version of this sheet and of the `middleware` key of `fwbench.json` omitted it. Both now list it first (source: `getGlobalMiddleware` in https://github.com/laravel/framework/blob/v13.44.1/src/Illuminate/Foundation/Configuration/Middleware.php). `TrustHosts` is off by default. The web group list below is correct.

Global (every route, `/healthz` too): `ValidatePathEncoding`, `InvokeDeferredCallbacks`, `TrustProxies`, `HandleCors`, `PreventRequestsDuringMaintenance`, `ValidatePostSize`, `TrimStrings`, `ConvertEmptyStringsToNull`.

The web group (the `api/*` routes): `EncryptCookies`, `AddQueuedCookiesToResponse`, `StartSession`, `ShareErrorsFromSession`, `PreventRequestForgery` (with the exception `api/auth/*`), `SubstituteBindings`. The list route adds `auth`.

`/healthz` is outside the web group. In the web group, the database session would insert one row and set a cookie on each health request. The issue asked for `/healthz` in the web stack with no database call. Both rules cannot hold, so the route has the global stack only. The built-in health route `/up` is also outside the web group, but it renders an HTML page of more than 64 bytes.

## Routes

| Route | Statements | Note |
|---|---|---|
| `GET /healthz` | 0 | The body is `ok`. No `Set-Cookie` |
| `POST /api/auth/register` | 2 (the unique check, one insert), plus the session select, insert, and lottery | answers 201 with `{"user": {"id", "email"}}` |
| `POST /api/auth/login` | the user select, then the session handler: a select, a delete of the old id, and an insert of the new id | answers 200 with `Set-Cookie` and `{"user": {"id", "email"}}` |
| `GET /api/notes?limit=50` | 4.02 (measured) | 401 with no valid session. `limit` defaults to 50 (1 to 100) |

The counts of the two auth routes are from the Laravel source and are not measured. The conformance run measures only W1 and W2.

## Image

| Item | Value |
|---|---|
| Tag | `fwbench-app-laravel:1` |
| Image ID | `sha256:42cb9494f6fea3b105b01399dc347a86cbd8b0445404149e50aa22a67b40b998` |
| Architecture | linux/arm64 |
| Size | 653,267,327 bytes (653 MB). Most of it is the FrankenPHP base image |
| User | `app` (uid 10001) |
| Binary | `/usr/local/bin/frankenphp` (the server). `php artisan octane:start` is PID 1 and supervises it |
| Build | a build stage with Composer, then a runtime stage with no Composer. The build stage copies the Octane stub `vendor/laravel/octane/src/Commands/stubs/frankenphp-worker.php` to `public/`, as `octane:install` does |

## Conformance (appcheck, slot 0, one core settings, 2026-11-28)

```
statements per request: 4.021 (limit 6), rows per request: 53.0, transactions per request: 7.309, WAL bytes per request: 339.0 (writes on each request)
conformance passed
label: writes on each request, protocol: prepared
```

| Request | Statements |
|---|---|
| W1 `GET /healthz` | 0 |
| W2 `GET /api/notes?limit=50` | 4.021: the select on `sessions`, the select on `users` by id, the select on `notes`, the update on `sessions`, and the lottery delete on about 2 percent of the requests. The window also had 2 `set search_path` statements from the worker restarts |

The plan of the list query is a `Limit` over an `Index Scan using notes_user_id_id_idx`. The transactions per request (7.3) are more than the statements. We think that the prepare and the close of each PDO statement count as separate transactions. This is not verified.

Build fix of 2026-11-28 (unit AF): `octane:install` writes `public/frankenphp-worker.php` and adds it to `.gitignore`, so the repository does not hold the file. The first image came from a worktree that had the file. An image built from a clean clone did not start: `octane:start` tried to copy the stub into `public/`, and the user `app` cannot write there. The `Dockerfile` now copies the same stub (the same bytes) in the build stage. The app behavior does not change. After this fix the appcheck (slot 2) passed: 4.016 statements per request, 7.207 transactions per request, 326.5 WAL bytes per request, label `writes on each request`, protocol `prepared`. The image is 653,267,641 bytes.

The raw SQL row (`NOTES_DATA_PATH=pdo`) also passed the conformance check on 2026-11-28: 4.023 statements per request, 7.221 transactions per request, 582.2 WAL bytes per request, label `writes on each request`.

## What differs from a default app

- Production values from the environment, a fixed `APP_KEY`, PostgreSQL, argon2id for Table 1, and a session lifetime of 7 days.
- The `/healthz` route outside the web group, the CSRF exception for `api/auth/*`, and the 401 answer for guests.
- One auth controller, one notes controller, one model, and one migration.
- No frontend build and no agent files of the skeleton.
