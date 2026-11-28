# laravel: Laravel 13 with Octane on FrankenPHP (issue #89)

This app is a Tier 1 row of the framework benchmark (ADR 0042). It is the plain `laravel/laravel` skeleton with `laravel/octane`. It uses no starter kit, no Breeze, and no Jetstream.

## Build and run

```
docker build -t fwbench-app-laravel:1 .
```

The image entrypoint takes two commands. `serve` builds the config cache from the environment and starts `php artisan octane:start --server=frankenphp`. `migrate` runs `php artisan migrate --force`. The environment sets the rest. The descriptor `fwbench.json` lists every variable.

## Routes

| Route | Use |
|---|---|
| `GET /healthz` | Answers `ok`. The route is outside the web group, so it starts no session, sets no cookie, and runs no SQL statement. |
| `POST /api/auth/register` | JSON `{"email", "password"}`. Answers 201 with `{"user": {"id", "email"}}`. |
| `POST /api/auth/login` | Same body. `Auth::attempt`, then a new session id. Answers 200 with the `laravel-session` cookie and `{"user": {"id", "email"}}`. |
| `GET /api/notes?limit=50` | The first notes of the session user in `id` order, as `{"items": [...]}`. Answers 401 with no session. |

## What differs from a default app

- The production values come from the environment: `APP_ENV=production`, `APP_DEBUG=false`, `LOG_CHANNEL=stderr`, `LOG_LEVEL=error`, and a fixed `APP_KEY`. The seed run and the measured run share the key, because the key encrypts the session cookie.
- The database is PostgreSQL (`DB_CONNECTION=pgsql`). The entrypoint copies `DATABASE_URL` to `DB_URL`, the URL variable of Laravel.
- The hash driver is `argon2id` with `m=65536`, `t=3`, `p=4` (Table 1). The default is bcrypt with 12 rounds (Table 2, `HASH_DRIVER=bcrypt`).
- `SESSION_LIFETIME=10080` minutes (7 days). The default is 120 minutes. The database session of Laravel is an idle lifetime, and the seed runs long before the measured run.
- `bootstrap/app.php` adds three things: the `/healthz` route outside the web group, a CSRF exception for `api/auth/*` (the load tool sends no token), and a guest redirect to nothing, so a guest gets 401 JSON (the app has no `login` route).
- The JSON routes are in `routes/web.php` under the prefix `api`, because the session cookie needs the web group.
- The list route uses Eloquent with `->get([...columns])` and `response()->json`. It uses no API Resource. `NOTES_DATA_PATH=pdo` selects the labelled raw SQL row on the PDO handle.
- The image runs `composer install --no-dev`, `dump-autoload --optimize --classmap-authoritative`, `route:cache`, `event:cache`, and `view:cache` at build time. `config:cache` runs at the start, because the cache holds the values of the environment.
- OPcache is on with `validate_timestamps=0`. The base is `php.ini-production`. The JIT stays off (the PHP 8.5 default).
- The frontend files of the skeleton (`package.json`, `vite.config.js`, `resources/css`, `resources/js`) and its agent files (`AGENTS.md`, `CLAUDE.md`) are removed. The app has no frontend build.

See `CONFIG.md` for every value with its source.

## Dependencies

`composer.json` and `composer.lock` pin the PHP packages. The image installs them with `composer install --no-dev` from the lockfile. `pdo_pgsql` and `pcntl` come from the PHP source of the base image.
