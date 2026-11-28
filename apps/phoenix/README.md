# phoenix: Phoenix 1.8.17 with Bandit (issue #91)

This app is a Tier 1 row of the framework benchmark (ADR 0042). It is a `mix phx.new` app with `mix phx.gen.auth` and one JSON controller for the notes.

## Build and run

```
docker build -t fwbench-app-phoenix:1 .
```

The image holds a `mix release`. The entrypoint takes two commands. `serve` starts the release with `PHX_SERVER=true` (`bin/server`). `migrate` runs the Ecto migrations (`bin/migrate`). The environment sets the rest. The descriptor `fwbench.json` lists every variable.

## How the app was made

The scaffold ran in a container of the builder image (`hexpm/elixir:1.20.3-erlang-29.0.5-debian-trixie-20260824-slim`):

```
mix archive.install hex phx_new 1.8.17
mix phx.new bench_app --database postgres --no-mailer --no-dashboard --no-gettext --no-assets --no-install
mix phx.gen.auth Accounts User users --no-live --hashing-lib argon2
mix phx.gen.release --docker
```

The generated app is in the directory root. The generated tests, `AGENTS.md`, and the Windows `.bat` scripts are removed.

## Routes

| Route | Use |
|---|---|
| `GET /healthz` | Answers `ok`. It passes the endpoint plugs only. It runs no SQL statement and sets no cookie. |
| `POST /api/auth/register` | JSON `{"email", "password"}`. Answers 201 with `{"user": {"id", "email"}}`. |
| `POST /api/auth/login` | Same body. Answers 200 with the `_bench_app_key` cookie and `{"user": {"id", "email"}}`. |
| `GET /api/notes?limit=50` | The first notes of the session user in `id` order, as `{"items": [...]}`. Answers 401 with no session. |

## What differs from a default app

- `config/prod.exs` has no `force_ssl`. The benchmark uses plain HTTP with no proxy (ADR 0042, section 5). The generated setting redirects every host name except `localhost` and `127.0.0.1` to HTTPS.
- The production log level is `:warning`, not `:info`. Phoenix then writes no request log line.
- `runtime.exs` removes the query string of `DATABASE_URL` (`?sslmode=disable`). Ecto passes unknown query parameters to Postgrex as options.
- The generator writes `Argon2` calls. The module `BenchApp.Accounts.PasswordHash` keeps them and adds bcrypt for Table 2 (`PASSWORD_HASHER=bcrypt`). `config.exs` writes the Argon2 parameters (`t_cost 3`, `m_cost 16`, `parallelism 4`), which are also the library defaults.
- The app has no mailer (`--no-mailer`). `UserNotifier` returns the notice text and sends nothing.
- The JSON API: `AuthController` (sign-up and sign-in), `NoteController` (the list), the pipeline `api_session` (`fetch_session` and `fetch_current_scope_for_user`), and the plug `require_authenticated_api_user`, which answers 401 in place of a redirect. `UserAuth.log_in_user_api/2` makes the same session as the HTML sign-in.
- `Accounts.register_user_with_password/1` joins the two generated changesets. The generated sign-up of 1.8 takes an email only (magic link).
- The migration `create_notes` makes the table of ADR 0042, section 8.6.
- `NOTES_DATA_PATH=raw` selects the raw SQL row (`Ecto.Adapters.SQL.query!/3`) in the same image.
- The application prints the scheduler counts to stdout at start (the line starts with `fwbench:`).
- The Dockerfile pins the two base images by digest, limits the build to two jobs, checks the lockfile (`--check-locked`), and uses the entrypoint `bin/fwbench-entrypoint`.

See `CONFIG.md` for every value with its source.

## Dependencies

`mix.lock` holds every package with its checksum. The image build runs `mix deps.get --only prod --check-locked`, so a change of the lock fails the build.
