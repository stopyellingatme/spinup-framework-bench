# Configuration sheet: Rails 8.1 (issue #88)

This sheet lists every setting of the Rails row of the framework benchmark (spinup ADR 0042).
"verified" means that the author read the source on the day of the check, or measured the value in the image.
A reviewer must check the sheet before the descriptor gets `"verified": true`.

## Versions (checked on 2026-11-28)

| Component | Version | Source | State |
|---|---|---|---|
| Rails | 8.1.4.1 (security release, 2026-11-04) | https://rubygems.org/api/v1/versions/rails.json, https://rubyonrails.org/category/releases | verified |
| Ruby | 3.4.13 (+YJIT +PRISM, aarch64-linux) | https://www.ruby-lang.org/en/downloads/releases/, the Puma boot log | verified |
| Base image | `ruby:3.4.13-slim@sha256:d1495ff8630c2f86d61f9bda1b8951851f90274aa840c7e62e97876f7c4b3130` (Debian trixie, index with linux/arm64) | `docker buildx imagetools inspect ruby:3.4.13-slim` | verified |
| Puma | 8.1.3 (2026-11-25) | https://github.com/puma/puma/releases/tag/v8.1.3, `Gemfile.lock` | verified |
| pg | 1.7.0 | https://rubygems.org/api/v1/versions/pg/latest.json | verified |
| bcrypt | 3.1.22 | https://rubygems.org/api/v1/versions/bcrypt/latest.json | verified |
| argon2 | 2.3.3 (2026-01-10), ffi 1.17.4 | https://rubygems.org/api/v1/versions/argon2.json | verified |
| bootsnap, propshaft, importmap-rails, turbo-rails | 1.26.2, 1.3.2, 2.2.3, 2.0.23 | `Gemfile.lock` | verified |
| Bundler | 2.6.9 | `Gemfile.lock` | verified |

Ruby 4.0.10 exists. Nobody verified Rails 8.1 on it, so the app uses Ruby 3.4 (issue #88).

## Settings

| Setting | Value | Source | State |
|---|---|---|---|
| Server | Puma, started by `./bin/rails server` (the generated `CMD`). No Thruster, no proxy. | https://raw.githubusercontent.com/rails/rails/v8.1.4.1/railties/lib/rails/generators/rails/app/templates/config/puma.rb.tt | verified |
| `RAILS_ENV` | `production` (the generated `Dockerfile` and the descriptor) | the generated `Dockerfile` | verified |
| Eager load | `config.eager_load = true` (generated) | `config/environments/production.rb`, measured with `rails runner` | verified |
| Code reload | `config.enable_reloading = false` (generated) | `config/environments/production.rb` | verified |
| YJIT | on: `config.yjit` is true by default (`load_defaults 8.1`, not local), and `RUBY_YJIT_ENABLE=1` | https://guides.rubyonrails.org/configuring.html#config-yjit, `RubyVM::YJIT.enabled?` is `true` in the image | verified |
| Log level | `RAILS_LOG_LEVEL=warn` (logger level 2) | `config/environments/production.rb`, measured with `rails runner` | verified |
| Log target | STDOUT (generated) | `config/environments/production.rb` | verified |
| SSL | `config.assume_ssl = false`, `config.force_ssl = false` (changed, the generated values are true) | ADR 0042, section 5, issue #88 | verified |
| `SECRET_KEY_BASE` | a fixed value in `fwbench.json`, shared by the seed and the measured container | ADR 0042, section 8.6 | verified |
| Workers, 1 core | `WEB_CONCURRENCY=0` (Puma single mode) | https://github.com/puma/puma/blob/master/docs/deployment/README.md ("minimum 2, otherwise use single mode") | verified |
| Workers, 2 cores | `WEB_CONCURRENCY=2` (cluster mode, one worker for each core) | https://github.com/puma/puma/blob/master/docs/deployment/README.md, https://github.com/puma/puma/blob/master/docs/cluster_mode.md | verified (the boot log shows 2 workers) |
| Preload | on with 2 workers: Puma enables `preload_app` by default when the worker count is above 1 | https://github.com/puma/puma/blob/master/docs/cluster_mode.md, `set_conditional_default_options` in `lib/puma/configuration.rb` of Puma 8.1.3 | verified (the boot log shows "Preloading application") |
| Threads | `RAILS_MAX_THREADS=3` (the generated default). The sweep tests 3, 5, and 16. | `puma.rb.tt` (URL above) | verified |
| Database pool | `max_connections` equal to `RAILS_MAX_THREADS` for each worker (generated `database.yml`). Total: threads times workers, at most 40. | `config/database.yml`, https://guides.rubyonrails.org/configuring.html#database-pooling | verified |
| Database URL | `DATABASE_URL`, read by `url:` in the production block | https://guides.rubyonrails.org/configuring.html#configuring-a-database | verified |
| Prepared statements | on (the default of the PostgreSQL adapter). The conformance file records the protocol `prepared`. | https://api.rubyonrails.org/classes/ActiveRecord/ConnectionAdapters/PostgreSQLAdapter.html | verified |
| Memory allocator | jemalloc through `LD_PRELOAD` (the generated `Dockerfile`) | the generated `Dockerfile` | verified |
| `MALLOC_ARENA_MAX` | unset by default. The sweep has one point with 2. | ADR 0042, section 10.11 | not verified (no measurement yet) |
| Session store | the database `sessions` table of `bin/rails generate authentication`, and a signed permanent cookie `session_id` | https://guides.rubyonrails.org/security.html, the generated `app/controllers/concerns/authentication.rb` | verified |
| Session lifetime | the cookie is permanent (20 years, 631138519 s). The session row has no expiry. | `ActionDispatch::Cookies::PermanentCookieJar` | verified |
| Rate limit | the sign-in keeps the generated limit of 10 in 3 minutes. `AUTH_RATE_LIMIT=off` removes it (the seed and W3). | the generated `sessions_controller.rb` | verified |
| Cache store | `ActiveSupport::Cache::FileStore` (the Rails default without Solid Cache). Only the rate limit uses it. | measured with `rails runner` | verified |
| Response cache | none. `Rack::ETag` and `Rack::ConditionalGet` are in the default stack. They compute an ETag but answer 304 only to a conditional request. | the middleware list below | verified |
| Health route | `GET /healthz`, `render plain: "ok"` in a controller that inherits `ApplicationController` | `app/controllers/healthz_controller.rb` | verified |
| Data path | `Note.where(user_id: Current.user.id).order(:id).limit(50).as_json(only: ...)` with `render json:`. No Jbuilder. | issue #88, ADR 0042, section 10.8 | verified |

## Middleware

The Rack stack of the production app (`bin/rails middleware` in the image):
`Rack::Sendfile`, `ActionDispatch::Static`, `ActionDispatch::Executor`, `Rack::Runtime`, `Rack::MethodOverride`, `ActionDispatch::RequestId`, `ActionDispatch::RemoteIp`, `Rails::Rack::SilenceRequest`, `Rails::Rack::Logger`, `ActionDispatch::ShowExceptions`, `ActionDispatch::DebugExceptions`, `ActionDispatch::Callbacks`, `ActionDispatch::Cookies`, `ActionDispatch::Session::CookieStore`, `ActionDispatch::Flash`, `ActionDispatch::ContentSecurityPolicy::Middleware`, `Rack::Head`, `Rack::ConditionalGet`, `Rack::ETag`, `Rack::TempfileReaper`.

The controller stack of every route: the `Authentication` concern, `allow_browser versions: :modern`, `stale_when_importmap_changes`, and the forgery protection (off only for the two JSON `POST` routes).

## Password hash

| Row | Library | Backend | Parameters | State |
|---|---|---|---|---|
| Headline, W3 Table 2 | `has_secure_password` with bcrypt 3.1.22 | the C extension of the bcrypt gem | cost 12 (`BCrypt::Engine.cost` in production) | verified |
| `variants/argon2`, W3 Table 1 | argon2 2.3.3 through ffi | phc-winner-argon2, built in the image with `-pthread`. The fast `opt.c` code needs x86 intrinsics, so arm64 builds `ref.c`. | argon2id, m=65536 KiB, t=3, p=4 | verified: the hashes in the database start with `$argon2id$v=19$m=65536,t=3,p=4$`. One hash took 36 ms wall time and 100 ms CPU time, so the 4 lanes run in parallel. |

Rails 8.1 `has_secure_password` supports only bcrypt. The argon2 row replaces two methods in `app/models/concerns/argon2_password.rb`. The validations, `authenticate_by`, and the sessions stay the ones of Rails.

## Image

| Item | Value |
|---|---|
| Tag | `fwbench-app-rails:1` |
| Architecture | arm64 |
| Size | 425 MB (425272969 bytes, `docker image inspect`) |
| Main runtime binary | `/usr/local/bin/ruby` |

## Conformance (2026-11-28, `appcheck.sh` slot 1)

| Row | Result | Statements for each request | Label | Protocol |
|---|---|---|---|---|
| `rails` | passed | 3.0 (the session, the user, the list) | read only | prepared |
| `rails-raw` | passed | 3.0 | read only | prepared (the list uses `exec_params`: the extended protocol with an unnamed statement) |
| `rails-argon2` | passed | 3.0 | read only | prepared |

The three statements of W2:

```
SELECT "sessions".* FROM "sessions" WHERE "sessions"."id" = $1 LIMIT $2
SELECT "users".* FROM "users" WHERE "users"."id" = $1 LIMIT $2
SELECT "notes".* FROM "notes" WHERE "notes"."user_id" = $1 ORDER BY "notes"."id" ASC LIMIT $2
```

The plan of the list query is an index scan on `index_notes_on_user_id_and_id` with a `Limit` step.
The W2 body has 16243 bytes for user 1. The spinup reference has 16356 bytes.
The ORM row and the raw row send the same bytes (the same CRC-32).
