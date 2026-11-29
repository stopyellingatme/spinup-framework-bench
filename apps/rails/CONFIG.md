# Configuration sheet: Rails 8.1 (issue #88)

This sheet lists every setting of the Rails row of the framework benchmark (spinup ADR 0042).
"verified" means that the author read the source on the day of the check, or measured the value in the image.
A reviewer must check the sheet before the descriptor gets `"verified": true`.

Review of 2026-11-28: a reviewer opened the source URL of each row and read the code of the app.
The reviewer ran no container. A value that only a container run can show keeps the note "the author measured it".
The section "Corrections of the review" lists each change. The section "Open points for the author" lists the code changes that the reviewer asks for.

## Versions (checked on 2026-11-28)

| Component | Version | Source | State |
|---|---|---|---|
| Rails | 8.1.4.1 (security release, 2026-11-04) | https://rubygems.org/api/v1/versions/rails.json (created 2026-11-04), https://rubyonrails.org/category/releases (post "Rails Versions 8.0.5.2 and 8.1.4.1 have been released!", 2026-11-04) | verified |
| Ruby | 3.4.13 (+YJIT +PRISM, aarch64-linux) | https://www.ruby-lang.org/en/downloads/releases/ (3.4.13 and 4.0.10, both 2026-11-18), https://github.com/docker-library/ruby/blob/master/3.4/slim-trixie/Dockerfile (`RUBY_VERSION 3.4.13`, `--enable-yjit` on arm64 and amd64). The author measured `+PRISM` in the Puma boot log. | verified |
| Base image | `ruby:3.4.13-slim@sha256:d1495ff8630c2f86d61f9bda1b8951851f90274aa840c7e62e97876f7c4b3130` (Debian trixie, index with linux/arm64) | https://hub.docker.com/v2/repositories/library/ruby/tags/3.4.13-slim and `.../3.4.13-slim-trixie` (both give this index digest on 2026-11-28, and the index has a linux/arm64 entry) | verified |
| Puma | 8.1.3 (2026-11-25) | https://github.com/puma/puma/releases/tag/v8.1.3 (published 2026-11-25), `Gemfile.lock` | verified |
| pg | 1.7.0 | https://rubygems.org/api/v1/versions/pg/latest.json | verified |
| bcrypt | 3.1.22 | https://rubygems.org/api/v1/versions/bcrypt/latest.json | verified |
| argon2 | 2.3.3 (2026-01-10), ffi 1.17.4 | https://rubygems.org/api/v1/versions/argon2.json (2.3.3, 2026-01-10), `Gemfile.lock` (ffi 1.17.4) | verified |
| bootsnap, propshaft, importmap-rails, turbo-rails | 1.26.2, 1.3.2, 2.2.3, 2.0.23 | `Gemfile.lock`. RubyGems shows each version as the newest: https://rubygems.org/api/v1/versions/bootsnap.json (2026-11-20), `propshaft.json` (2026-04-17), `importmap-rails.json` (2026-01-07), `turbo-rails.json` (2026-01-29) | verified |
| Bundler | 2.6.9 | `Gemfile.lock` (`BUNDLED WITH 2.6.9`) | verified |

Ruby 4.0.10 exists. Nobody verified Rails 8.1 on it, so the app uses Ruby 3.4 (issue #88).
The tag `ruby:3.4.13-slim` changed on 2026-11-28 (16:58 UTC). The digest in the `Dockerfile` equals the digest of the tag at that time.

## Settings

| Setting | Value | Source | State |
|---|---|---|---|
| Server | Puma, started by `./bin/rails server` (the generated `CMD` without Thruster). No Thruster, no proxy. | https://raw.githubusercontent.com/rails/rails/v8.1.4.1/railties/lib/rails/generators/rails/app/templates/config/puma.rb.tt, https://raw.githubusercontent.com/rails/rails/v8.1.4.1/railties/lib/rails/generators/rails/app/templates/Dockerfile.tt (`CMD ["./bin/rails", "server"]`, `EXPOSE 3000`) | verified |
| `RAILS_ENV` | `production` (the generated `Dockerfile` and the descriptor) | `Dockerfile.tt` (URL above) | verified |
| Eager load | `config.eager_load = true` (generated) | https://raw.githubusercontent.com/rails/rails/v8.1.4.1/railties/lib/rails/generators/rails/app/templates/config/environments/production.rb.tt, `config/environments/production.rb` | verified |
| Code reload | `config.enable_reloading = false` (generated) | `production.rb.tt` (URL above), https://guides.rubyonrails.org/configuring.html ("`false` in the `production` environment") | verified |
| YJIT | on: `config.yjit` is `!Rails.env.local?` under `load_defaults 8.1`, so it is true in production. The Rails initializer `enable_yjit` calls `RubyVM::YJIT.enable` when `config.yjit` is true. `RUBY_YJIT_ENABLE=1` is a second switch with the same result. `RUBY_YJIT_ENABLE=0` alone does not turn YJIT off. The sweep has no point without YJIT (ADR 0042, section 10, item 2 requires YJIT on). | https://guides.rubyonrails.org/configuring.html#config-yjit, https://raw.githubusercontent.com/rails/rails/v8.1.4.1/railties/lib/rails/application/finisher.rb (`initializer :enable_yjit`). The author measured `RubyVM::YJIT.enabled?` as `true` in the image. | verified |
| Log level | `RAILS_LOG_LEVEL=warn` (logger level 2) | `production.rb.tt` (`config.log_level = ENV.fetch("RAILS_LOG_LEVEL", "info")`), ADR 0042 section 10, item 3. The author measured the level with `rails runner`. | verified |
| Log target | STDOUT (generated) | `production.rb.tt` (`ActiveSupport::TaggedLogging.logger(STDOUT)`) | verified |
| SSL | `config.assume_ssl = false`, `config.force_ssl = false`. The generated values are true because the app was made with `--skip-kamal`. With Kamal, the template leaves both lines commented out. | `production.rb.tt` (both lines are inside `if skip_kamal?`), ADR 0042 section 9 (no TLS, no proxy) and section 5 | verified |
| `SECRET_KEY_BASE` | a fixed value in `fwbench.json`, shared by the seed and the measured container | ADR 0042, section 8.6, item 3 ("The secret keys are fixed values that the measured container shares") | verified |
| Workers, 1 core | `WEB_CONCURRENCY=0` (Puma single mode). ADR 0042 section 19 says `WEB_CONCURRENCY=1`. This sheet follows the Puma advice, and the ADR text needs a fix (see "Corrections"). Puma reads `WEB_CONCURRENCY` itself (`puma_options_from_env`), and the Puma default is `workers: 0`. | https://github.com/puma/puma/blob/master/docs/deployment/README.md ("set the number of workers to 0". Single mode is for "MRI but in an environment where only 1 CPU core is available"), https://raw.githubusercontent.com/puma/puma/v8.1.3/lib/puma/configuration.rb | verified |
| Workers, 2 cores | `WEB_CONCURRENCY=2` (cluster mode, one worker for each core) | https://github.com/puma/puma/blob/master/docs/deployment/README.md ("If running Puma with `threads > 1`, allocate 1 CPU core per worker"), https://github.com/puma/puma/blob/master/docs/cluster_mode.md. The author saw 2 workers in the boot log. | verified |
| Preload | on with 2 workers: Puma sets `preload_app` to true when `workers > 1` (and no `prune_bundler`). Off in single mode. | https://github.com/puma/puma/blob/master/docs/cluster_mode.md ("preloading will be enabled by default"), `set_conditional_default_options` in https://raw.githubusercontent.com/puma/puma/v8.1.3/lib/puma/configuration.rb. The author saw "Preloading application" in the boot log. | verified |
| Threads | `RAILS_MAX_THREADS=3` (the generated default, minimum and maximum equal). The sweep tests 3, 5, and 16. Two cores also have the point `t5_narenas2` (see the `MALLOC_CONF` row). | `puma.rb.tt` (URL above): `threads_count = ENV.fetch("RAILS_MAX_THREADS", 3)` and `threads threads_count, threads_count` | verified |
| Database pool | `max_connections` equal to `RAILS_MAX_THREADS` for each worker (the generated `database.yml`, the Rails 8.1 name of the old `pool` key). Total: threads times workers. The largest sweep point is 16 times 2, so 32, below the cap of 40. | https://raw.githubusercontent.com/rails/rails/v8.1.4.1/railties/lib/rails/generators/rails/app/templates/config/databases/postgresql.yml.tt (`max_connections: <%= ENV.fetch("RAILS_MAX_THREADS") { 5 } %>`), `activerecord/lib/active_record/connection_adapters/abstract/connection_pool.rb` (`@max_connections = db_config.max_connections`), https://guides.rubyonrails.org/configuring.html#database-pooling (the guide text still names `pool`) | verified |
| Database URL | `DATABASE_URL`, read by `url:` in the production block. Rails merges the URL into the file values, and the URL wins on a conflict. | `config/database.yml`, https://guides.rubyonrails.org/configuring.html#configuring-a-database (it recommends `url: <%= ENV['DATABASE_URL'] %>` for production) | verified |
| Prepared statements | on (the default of the Active Record adapters, `default_prepared_statements` returns `true`, up to 1000 statements for each connection). The conformance file records the protocol `prepared`. | https://raw.githubusercontent.com/rails/rails/v8.1.4.1/activerecord/lib/active_record/connection_adapters/abstract_adapter.rb, https://guides.rubyonrails.org/configuring.html (`statement_limit`). The API page of the PostgreSQL adapter does not mention the key. | verified |
| Memory allocator | jemalloc through `LD_PRELOAD` (the generated `Dockerfile`) | `Dockerfile.tt` (the `ln -s ... libjemalloc.so` line and `LD_PRELOAD="/usr/local/lib/libjemalloc.so"`) | verified |
| `MALLOC_CONF` (jemalloc arenas) | unset by default. jemalloc 5.3.0 then uses 1 arena when it sees one CPU, and 4 arenas for each CPU otherwise. The image measured `opt.narenas` 1 with `--cpuset-cpus=2` and 8 with `--cpuset-cpus=2,3` (`MALLOC_CONF=stats_print:true`, 2026-11-28). The 2 core sweep has the point `t5_narenas2` with `MALLOC_CONF=narenas:2`, and the image then shows `opt.narenas: 2`. The 1 core sweep has no arena point, because the default is already 1 arena. `MALLOC_ARENA_MAX` is a glibc variable and has no effect with the jemalloc preload, so the sweep does not use it. | https://jemalloc.net/jemalloc.3.html (`MALLOC_CONF`, `opt.narenas`: "four times the number of CPUs, or one if there is a single CPU"), https://man7.org/linux/man-pages/man3/mallopt.3.html (`MALLOC_ARENA_MAX` belongs to the glibc `malloc`), ADR 0042, section 10, item 11 | verified (the setting takes effect in the image). The memory effect is not measured. |
| Session store | the database `sessions` table of `bin/rails generate authentication`, and a signed permanent cookie `session_id` | https://raw.githubusercontent.com/rails/rails/v8.1.4.1/railties/lib/rails/generators/rails/authentication/templates/app/controllers/concerns/authentication.rb.tt (`Session.find_by(id: cookies.signed[:session_id])`, `cookies.signed.permanent[:session_id]`), https://guides.rubyonrails.org/security.html (the generator adds the `user` and `session` tables) | verified |
| Session lifetime | 631,152,000 s in `fwbench.json`. The cookie is permanent (`expires = 20.years.from_now`). The session row has no expiry. `20.years.from_now` adds 20 calendar years, not 20 times 365.2425 days (631,139,040 s). A real sign-in at 2026-11-28 23:07:43 UTC gave `expires=Wed, 28 Nov 2046 23:07:43 GMT`, which is 7,305 days or 631,152,000 s. A start date with only 4 leap days in the next 20 years gives 7,304 days (631,065,600 s). The earlier value 631,138,519 matched none of these. | https://raw.githubusercontent.com/rails/rails/v8.1.4.1/actionpack/lib/action_dispatch/middleware/cookies.rb (`PermanentCookieJar`), https://api.rubyonrails.org/classes/ActiveSupport/Duration.html (`from_now`, `since`) | verified (2026-11-28, the `Expires` header of a real `Set-Cookie`) |
| Rate limit | the sign-in keeps the generated limit of 10 in 3 minutes, counted for each client address in the cache store. `AUTH_RATE_LIMIT=off` removes it. The mapping sets it in `seed_env`. The runner also passes `seed_env` to the W3 container (`scripts/perf/fw/runner/protocol.py`, the W3 run), so W3 runs with the limit off. When the limit is on, each sign-in also increments a counter in the file cache store (a disk write). | https://raw.githubusercontent.com/rails/rails/v8.1.4.1/railties/lib/rails/generators/rails/authentication/templates/app/controllers/sessions_controller.rb.tt (`rate_limit to: 10, within: 3.minutes`), https://raw.githubusercontent.com/rails/rails/v8.1.4.1/actionpack/lib/action_controller/metal/rate_limiting.rb (`store: cache_store`) | verified (the limit, the switch, and the W3 setting of the runner) |
| Cache store | `ActiveSupport::Cache::FileStore` (the Rails default without Solid Cache: "Defaults to `:file_store`"). Only the rate limit uses it. | https://guides.rubyonrails.org/configuring.html (`config.cache_store`), `rate_limiting.rb` (URL above). The author measured the class with `rails runner`. | verified |
| Response cache | none. `Rack::ETag` and `Rack::ConditionalGet` are in the default stack. They compute an ETag but answer 304 only to a conditional request. | https://raw.githubusercontent.com/rails/rails/v8.1.4.1/railties/lib/rails/application/default_middleware_stack.rb (both are added without a condition), the middleware list below | verified |
| Health route | `GET /healthz`, `render plain: "ok"` in a controller that inherits `ApplicationController` | `app/controllers/healthz_controller.rb` | verified |
| Data path | `Note.where(user_id: Current.user.id).order(:id).limit(limit).as_json(only: ...)` with `render json:`. The value `limit` is the query parameter, clamped to 1 to 100 (50 in the benchmark). No Jbuilder. | `app/controllers/api/notes_controller.rb`, ADR 0042, section 10, items 6 and 8 | verified |

## Middleware

The Rack stack of the production app (`bin/rails middleware` in the image):
`Rack::Sendfile`, `ActionDispatch::Static`, `ActionDispatch::Executor`, `Rack::Runtime`, `Rack::MethodOverride`, `ActionDispatch::RequestId`, `ActionDispatch::RemoteIp`, `Rails::Rack::SilenceRequest`, `Rails::Rack::Logger`, `ActionDispatch::ShowExceptions`, `ActionDispatch::DebugExceptions`, `ActionDispatch::Callbacks`, `ActionDispatch::Cookies`, `ActionDispatch::Session::CookieStore`, `ActionDispatch::Flash`, `ActionDispatch::ContentSecurityPolicy::Middleware`, `Rack::Head`, `Rack::ConditionalGet`, `Rack::ETag`, `Rack::TempfileReaper`.

The review compared this list with `default_middleware_stack.rb` of Rails 8.1.4.1 (https://raw.githubusercontent.com/rails/rails/v8.1.4.1/railties/lib/rails/application/default_middleware_stack.rb). The list and the order match the conditions of the file for this configuration:
- `ActionDispatch::HostAuthorization` is absent because `config.hosts` is empty.
- `ActionDispatch::AssumeSSL` and `ActionDispatch::SSL` are absent because both SSL settings are off.
- `ActionDispatch::Reloader` is absent because reloading is off.
- `ActionDispatch::ActionableExceptions` is absent because `consider_all_requests_local` is false.
- `ActionDispatch::PermissionsPolicy::Middleware` is absent because the app sets no `config.permissions_policy`.
- `Rails::Rack::SilenceRequest` is present because `config.silence_healthcheck_path` is set.
- The Rails default `/up` route stays in the app. It is not part of the measured routes.

The controller stack of every route: the `Authentication` concern, `allow_browser versions: :modern`, `stale_when_importmap_changes`, and the forgery protection (off only for the two JSON `POST` routes).

## Password hash

| Row | Library | Backend | Parameters | State |
|---|---|---|---|---|
| Headline, W3 Table 2 | `has_secure_password` with bcrypt 3.1.22 | the C extension of the bcrypt gem | cost 12 (`BCrypt::Engine.cost` in production). Source: https://github.com/bcrypt-ruby/bcrypt-ruby ("The default cost factor used by bcrypt-ruby is 12"), `activemodel/lib/active_model/secure_password.rb` (`min_cost` is false outside tests, so the cost is `BCrypt::Engine.cost`) | verified |
| `variants/argon2`, W3 Table 1 | argon2 2.3.3 through ffi | phc-winner-argon2 `ref.c`, built in the image with `-pthread -O3`. The gem does not use the upstream `Makefile`. Its own `ext/argon2_wrap/Makefile.real` tests `src/opt.c`, a path that does not exist in that directory. So the test always fails, and the gem always builds `ref.c`, on every architecture (https://raw.githubusercontent.com/technion/ruby-argon2/v2.3.3/ext/argon2_wrap/Makefile.real). On arm64 the upstream `opt.c` needs SSE, so the result is the same. The author saw that arm64 builds `ref.c`. | argon2id, m=65536 KiB, t=3, p=4. The gem takes `m_cost` as a power of 2, and `m_cost: 16` gives `m=65536` (https://github.com/technion/ruby-argon2). | verified: the hashes in the database start with `$argon2id$v=19$m=65536,t=3,p=4$`. The author measured one hash at 36 ms wall time and 100 ms CPU time, so the 4 lanes run in parallel. The reviewer did not repeat the timing. |

Rails 8.1 `has_secure_password` supports only bcrypt. The argon2 row replaces two methods in `app/models/concerns/argon2_password.rb`. The validations, `authenticate_by`, and the sessions stay the ones of Rails.
The argon2 `password=` calls `super` first, so a sign-up also computes a bcrypt hash (cost 12) before the argon2 hash. The sign-in of W3 checks only the argon2 hash, so W3 does not pay this cost. The seed does.

## Image

The reviewer ran no container. The values in this section are the measurement of the author.

| Item | Value |
|---|---|
| Tag | `fwbench-app-rails:1` |
| Architecture | arm64 |
| Size | 425 MB (425272969 bytes, `docker image inspect`) |
| Main runtime binary | `/usr/local/bin/ruby` |

## Conformance (2026-11-28, `appcheck.sh` slot 1)

The author ran the check. The reviewer did not repeat it.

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

## Corrections of the review (2026-11-28)

1. Workers, 1 core: ADR 0042 section 19 says `WEB_CONCURRENCY=1`. The app uses `0` (Puma single mode), as the Puma deployment guide advises for one core. The generated `config/puma.rb` comment says "The default is already 1". This is wrong for Puma 8.1.3, where `workers` defaults to 0. The ADR text needs an update.
2. SSL: the generated values are true only because of `--skip-kamal`. The sheet now says so.
3. Database pool: the key is `max_connections` in the Rails 8.1 template. The Rails guide text still names `pool`. The sheet now cites the template and `connection_pool.rb`.
4. Prepared statements: the API page of the PostgreSQL adapter does not mention the setting. The sheet now cites `abstract_adapter.rb` and the guide.
5. Session store: the Rails security guide does not cover the cookie of the generator. The sheet now cites `authentication.rb.tt`.
6. Session lifetime: the number in `fwbench.json` does not match `20.years` or 20 calendar years. The row is "not verified".
7. Rate limit: the sheet said that `AUTH_RATE_LIMIT=off` covers W3. The descriptor sets it only for the seed. The row now says so.
8. Data path: the query uses the `limit` parameter (clamped to 1 to 100), not a fixed `limit(50)`.
9. YJIT: `RUBY_YJIT_ENABLE=0` does not turn YJIT off, because Rails enables YJIT itself.
10. `MALLOC_ARENA_MAX`: the variable has no effect with jemalloc. The row stays "not verified".
11. Threads: the descriptor sweep has two more points than the row said (`t5-arena2` and `t5-nojit`).

Second review (2026-11-28):
12. Argon2 backend: the gem builds with its own `Makefile.real`, not with the upstream `Makefile`. Its `opt.c` test always fails, so the gem always builds `ref.c`. The row now cites the gem file.
13. The first review said that `variants/raw/fwbench.json` has 4 sweep points for 1 core. This is wrong. All three descriptors have the same 5 points for 1 core and the same 4 points for 2 cores. The open point is removed.
14. Workers, 1 core: the quote of the Puma deployment guide now matches the guide text.
15. Rate limit: when the limit is on, each sign-in also writes a counter to the file cache store. This adds a disk write to each W3 request.

Fairness fixes (2026-11-28, unit AF):
16. Rate limit and W3: closed. The runner passes `seed_env` of the mapping to the W3 container, so W3 runs with `AUTH_RATE_LIMIT=off`. No descriptor change is necessary.
17. The sweep point `t5-nojit` is removed from all three descriptors. `RUBY_YJIT_ENABLE=0` did not turn YJIT off, and ADR 0042, section 10, item 2 requires YJIT on.
18. The sweep point `t5-arena2` (`MALLOC_ARENA_MAX=2`) is removed from all three descriptors, because glibc reads that variable and jemalloc does not. The 2 core sweep has `t5_narenas2` (`MALLOC_CONF=narenas:2`) in its place. The 1 core sweep has no replacement, because jemalloc already uses 1 arena there.
19. Session lifetime: `session_lifetime_s` is now 631,152,000 in all three descriptors, from the `Expires` header of a real sign-in.

## Open points for the author (code or descriptor changes, not made by the review)

- ADR 0042 section 19: change `WEB_CONCURRENCY=1` to `WEB_CONCURRENCY=0` for Rails at 1 core, and close the "to verify in issue #88" mark.
