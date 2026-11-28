#!/bin/sh
# serve (the default): start the server. migrate: apply the Drizzle migrations.
set -e
case "${1:-serve}" in
  serve) exec node cluster.cjs ;;
  migrate) exec node migrate.mjs ;;
  *) exec "$@" ;;
esac
