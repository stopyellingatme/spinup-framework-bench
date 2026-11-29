# Configuration sheet: django (Django 6.1.3 with Gunicorn)

Label: none. Tier 1, headline data path: the Django ORM. The same image also gives the labelled raw SQL row of ADR 0042, section 10, item 6, with `NOTES_DATA_PATH=raw`.

Status: `"verified": false` in `fwbench.json`. A reviewer sets it to `true` after the check of this sheet.

Review of 2026-11-28: every row of the tables below was checked against its source page and against the code. The section "Review of 2026-11-28" at the end lists the corrections and the open points. The Gunicorn documentation moved from `docs.gunicorn.org` to `gunicorn.org`. The old links give a redirect to a page that does not exist. The rows use the new links.

## Versions (checked on 2026-11-28)

| Item | Version | Source | Verified |
|---|---|---|---|
| Django | 6.1.3 (uploaded 2026-11-03). The research named 6.1.4. PyPI lists 6.1, 6.1.1, 6.1.2, and 6.1.3 only | https://pypi.org/pypi/Django/json | verified |
| Gunicorn | 27.0.1 (uploaded 2026-11-12). It has no required dependency, so `--no-deps` is safe | https://pypi.org/pypi/gunicorn/json | verified |
| psycopg and psycopg-binary | 3.3.9 (uploaded 2026-11-12). The wheel `psycopg_binary-3.3.9-cp313-cp313-manylinux_2_27_aarch64` exists | https://pypi.org/pypi/psycopg/json and https://pypi.org/pypi/psycopg-binary/3.3.9/json | verified |
| psycopg-pool | 3.3.3 (uploaded 2026-09-22) | https://pypi.org/pypi/psycopg-pool/json | verified |
| argon2-cffi | 25.1.0 (uploaded 2025-06-03) | https://pypi.org/pypi/argon2-cffi/json | verified |
| argon2-cffi-bindings | 26.2.0 (uploaded 2026-11-13). The wheel `cp310-abi3-manylinux_2_26_aarch64` exists | https://pypi.org/pypi/argon2-cffi-bindings/json | verified |
| CPython | 3.13.18 (Django 6.1 needs 3.12 or newer) | https://hub.docker.com/v2/repositories/library/python/tags/3.13.18-slim-bookworm (the digest is the same as the digest of `3.13-slim-bookworm`) and https://pypi.org/pypi/Django/json (`requires_python`) | verified |
| Base image | `python:3.13-slim-bookworm@sha256:f0fa218d5b06f9b9235024fa061cde2cb141f726de52134471053d2d9b5324a3` (the image index, linux/arm64 present, last updated 2026-11-24) | https://hub.docker.com/v2/repositories/library/python/tags/3.13-slim-bookworm and https://hub.docker.com/_/python | verified |
| Lock tool | uv 0.13.10 (`uv pip compile --generate-hashes`) | https://pypi.org/pypi/uv/json | verified |

All other packages are in `requirements.txt` with their hashes: asgiref 3.13.0, cffi 2.1.1, pycparser 3.12, sqlparse 0.6.1, typing-extensions 4.16.0. The reviewer compared every hash in `requirements.txt` with the file digests of PyPI. All hashes exist on PyPI. The `requires_dist` data of PyPI shows that the file lists every required dependency.

## Settings

| Setting | Value | Source | Verified |
|---|---|---|---|
| Server | Gunicorn, `--worker-class gthread`. The Django page names Gunicorn as a WSGI server but does not name `gthread`. The Gunicorn design page describes `gthread` as the threaded worker with keep-alive support | https://docs.djangoproject.com/en/6.1/howto/deployment/wsgi/gunicorn/ and https://gunicorn.org/design/ | verified |
| Proxy | none. Gunicorn answers HTTP/1.1 on port 8000 | ADR 0042, section 5, rule 2 | verified |
| Workers | `WEB_CONCURRENCY=1` for one core and `2` for two cores, set in the descriptor key `workers`. Gunicorn does not read cgroup limits, so the descriptor sets the number. The entrypoint passes it as `--workers`. The Gunicorn 27.0.1 source has no cgroup code and no CPU count code. The default of `workers` is `WEB_CONCURRENCY` or 1. The Gunicorn settings page advises 2 to 4 workers for each core, and the design page advises (2 x cores) + 1. The sweep covers this advice only in part: one core tries 2 and 3 workers but not 4, and two cores try 3 and 5 workers but not 4, 6, 7, or 8. The defaults of 1 and 2 workers are below the advice. They are the rule of ADR 0042, section 19 | https://gunicorn.org/reference/settings/#workers, https://gunicorn.org/design/, `gunicorn/config.py` in the wheel 27.0.1, and ADR 0042, section 19 | verified |
| Threads | `GUNICORN_THREADS=8` (`--threads`). The sweep uses 4, 8, and 16. The setting affects only the `gthread` worker | https://gunicorn.org/reference/settings/#threads and ADR 0042, section 19 | verified |
| `--keep-alive` | 75 s. The Gunicorn default is 2 s. The documentation advises 1 to 5 s for a server with a direct client connection. The value 75 is a rule of ADR 0042, section 19, so it is a known deviation from the vendor default | https://gunicorn.org/reference/settings/#keepalive and ADR 0042, section 19 | verified |
| `--worker-tmp-dir` | `/dev/shm`. The heartbeat files stay in memory. The Gunicorn FAQ advises a memory-backed directory (its example is `/mem`) to avoid a block in `os.fchmod`. It does not name `/dev/shm`, which is a tmpfs in a Linux container. We did not measure the effect | https://gunicorn.org/reference/settings/#worker_tmp_dir and https://gunicorn.org/faq/ (entry "How do I avoid blocking in `os.fchmod`?", anchor `#how-do-i-avoid-blocking-in-osfchmod`) | verified |
| `--log-level` | `warning` (the Gunicorn default is `info`). Gunicorn writes no access log by default (`accesslog` is `None`) | https://gunicorn.org/reference/settings/#loglevel | verified |
| `--timeout` | 30 s (the Gunicorn default) | https://gunicorn.org/reference/settings/#timeout | verified |
| Control socket | the Gunicorn default, enabled. The path is `$XDG_RUNTIME_DIR/gunicorn.ctl` when that variable names a directory. Otherwise it is `$HOME/.gunicorn/gunicorn.ctl`. In the image this is `/home/app/.gunicorn/gunicorn.ctl`, and the image user has a home directory for it. The mode is 0600. The setting is not new in Gunicorn 27: it exists since 25.1.0. We did not measure its effect | https://gunicorn.org/reference/settings/#control_socket and `gunicorn/config.py` in the wheel 27.0.1 (`ControlSocket`, `versionadded:: 25.1.0`) | verified |
| `DEBUG` | `False` | https://docs.djangoproject.com/en/6.1/howto/deployment/checklist/#debug | verified |
| `ALLOWED_HOSTS` | `*` (the benchmark reaches the app by several names). The Django checklist says that a wildcard needs your own check of the `Host` header. The benchmark has no such check | https://docs.djangoproject.com/en/6.1/ref/settings/#allowed-hosts and https://docs.djangoproject.com/en/6.1/howto/deployment/checklist/#allowed-hosts | verified |
| `SECRET_KEY` | a fixed value in the descriptor, shared by the seed run and the measured run (ADR 0042, section 8.6, item 3). The Django checklist says to keep the key secret and out of source control. The benchmark key is public and is for the benchmark only | https://docs.djangoproject.com/en/6.1/ref/settings/#secret-key | verified |
| Pool library | the psycopg 3 pool that Django 6.1 supports (`OPTIONS["pool"]`), one pool for each worker process. The Django source opens the pool when the first connection is needed, so each worker opens its own pool after the fork | https://docs.djangoproject.com/en/6.1/ref/databases/#connection-pool | verified |
| Pool size | `DATABASE_POOL_MAX_SIZE=8` for each worker, `min_size` 4. The total is workers times that value and is 40 at most. The settings file refuses a larger total. The psycopg pool default is `min_size` 4 and `max_size` `None`. The value `None` keeps the pool at `min_size`. The app sets `max_size` to the knob, so each pool grows from 4 to 8 on demand | https://www.psycopg.org/psycopg3/docs/api/pool.html#psycopg_pool.ConnectionPool | verified |
| `CONN_MAX_AGE` | 0 (the default). The pool owns the connections. Django needs 0 when the pool is on | https://docs.djangoproject.com/en/6.1/ref/databases/#connection-pool and https://docs.djangoproject.com/en/6.1/ref/settings/#conn-max-age | verified |
| Raw SQL row | `NOTES_DATA_PATH=raw` (an environment switch of the same image, read once at start). The list view then runs the W2 query with `django.db.connection.cursor()` and builds the five fields from the rows. The SQL text is a copy of the text that the ORM query makes, so both rows send the same statement. Any other value, or no value, gives the headline ORM row. The descriptor does not set the variable. The harness adds it for the raw row, as for phoenix | https://docs.djangoproject.com/en/6.1/topics/db/sql/#executing-custom-sql-directly and ADR 0042, section 10, item 6 | verified (2026-11-28, appcheck in both modes) |
| Query protocol | psycopg 3 default: client-side binding, no prepared statement (`server_side_binding` is off). The Django source sets `prepare_threshold` to `None`, so there is no automatic prepared statement. The mapping says `simple` | https://docs.djangoproject.com/en/6.1/ref/databases/#server-side-parameters-binding and `django/db/backends/postgresql/base.py` 6.1.3 | verified |
| Session engine | `django.contrib.sessions.backends.db` (the default), table `django_session` | https://docs.djangoproject.com/en/6.1/ref/settings/#session-engine and https://docs.djangoproject.com/en/6.1/topics/http/sessions/ | verified |
| Session lifetime | 1,209,600 s (two weeks, `SESSION_COOKIE_AGE`), absolute | https://docs.djangoproject.com/en/6.1/ref/settings/#session-cookie-age | verified |
| `SESSION_SAVE_EVERY_REQUEST` | `False` (the default). A request writes no session row | https://docs.djangoproject.com/en/6.1/ref/settings/#session-save-every-request | verified |
| Cookie | `sessionid`, `HttpOnly`, `Path=/`, `SameSite=Lax`, no `Secure` (the benchmark uses HTTP) | https://docs.djangoproject.com/en/6.1/ref/settings/#session-cookie-httponly | verified |
| Logging | root logger at `WARNING` to stderr. The `django` logger keeps its default level `INFO`, and its default console handler works only when `DEBUG` is `True`. Django logs each 401 of the list route at warning level (`Unauthorized: /api/notes`). A 4xx answer is a warning. The measured requests have a session, so they log nothing | https://docs.djangoproject.com/en/6.1/ref/logging/#django-request and https://docs.djangoproject.com/en/6.1/ref/logging/#django-s-default-logging-configuration | verified |
| Response cache and query cache | none. No Django cache framework, no per-view cache, no cache middleware | ADR 0042, section 10, item 7 | verified |
| Python settings | `PYTHONUNBUFFERED=1` (set in the `Dockerfile`). It makes stdout and stderr unbuffered and has no effect on the hot path. The bytecode is compiled at build time | https://docs.python.org/3/using/cmdline.html#envvar-PYTHONUNBUFFERED | verified |
| `PYTHONHASHSEED` | `0` (a fixed value, for equal runs). The descriptor sets it. The `Dockerfile` does not. The value 0 turns off the hash randomisation of Python. This is not the default and not a production advice | https://docs.python.org/3/using/cmdline.html#envvar-PYTHONHASHSEED | verified |

The sweep points are in `fwbench.json` (`sweep`). A point lists the threads, the pool size of one worker, and the total connections. Each core count has six points: threads 4, 8, and 16 with an equal pool, threads 16 with a pool of 8, and two variants with more workers. One core uses 2 and 3 workers. Two cores use 3 and 5 workers, so the 5-worker point has 40 connections. A point with more workers sets `WEB_CONCURRENCY` in its knobs, which overrides the value of `workers`. This is a deviation to settle in the harness. The descriptor key `connections` holds 8, which is the total of the one-core default. The two-core default (2 workers with a pool of 8) is 16 connections.

## Session and authentication

Django has built-in authentication (`django.contrib.auth`). The app uses it without change.

- Tables: `auth_user` (the default user model, `username` holds the email), `django_session`, and `notes`. The command `migrate` creates them. The mapping says `"schema": "framework"`.
- The migration `notes/migrations/0001_initial.py` makes `notes` with a bigint identity key, the foreign key `user_id` with no separate index, and the index `notes_user_id_id_idx` on `(user_id, id)`.
- The cookie holds the session key. The session data in `django_session` is signed with `SECRET_KEY`.
- A list request with a session runs one query on `django_session` (`SessionMiddleware`) and one query on `auth_user` (`AuthenticationMiddleware`, lazy). A request never writes.
- A sign-in runs `authenticate` (one select, one hash check) and `login`. The `login` call rotates the session key with `cycle_key`, which first runs `exists()` (a select on `django_session`) in `_get_new_session_key` and then inserts a session row. It sets the user keys in the session, which the response step saves with an update of the session row. It also updates `last_login`. This is the Django default. The sign-in thus runs 5 statements.
- Not done: `clearsessions`, the lockout of failed logins, and the rate limit. The password validators of `startproject` stay in the settings, but they apply to forms only and `create_user` does not call them (the Django source of `create_user` has no call of `validate_password`).
- The JSON sign-up and sign-in are `csrf_exempt`, because the load tool sends no token. `CsrfViewMiddleware` stays in the stack for every route.

## Password hash

| Item | Value |
|---|---|
| Library | `argon2-cffi` 25.1.0 through `django.contrib.auth.hashers.Argon2PasswordHasher` |
| Backend | the reference Argon2 C code in the `argon2-cffi-bindings` 26.2.0 wheel (linux/arm64 wheel). The hash string shows `p=4`. The arm64 library contains `pthread_create` and `argon2_thread_create`, so the code can run 4 lanes in parallel. We did not measure the threads that the library used. ADR 0042, section 9.3, item 4 asks for a test of this |
| Parameters | argon2id, `m=65536` KiB, `t=3`, `p=4`. The subclass `app.hashers.BenchArgon2PasswordHasher` sets them (Django default: `m=102400`, `t=2`, `p=8`, checked in `django/contrib/auth/hashers.py` 6.1.3) |
| Format | `argon2$argon2id$v=19$m=65536,t=3,p=4$<salt>$<key>`. We checked this string in the image |
| Table 2 | `PASSWORD_HASHER=default` removes the override. Django then makes PBKDF2-SHA256 with 1,500,000 iterations (the string `pbkdf2_sha256$1500000$...`). The Django source has `iterations = 1_500_000`. We checked this string in the image |
| Source | https://docs.djangoproject.com/en/6.1/topics/auth/passwords/#using-argon2-with-django (verified). The page shows how to subclass the hasher. It does not list the default numbers, so the numbers come from the source |

The hasher list holds one entry for Table 1. A user row with another algorithm then fails to verify. The seed and the measured run use the same setting.

## Middleware that the routes pass

The default stack of `django-admin startproject` in Django 6.1.3, in this order. The reviewer compared it with `django/conf/project_template/project_name/settings.py-tpl` of 6.1.3. No middleware is added or removed.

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
| `POST /api/auth/login` | 5 (user select, session `exists()` select, session insert, `last_login` update, session update) | answers 200 with `Set-Cookie` and `{"user": {"id", "email"}}` |
| `GET /api/notes?limit=50` | 3 | 401 with no valid session. `limit` defaults to 50 (1 to 100) |

The counts of the two auth routes are from the Django source and are not measured. The conformance run measures only W1 and W2. The earlier sheet said 3 statements for the sign-in. The first review said 4. The second review found the `exists()` select in `SessionBase._get_new_session_key` (`django/contrib/sessions/backends/base.py` 6.1.3), so the count is 5.

## Image

| Item | Value |
|---|---|
| Tag | `fwbench-app-django:1` |
| Architecture | linux/arm64 |
| Size | 206,026,173 bytes (206 MB). The reviewer did not run Docker, so this value is the value of the author and is not checked again |
| User | `app` (uid 10001) |
| Binary | `/usr/local/bin/python3.13` |
| Build | `pip install --require-hashes --only-binary :all: --no-deps -r requirements.txt`. No compiler in the image |

## Conformance (appcheck, slot 0, one core settings, 2026-11-28)

The numbers below are the measurement of the author. The reviewer did not run the check again. The statement counts agree with the source (session select, user select, notes select).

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

Raw SQL row (`NOTES_DATA_PATH=raw`, appcheck slot 2, 2026-11-28). The check ran once in each mode. The raw mode used a copy of `fwbench.json` outside the worktree with `NOTES_DATA_PATH=raw` added to `env`. Both modes passed with 3.000 statements per request. pg_stat_statements shows the same three statements in both modes. The notes statement is `SELECT "notes"."id" AS "id", ... FROM "notes" WHERE "notes"."user_id" = $1 ORDER BY 1 ASC LIMIT $2` in both modes.

The appcheck with the dataset tools of `fw/int` gave the label `writes on each request` (about 394 WAL bytes per request) in both modes, and also for the unchanged ORM row. Those tools count the WAL of the whole cluster in the window, with no idle window. With the dataset tools of the integration worktree (`SPERF`, the "stable WAL label" change), both modes gave `0.0 net (0.0 raw, 0.0 idle)` and the label `read only`.

## What differs from a default app

- Production values: `DEBUG=False`, a fixed `SECRET_KEY`, `ALLOWED_HOSTS=*`, and logging at warning level.
- The psycopg 3 pool, and a settings file that reads `DATABASE_URL`. A default app uses one connection for each request.
- The Argon2 subclass for Table 1. A default app uses PBKDF2.
- Two `csrf_exempt` JSON views for sign-up and sign-in.
- Plain Django with no REST layer, no `clearsessions`, and no static file route.
- Gunicorn with the `gthread` worker, `--keep-alive 75`, and a worker directory in `/dev/shm`. The Gunicorn default is the `sync` worker with a keep-alive of 2 s.
- The list view uses `QuerySet.values()`, which returns dictionaries and builds no model objects.
- `NOTES_DATA_PATH=raw` selects the labelled raw SQL row on `connection.cursor()`.

## Review of 2026-11-28

Corrections to the earlier sheet:

1. The sign-in runs 5 statements, not 3. The `login` call runs `cycle_key`, which selects with `exists()` to find a free key and then inserts the session row. The response step updates the row again. The first review said 4 and missed the `exists()` select. The source is `django/contrib/auth/__init__.py`, `django/contrib/sessions/backends/db.py`, and `django/contrib/sessions/middleware.py` of 6.1.3.
2. The control socket is not new in Gunicorn 27. It exists since 25.1.0 and is on by default.
3. The Gunicorn documentation moved to `gunicorn.org`. The links with `docs.gunicorn.org/en/stable/...` do not work.
4. The Django page about Gunicorn does not name `gthread` and does not give a worker rule. The Gunicorn pages support these values.
5. The psycopg pool default for `max_size` is `None`, not a number. The value `None` keeps the pool at `min_size`.
6. The Gunicorn FAQ does not name `/dev/shm`. It advises a memory-backed directory.
7. The claim that Gunicorn ignores cgroup limits is now checked in the source of Gunicorn 27.0.1. The documentation does not state it.
8. The descriptor key `connections` (8) is the one-core total. The two-core default is 16.
9. Second review: the Workers row said that the sweep covers the Gunicorn advice. It covers the advice only in part. The row is corrected.

Open points (see the report of the review for the fairness issues):

- Fixed on 2026-11-28: the raw SQL row that ADR 0042, section 10, item 6 asks for now exists (`NOTES_DATA_PATH=raw`).
- No test asserts the real parallelism of Argon2, as ADR 0042, section 9.3, item 4 asks.
- The image size and the conformance numbers come from the author and are not checked again.
