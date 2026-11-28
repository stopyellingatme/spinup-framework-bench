# Configuration sheet: laravel (Laravel 13.44.1 with Octane 2.26.0 on FrankenPHP 1.14.0)

Label: `writes on each request` (from the conformance run). Tier 1, headline data path: Eloquent.

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| laravel/framework | v13.44.1 (GitHub release 2026-11-24, Packagist 2026-11-24) | https://github.com/laravel/framework/releases/tag/v13.44.1 and https://repo.packagist.org/p2/laravel/framework.json | verified |
| laravel/octane | v2.26.0 (GitHub release 2026-11-24, Packagist 2026-11-18) | https://github.com/laravel/octane/releases/tag/v2.26.0 and https://repo.packagist.org/p2/laravel/octane.json | verified |
| laravel/laravel (skeleton) | v13.11.0 (Packagist 2026-09-30) | https://repo.packagist.org/p2/laravel/laravel.json | verified |
| FrankenPHP | v1.14.0 (GitHub release 2026-11-21), Caddy v2.11.9. Octane needs 1.13.2 or newer | `frankenphp version` in the image and https://github.com/php/frankenphp/releases/tag/v1.14.0 | verified |
| PHP | 8.5.13 ZTS (Laravel 13 supports PHP 8.3 to 8.5) | `php -v` in the image and https://laravel.com/docs/13.x/releases | verified |
| Base image | `dunglas/frankenphp:1-php8.5-trixie@sha256:b8e0919047838ea32771ef573d74df9a9128de1e908a999366e26c11bc6e7ba4` (the image index, linux/arm64 present) | `docker buildx imagetools inspect dunglas/frankenphp:1-php8.5-trixie` and https://frankenphp.dev/docs/docker/ | verified |
| Composer (build stage only) | 2.11.3, `composer:2@sha256:5b2137f112f939a92788ceb5e55f54859d9dbf467a44037cf7760bdda949f365` (linux/arm64 present) | `docker buildx imagetools inspect composer:2` | verified |
| Other packages | in `composer.lock`: symfony/http-kernel v8.2.0, nesbot/carbon 3.15.1, laravel/serializable-closure v2.2.0, laravel/prompts v0.3.28 | `composer.lock` | verified |

## Settings

| Setting | Value | Source | Verified |
|---|---|---|---|
| Server | Octane with FrankenPHP in worker mode (`octane:start --server=frankenphp`) | https://laravel.com/docs/13.x/octane | verified |
| Proxy | none. FrankenPHP (Caddy) answers HTTP/1.1 on port 8000. HTTP/2 and HTTP/3 are off with no TLS (the log says so) | ADR 0042, section 5 | verified |
| Workers | `OCTANE_WORKERS=1` for one core and `2` for two cores (`--workers`), set in the descriptor key `workers`. The value is never `auto`. The admin endpoint `/frankenphp/threads` showed 1 worker thread with `--workers=1` and 8 worker threads with `--workers=8` on one cpuset core, plus 1 regular thread | https://laravel.com/docs/13.x/octane#specifying-the-worker-count and ADR 0042, section 19 | verified |
| `GOMAXPROCS` | equal to the core count (`workers` key). FrankenPHP is a Go program | https://go.dev/blog/container-aware-gomaxprocs | not verified (no measured effect, the cpuset gives the same value) |
| `--max-requests` | `OCTANE_MAX_REQUESTS=500` (the Octane default). The sweep has one labelled point with 1,000,000. A restart opens a new database connection: the window of 1,000 requests showed 2 `set search_path` statements | https://laravel.com/docs/13.x/octane#specifying-the-max-request-count | verified |
| Octane log level | not set, so the Caddy log level is `WARN` in production. Caddy writes no access log line at this level | `vendor/laravel/octane/src/Commands/StartFrankenPhpCommand.php` | verified |
| Octane `warm`, `flush`, `garbage` (50 MB), `max_execution_time` (30 s) | the defaults of `config/octane.php` from `octane:install` | https://laravel.com/docs/13.x/octane | verified |
| Response compression | the Octane Caddyfile has `encode zstd br gzip`. It is not used, because the load tool sends no `Accept-Encoding` | `vendor/laravel/octane/src/Commands/stubs/Caddyfile` | verified |
| `APP_ENV` | `production` | https://laravel.com/docs/13.x/deployment | verified |
| `APP_DEBUG` | `false` | https://laravel.com/docs/13.x/deployment#debug-mode | verified |
| `APP_KEY` | a fixed value in the descriptor, shared by the seed run and the measured run. It encrypts the session cookie | https://laravel.com/docs/13.x/encryption and ADR 0042, section 8.6, item 3 | verified |
| Caches | `route:cache`, `event:cache`, and `view:cache` at build time. `config:cache` at the start of `serve` | https://laravel.com/docs/13.x/deployment#optimization | verified |
| Autoloader | `composer install --no-dev`, `dump-autoload --optimize --classmap-authoritative` | https://laravel.com/docs/13.x/deployment#autoloader-optimization | verified |
| OPcache | `opcache.enable=1`, `opcache.enable_cli=1`, `opcache.validate_timestamps=0`, `opcache.memory_consumption=128`, `opcache.interned_strings_buffer=16`, `opcache.max_accelerated_files=20000`. `php -i` in the image shows the values | https://www.php.net/manual/en/opcache.configuration.php | verified |
| JIT | off (`opcache.jit=disable`, the PHP 8.5 default) | https://www.php.net/manual/en/opcache.configuration.php#ini.opcache.jit | verified |
| `php.ini` | `php.ini-production` of the image, plus `docker/php.ini` | https://hub.docker.com/_/php | verified |
| `memory_limit` | `PHP_MEMORY_LIMIT=128M` (the PHP default). The sweep has one point with 256M | https://www.php.net/manual/en/ini.core.php#ini.memory-limit | verified |
| Logging | `LOG_CHANNEL=stderr`, `LOG_LEVEL=error`. Octane prints the stderr lines of the workers | https://laravel.com/docs/13.x/logging | verified |
| Database | `DB_CONNECTION=pgsql`. The entrypoint sets `DB_URL` from `DATABASE_URL` | https://laravel.com/docs/13.x/database#configuration-using-urls | verified |
| Connections | one persistent PDO connection for each Octane worker. Laravel has no pool. The total equals the worker count, 16 at most in the sweep (cap 40) | https://laravel.com/docs/13.x/octane | verified |
| Query protocol | PDO pgsql with `PDO::ATTR_EMULATE_PREPARES => false` (the Laravel default): server-side prepared statements. The mapping says `prepared` | `vendor/laravel/framework/src/Illuminate/Database/Connectors/Connector.php` | verified |
| Session driver | `SESSION_DRIVER=database` (the default of the skeleton), table `sessions` | https://laravel.com/docs/13.x/session#configuration | verified |
| Session lifetime | `SESSION_LIFETIME=10080` minutes (604,800 s). This is an idle lifetime: each request updates `last_activity`. Laravel has no absolute lifetime. The default is 120 minutes | https://laravel.com/docs/13.x/session#configuration | verified |
| Session garbage collection | the lottery `[2, 100]` (the default). About 2 percent of the requests run one `delete from "sessions"` | `config/session.php` | verified |
| Session write | the database handler writes the session row at the end of each request (one `update`). This is the default and cannot be turned off by a setting | `vendor/laravel/framework/src/Illuminate/Session/DatabaseSessionHandler.php` | verified |
| Cookie | `laravel-session` (from `APP_NAME=Laravel`), encrypted, `HttpOnly`, `Path=/`, `SameSite=Lax`, no `Secure`. The web group also sets `XSRF-TOKEN` | https://laravel.com/docs/13.x/session | verified |
| `CACHE_STORE` | `database` (the default). No route of the benchmark uses the cache | `config/cache.php` | verified |
| Response cache and query cache | none | ADR 0042, section 10, item 7 | verified |

The sweep points are in `fwbench.json` (`sweep`). Each core count has six points. One core: 1, 2, 4, and 8 workers, 2 workers with `--max-requests=1000000`, and 2 workers with `memory_limit=256M`. Two cores: 2, 4, 8, and 16 workers, 4 workers with `--max-requests=1000000`, and 4 workers with `memory_limit=256M`. A point sets `OCTANE_WORKERS` in its knobs, which overrides the value of `workers`. The connections of a point equal its worker count.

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
| Source | https://laravel.com/docs/13.x/hashing (verified) |

`HASH_VERIFY` is on (the default). A user row with another algorithm then fails to verify. The seed and the measured run must use the same driver.

## Middleware that the routes pass

The default stacks of Laravel 13.44.1. No middleware is added or removed.

Global (every route, `/healthz` too): `InvokeDeferredCallbacks`, `TrustProxies`, `HandleCors`, `PreventRequestsDuringMaintenance`, `ValidatePostSize`, `TrimStrings`, `ConvertEmptyStringsToNull`.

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
| Build | a build stage with Composer, then a runtime stage with no Composer |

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

The raw SQL row (`NOTES_DATA_PATH=pdo`) also passed the conformance check on 2026-11-28: 4.023 statements per request, 7.221 transactions per request, 582.2 WAL bytes per request, label `writes on each request`.

## What differs from a default app

- Production values from the environment, a fixed `APP_KEY`, PostgreSQL, argon2id for Table 1, and a session lifetime of 7 days.
- The `/healthz` route outside the web group, the CSRF exception for `api/auth/*`, and the 401 answer for guests.
- One auth controller, one notes controller, one model, and one migration.
- No frontend build and no agent files of the skeleton.
