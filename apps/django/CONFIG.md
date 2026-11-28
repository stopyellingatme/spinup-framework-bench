# Configuration sheet: django (Django 6.1.3 with Gunicorn)

Label: none. Tier 1, headline data path: the Django ORM.

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| Django | 6.1.3 (uploaded 2026-11-03). The research named 6.1.4. PyPI lists 6.1, 6.1.1, 6.1.2, and 6.1.3 only | https://pypi.org/pypi/Django/json | verified |
| Gunicorn | 27.0.1 (uploaded 2026-11-12) | https://pypi.org/pypi/gunicorn/json | verified |
| psycopg and psycopg-binary | 3.3.9 (uploaded 2026-11-12) | https://pypi.org/pypi/psycopg/json | verified |
| psycopg-pool | 3.3.3 (uploaded 2026-09-22) | https://pypi.org/pypi/psycopg-pool/json | verified |
| argon2-cffi | 25.1.0 (uploaded 2025-06-03) | https://pypi.org/pypi/argon2-cffi/json | verified |
| argon2-cffi-bindings | 26.2.0 | https://pypi.org/pypi/argon2-cffi-bindings/json | verified |
| CPython | 3.13.18 (Django 6.1 needs 3.12 or newer) | `docker run python:3.13-slim-bookworm python --version` and https://pypi.org/pypi/Django/json (`requires_python`) | verified |
| Base image | `python:3.13-slim-bookworm@sha256:f0fa218d5b06f9b9235024fa061cde2cb141f726de52134471053d2d9b5324a3` (the image index, linux/arm64/v8 present) | `docker buildx imagetools inspect python:3.13-slim-bookworm` and https://hub.docker.com/_/python | verified |
| Lock tool | uv 0.13.10 (`uv pip compile --generate-hashes`) | https://pypi.org/pypi/uv/json | verified |

All other packages are in `requirements.txt` with their hashes: asgiref 3.13.0, cffi 2.1.1, pycparser 3.12, sqlparse 0.6.1, typing-extensions 4.16.0.

## Settings

| Setting | Value | Source | Verified |
|---|---|---|---|
| Server | Gunicorn, `--worker-class gthread` | https://docs.djangoproject.com/en/dev/howto/deployment/wsgi/gunicorn/ | verified |
| Proxy | none. Gunicorn answers HTTP/1.1 on port 8000 | ADR 0042, section 5, rule 2 | verified |
| Workers | `WEB_CONCURRENCY=1` for one core and `2` for two cores, set in the descriptor key `workers`. Gunicorn does not read cgroup limits, so the descriptor sets the number. The entrypoint passes it as `--workers` | https://docs.gunicorn.org/en/stable/design.html and ADR 0042, section 19 | verified |
| Threads | `GUNICORN_THREADS=8` (`--threads`). The sweep uses 4, 8, and 16 | ADR 0042, section 19 | verified |
| `--keep-alive` | 75 s | ADR 0042, section 19 | verified |
| `--worker-tmp-dir` | `/dev/shm`. The heartbeat files stay in memory | https://docs.gunicorn.org/en/stable/faq.html#how-do-i-avoid-gunicorn-excessively-blocking-in-os-fchmod | not verified (the FAQ advice, with no measured effect here) |
| `--log-level` | `warning`. Gunicorn writes no access log by default | https://docs.gunicorn.org/en/stable/settings.html#loglevel | verified |
| `--timeout` | 30 s (the Gunicorn default) | https://docs.gunicorn.org/en/stable/settings.html#timeout | verified |
| Control socket | the Gunicorn 27 default at `/home/app/.gunicorn/gunicorn.ctl`. The image user has a home directory for it | https://docs.gunicorn.org/en/stable/settings.html | not verified (the setting is new in Gunicorn 27 and we did not measure its effect) |
| `DEBUG` | `False` | https://docs.djangoproject.com/en/6.1/howto/deployment/checklist/#debug | verified |
| `ALLOWED_HOSTS` | `*` (the benchmark reaches the app by several names) | https://docs.djangoproject.com/en/6.1/ref/settings/#allowed-hosts | verified |
| `SECRET_KEY` | a fixed value in the descriptor, shared by the seed run and the measured run (ADR 0042, section 8.6, item 3) | https://docs.djangoproject.com/en/6.1/ref/settings/#secret-key | verified |
| Pool library | the psycopg 3 pool that Django 6.1 supports (`OPTIONS["pool"]`), one pool for each worker process | https://docs.djangoproject.com/en/6.1/ref/databases/#connection-pool | verified |
| Pool size | `DATABASE_POOL_MAX_SIZE=8` for each worker, `min_size` 4. The total is workers times that value and is 40 at most. The settings file refuses a larger total. The psycopg pool default is `min_size` 4 and `max_size` equal to `min_size` | https://www.psycopg.org/psycopg3/docs/api/pool.html#psycopg_pool.ConnectionPool | verified |
| `CONN_MAX_AGE` | 0 (the default). The pool owns the connections | https://docs.djangoproject.com/en/6.1/ref/databases/#connection-pool | verified |
| Query protocol | psycopg 3 default: client-side binding, no prepared statement (`server_side_binding` is off). The mapping says `simple` | https://docs.djangoproject.com/en/6.1/ref/databases/#server-side-parameters-binding | verified |
| Session engine | `django.contrib.sessions.backends.db` (the default), table `django_session` | https://docs.djangoproject.com/en/6.1/topics/http/sessions/ | verified |
| Session lifetime | 1,209,600 s (two weeks, `SESSION_COOKIE_AGE`), absolute | https://docs.djangoproject.com/en/6.1/ref/settings/#session-cookie-age | verified |
| `SESSION_SAVE_EVERY_REQUEST` | `False` (the default). A request writes no session row | https://docs.djangoproject.com/en/6.1/ref/settings/#session-save-every-request | verified |
| Cookie | `sessionid`, `HttpOnly`, `Path=/`, `SameSite=Lax`, no `Secure` (the benchmark uses HTTP) | https://docs.djangoproject.com/en/6.1/ref/settings/#session-cookie-httponly | verified |
| Logging | root logger at `WARNING` to stderr. Django logs each 401 of the list route at warning level (`Unauthorized: /api/notes`) | https://docs.djangoproject.com/en/6.1/topics/logging/ | verified |
| Response cache and query cache | none. No Django cache framework, no per-view cache | ADR 0042, section 10, item 7 | verified |
| Python settings | `PYTHONUNBUFFERED=1`. The bytecode is compiled at build time | https://docs.python.org/3/using/cmdline.html#envvar-PYTHONUNBUFFERED | not verified (a choice of the author, no effect on the hot path) |
| `PYTHONHASHSEED` | `0` (a fixed value, for equal runs) | https://docs.python.org/3/using/cmdline.html#envvar-PYTHONHASHSEED | not verified (a choice of the author) |

The sweep points are in `fwbench.json` (`sweep`). A point lists the threads, the pool size of one worker, and the total connections. Each core count has six points: threads 4, 8, and 16 with an equal pool, threads 16 with a pool of 8, and two variants with more workers. One core uses 2 and 3 workers. Two cores use 3 and 5 workers, so the 5-worker point has 40 connections. A point with more workers sets `WEB_CONCURRENCY` in its knobs, which overrides the value of `workers`. This is a deviation to settle in the harness.

## Session and authentication

Django has built-in authentication (`django.contrib.auth`). The app uses it without change.

- Tables: `auth_user` (the default user model, `username` holds the email), `django_session`, and `notes`. The command `migrate` creates them. The mapping says `"schema": "framework"`.
- The migration `notes/migrations/0001_initial.py` makes `notes` with a bigint identity key, the foreign key `user_id` with no separate index, and the index `notes_user_id_id_idx` on `(user_id, id)`.
- The cookie holds the session key. The session data in `django_session` is signed with `SECRET_KEY`.
- A list request with a session runs one query on `django_session` (`SessionMiddleware`) and one query on `auth_user` (`AuthenticationMiddleware`, lazy). A request never writes.
- A sign-in runs `authenticate` (one select, one hash check) and `login` (one session insert, one `last_login` update, and a session key rotation). This is the Django default.
- Not done: `clearsessions`, the lockout of failed logins, and the rate limit. The password validators of `startproject` stay in the settings, but they apply to forms only and `create_user` does not call them.
- The JSON sign-up and sign-in are `csrf_exempt`, because the load tool sends no token. `CsrfViewMiddleware` stays in the stack for every route.

## Password hash

| Item | Value |
|---|---|
| Library | `argon2-cffi` 25.1.0 through `django.contrib.auth.hashers.Argon2PasswordHasher` |
| Backend | the reference Argon2 C code in the `argon2-cffi-bindings` 26.2.0 wheel (linux/arm64 wheel). The hash string shows `p=4`, but we did not measure the threads that the library used |
| Parameters | argon2id, `m=65536` KiB, `t=3`, `p=4`. The subclass `app.hashers.BenchArgon2PasswordHasher` sets them (Django default: `m=102400`, `t=2`, `p=8`) |
| Format | `argon2$argon2id$v=19$m=65536,t=3,p=4$<salt>$<key>`. We checked this string in the image |
| Table 2 | `PASSWORD_HASHER=default` removes the override. Django then makes PBKDF2-SHA256 with 1,500,000 iterations (the string `pbkdf2_sha256$1500000$...`). We checked this string in the image |
| Source | https://docs.djangoproject.com/en/6.1/topics/auth/passwords/#using-argon2-with-django (verified) |

The hasher list holds one entry for Table 1. A user row with another algorithm then fails to verify. The seed and the measured run use the same setting.

## Middleware that the routes pass

The default stack of `django-admin startproject` in Django 6.1.3, in this order. No middleware is added or removed.

1. `django.middleware.security.SecurityMiddleware`
2. `django.contrib.sessions.middleware.SessionMiddleware`
3. `django.middleware.common.CommonMiddleware`
4. `django.middleware.csrf.CsrfViewMiddleware`
5. `django.contrib.auth.middleware.AuthenticationMiddleware`
6. `django.contrib.messages.middleware.MessageMiddleware`
7. `django.middleware.clickjacking.XFrameOptionsMiddleware`

## Routes

| Route | Statements | Note |
|---|---|---|
| `GET /healthz` | 0 | The body is `ok`. No `Set-Cookie` |
| `POST /api/auth/register` | 1 (one insert) | answers 201 with `{"user": {"id", "email"}}` |
| `POST /api/auth/login` | 3 (user select, session insert, `last_login` update) | answers 200 with `Set-Cookie` and `{"user": {"id", "email"}}` |
| `GET /api/notes?limit=50` | 3 | 401 with no valid session. `limit` defaults to 50 (1 to 100) |

The counts of the two auth routes are from the Django source and are not measured. The conformance run measures only W1 and W2.

## Image

| Item | Value |
|---|---|
| Tag | `fwbench-app-django:1` |
| Architecture | linux/arm64 |
| Size | 206,026,173 bytes (206 MB) |
| User | `app` (uid 10001) |
| Binary | `/usr/local/bin/python3.13` |
| Build | `pip install --require-hashes --only-binary :all: --no-deps -r requirements.txt`. No compiler in the image |

## Conformance (appcheck, slot 0, one core settings, 2026-11-28)

```
statements per request: 3.000 (limit 6), rows per request: 52.0, transactions per request: 2.965, WAL bytes per request: 59.2 (read only)
conformance passed
label: read only, protocol: simple
```

| Request | Statements |
|---|---|
| W1 `GET /healthz` | 0 |
| W2 `GET /api/notes?limit=50` | 3: the select on `django_session`, the select on `auth_user` by id, and the select on `notes` |

The plan of the list query is a `Limit` over an `Index Scan using notes_user_id_id_idx`. The label is `read only`.

## What differs from a default app

- Production values: `DEBUG=False`, a fixed `SECRET_KEY`, `ALLOWED_HOSTS=*`, and logging at warning level.
- The psycopg 3 pool, and a settings file that reads `DATABASE_URL`. A default app uses one connection for each request.
- The Argon2 subclass for Table 1. A default app uses PBKDF2.
- Two `csrf_exempt` JSON views for sign-up and sign-in.
- Plain Django with no REST layer, no `clearsessions`, and no static file route.
