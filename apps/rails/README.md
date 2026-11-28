# rails: the Rails 8.1 app of the framework benchmark

This app is the Rails row of the framework benchmark (spinup ADR 0042, issue #88).
It runs Rails 8.1.4.1 on Ruby 3.4.13 with YJIT, behind no proxy. Puma serves HTTP/1.1 on port 3000.

## Build

```
nice -n 19 docker build -t fwbench-app-rails:1 .
```

The build needs the network once (Debian packages and gems). The final image needs no outside service.
The base image has a pinned digest. The gems come from the committed `Gemfile.lock`.

## Run the check

```
bash appcheck.sh apps/rails 1
```

The descriptor is `fwbench.json`, and the mapping of the dataset tools is `mapping.json`.
The configuration sheet is `CONFIG.md`.

## Rows

| Directory | Row | Switch |
|---|---|---|
| `.` | The headline row: ActiveRecord, bcrypt cost 12 | none |
| `variants/raw/` | The raw SQL row: the same list query on the pg driver | `NOTES_DATA_PATH=raw` |
| `variants/argon2/` | The argon2id row of W3 Table 1 (m=65536 KiB, t=3, p=4) | `PASSWORD_HASH=argon2` |

All three rows use the same image. Each variant directory has its own descriptor and mapping.

## How the app was made

The app is the output of these commands, in a container of `ruby:3.4.13-slim`:

```
rails _8.1.4.1_ new bench --database=postgresql --skip-jbuilder --skip-action-mailer --skip-action-mailbox \
  --skip-action-text --skip-action-cable --skip-active-storage --skip-test --skip-system-test \
  --skip-thruster --skip-kamal --skip-solid --skip-git --skip-ci --skip-dev-gems
bin/rails generate authentication
bin/rails generate model Note user:references title:text body:text
```

## What differs from a default app

- The JSON routes `POST /api/auth/register`, `POST /api/auth/login`, and `GET /api/notes` are new.
  They inherit from `ApplicationController`, so they keep the Authentication concern, `allow_browser`, and the forgery protection.
  The two `POST` routes turn the forgery check off, because a JSON client has no CSRF token.
- The JSON routes answer 401 when no session cookie is present. The generated concern redirects to the sign-in page.
- `GET /healthz` answers `ok` as plain text. The Rails route `/up` answers with 73 bytes of HTML, and W1 allows at most 64 bytes.
  `config.silence_healthcheck_path` points at `/healthz`.
- The notes migration makes the table of ADR 0042, section 8.6: a bigint identity key, `timestamptz` columns, and a unique index on `(user_id, id)`.
  The generated migration would use `timestamp` columns, a foreign key, and a separate index on `user_id`.
- `config.assume_ssl` and `config.force_ssl` are off, because the benchmark has no TLS and no proxy.
- The production database comes from `DATABASE_URL`. The pool (`max_connections`) follows `RAILS_MAX_THREADS`, as generated.
- `--skip-thruster`, `--skip-kamal`, and `--skip-solid`: Puma answers directly, and the app needs only one database.
  Without Solid Cache, `Rails.cache` is the default file store. No benchmark route uses it, except the rate limit of the sign-in.
- The sign-in keeps the rate limit of the generated sessions controller (10 in 3 minutes). `AUTH_RATE_LIMIT=off` removes it for the seed and for W3.
- The `Dockerfile` is the generated one with a pinned base image, 2 build jobs, and `RUBY_YJIT_ENABLE=1`.
  The generated entrypoint runs `db:prepare` before `rails server`. This is unchanged.
- The `argon2` gem is in the `Gemfile` with `require: false`. Only `PASSWORD_HASH=argon2` loads it.
- The generated `config/master.key` and `config/credentials.yml.enc` are not committed. The app reads `SECRET_KEY_BASE` from the environment.
