#!/bin/sh
# serve: run Gunicorn with the gthread worker. migrate: run the Django migrations.
# The descriptor sets WEB_CONCURRENCY, GUNICORN_THREADS, and DATABASE_POOL_MAX_SIZE.
set -eu
case "${1:-serve}" in
  serve)
    # Gunicorn does not read cgroup limits, so the worker count comes from the descriptor.
    # /dev/shm holds the worker heartbeat files (the Gunicorn FAQ advice for containers).
    exec gunicorn app.wsgi:application \
      --bind "0.0.0.0:${PORT:-8000}" \
      --workers "${WEB_CONCURRENCY}" \
      --worker-class gthread \
      --threads "${GUNICORN_THREADS:-8}" \
      --keep-alive 75 \
      --worker-tmp-dir /dev/shm \
      --log-level warning
    ;;
  migrate)
    exec python manage.py migrate --noinput
    ;;
  *)
    exec "$@"
    ;;
esac
