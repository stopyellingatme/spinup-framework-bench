#!/bin/sh
# serve: build the config cache from the environment, then run Octane on FrankenPHP.
# migrate: run the Laravel migrations.
# The descriptor sets OCTANE_WORKERS, OCTANE_MAX_REQUESTS, and PHP_MEMORY_LIMIT.
set -eu
cd /app
# Laravel reads one database URL in DB_URL. The benchmark gives DATABASE_URL.
export DB_URL="${DB_URL:-${DATABASE_URL:-}}"
case "${1:-serve}" in
  serve)
    # The config cache holds the values of the environment, so it is made at the start.
    php artisan config:cache --no-interaction > /dev/null
    exec php artisan octane:start --server=frankenphp --no-interaction \
      --host=0.0.0.0 --port="${PORT:-8000}" \
      --workers="${OCTANE_WORKERS}" --max-requests="${OCTANE_MAX_REQUESTS:-500}"
    ;;
  migrate)
    exec php artisan migrate --force --no-interaction
    ;;
  *)
    exec "$@"
    ;;
esac
