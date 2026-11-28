#!/bin/sh
# The entrypoint of the benchmark image. It runs in /app (the output of "node ace build").
#   serve:   start the HTTP server (one process, or WEB_CONCURRENCY cluster workers)
#   migrate: run the Lucid migrations
set -eu
case "${1:-serve}" in
  serve) exec node bin/cluster.js ;;
  migrate) exec node ace migration:run --force ;;
  *) exec "$@" ;;
esac
