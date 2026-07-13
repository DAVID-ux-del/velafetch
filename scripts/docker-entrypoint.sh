#!/bin/sh
# VelaFetch Docker entrypoint.
#
# `exec` replaces the shell with velafetch-core so signals (SIGTERM on
# `docker stop`) reach the Go process directly — no shell wrapper in the
# middle that would swallow them. `"$@"` forwards any extra args passed
# via `docker run ... velafetch-core --foo=bar`, letting callers override
# individual flags without replacing the whole command.
set -e

exec velafetch-core \
  --port=8899 \
  --static-dir=/app/static \
  --enable-auth \
  --db-path=/app/velafetch/data/velafetch.db \
  --config-dir=/app/velafetch/data \
  --log-dir=/app/velafetch/logs \
  --local-dir=/app/velafetch/downloads \
  --deps-dir=/app/deps \
  "$@"
