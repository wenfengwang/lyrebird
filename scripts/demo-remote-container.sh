#!/bin/sh
set -eu

DOCKER=${DOCKER:-docker}
PORT=${PORT:-18184}
SESSION=${LYREBIRD_PROXY_SESSION:-remote-fixture-session}
NAME=${NAME:-lyrebird-remote-demo}

if ! command -v "$DOCKER" >/dev/null 2>&1; then
  echo "docker is required for the remote container demo" >&2
  exit 127
fi

"$DOCKER" build -t lyrebird:prototype .
"$DOCKER" rm -f "$NAME" >/dev/null 2>&1 || true
cleanup() {
  "$DOCKER" rm -f "$NAME" >/dev/null 2>&1 || true
}
trap cleanup EXIT INT TERM

"$DOCKER" run -d --name "$NAME" \
  -e "LYREBIRD_PROXY_SESSION=$SESSION" \
  -p "127.0.0.1:$PORT:8181" \
  lyrebird:prototype serve -listen 0.0.0.0:8181 >/dev/null

for _ in $(seq 1 100); do
  if curl -fsS "http://127.0.0.1:$PORT/_lyrebird/health" >/dev/null 2>&1; then
    break
  fi
  sleep 0.1
done

curl -fsS "http://127.0.0.1:$PORT/_lyrebird/health" | grep '"ok":true' >/dev/null
status=$(curl -sS -o /dev/null -w '%{http_code}' -x "http://127.0.0.1:$PORT" "http://api.github.com/user" || true)
if [ "$status" != "407" ]; then
  echo "expected unauthenticated proxy request to return 407, got $status" >&2
  exit 1
fi

printf 'remote container demo ok: proxy runs in a container and requires the configured session token\n'
