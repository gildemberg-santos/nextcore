#!/bin/sh
# Runs the Go API on localhost and nginx on the public port.
set -eu

PORT=${PORT:-8080}
API_PORT=${API_PORT:-3000}
export PORT API_PORT

envsubst '${PORT} ${API_PORT}' \
  < /etc/nginx/templates/default.conf.template \
  > /etc/nginx/conf.d/default.conf

PORT=$API_PORT /app/api &
api_pid=$!
nginx -g 'daemon off;' &
nginx_pid=$!

trap 'kill "$api_pid" "$nginx_pid" 2>/dev/null || true' TERM INT

# If either process exits, stop the container so the platform restarts it.
while kill -0 "$api_pid" 2>/dev/null && kill -0 "$nginx_pid" 2>/dev/null; do
  sleep 1
done
kill "$api_pid" "$nginx_pid" 2>/dev/null || true
exit 1
