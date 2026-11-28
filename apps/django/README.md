# django: Django 6.1.3 with Gunicorn (issue #90)

This app is a Tier 1 row of the framework benchmark (ADR 0042). It is plain Django with no REST layer.

## Build and run

```
docker build -t fwbench-app-django:1 .
```

The image entrypoint takes two commands. `serve` starts Gunicorn. `migrate` runs `manage.py migrate`.
The environment sets the rest. The descriptor `fwbench.json` lists every variable.

## Routes

| Route | Use |
|---|---|
| `GET /healthz` | Answers `ok`. It runs no SQL statement and sets no cookie. |
| `POST /api/auth/register` | JSON `{"email", "password"}`. Answers 201 with `{"user": {"id", "email"}}`. |
| `POST /api/auth/login` | Same body. Answers 200 with the `sessionid` cookie and `{"user": {"id", "email"}}`. |
| `GET /api/notes?limit=50` | The first notes of the session user in `id` order, as `{"items": [...]}`. Answers 401 with no session. |

## What differs from a default app

- `DEBUG` is off. `ALLOWED_HOSTS` is `*` (the benchmark reaches the app by several names).
- The key `SECRET_KEY` comes from the environment. The descriptor holds a fixed value, so the seed run and the measured run share it.
- The database uses the psycopg 3 pool of Django (`OPTIONS["pool"]`). `CONN_MAX_AGE` stays at 0.
- The password hasher is `Argon2PasswordHasher` with `m=65536`, `t=3`, `p=4` (Table 1). `PASSWORD_HASHER=default` gives the Django default, PBKDF2, for Table 2. The seed must use the same setting as the measured run, because the hash is stored in the user row.
- The two JSON auth views are `csrf_exempt`. The load tool sends no CSRF token. `CsrfViewMiddleware` stays in the stack.
- Gunicorn runs with `--worker-class gthread --keep-alive 75 --worker-tmp-dir /dev/shm --log-level warning`. The worker count comes from `WEB_CONCURRENCY` and the thread count from `GUNICORN_THREADS`. Gunicorn does not read cgroup limits.
- The app does not run `clearsessions`. The expired session rows stay in the table.
- The list view uses `Note.objects.filter(...).order_by("id").values(...)` and `JsonResponse`. It uses no serializer layer.
- `NOTES_DATA_PATH=raw` selects the labelled raw SQL row in the same image. The list view then runs the same SQL text with `django.db.connection.cursor()`.

See `CONFIG.md` for every value with its source.

## Dependencies

`requirements.in` holds the direct pins. `requirements.txt` holds all packages with their hashes (made by `uv pip compile --generate-hashes` for Python 3.13 on aarch64 Linux). The image installs it with `pip install --require-hashes --only-binary :all: --no-deps`.
