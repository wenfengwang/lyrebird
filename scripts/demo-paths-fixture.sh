#!/bin/sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
GO=${GO:-go}
PORT=${PORT:-18183}
WORK=${WORK:-$(mktemp -d /tmp/lyrebird-paths-demo.XXXXXX)}

export LYREBIRD_HOME="$WORK/home"

cd "$ROOT"
"$GO" run ./cmd/lyre-fixture -listen "127.0.0.1:$PORT" >"$WORK/fixture.log" 2>"$WORK/fixture.err" &
pid=$!
cleanup() {
  kill "$pid" 2>/dev/null || true
  wait "$pid" 2>/dev/null || true
}
trap cleanup EXIT INT TERM

for _ in $(seq 1 100); do
  if grep -q "LYREBIRD_PROXY=" "$WORK/fixture.log" 2>/dev/null; then
    break
  fi
  sleep 0.1
done

"$GO" run ./cmd/lyre install anthropic -real "$(command -v curl)" -proxy "http://127.0.0.1:$PORT"
"$GO" run ./cmd/lyre install datadog -real "$(command -v curl)" -proxy "http://127.0.0.1:$PORT"
"$GO" run ./cmd/lyre install aws -real "$(command -v aws)" -proxy "http://127.0.0.1:$PORT"

PATH="$LYREBIRD_HOME/bin:$PATH" anthropic -fsS \
  -H 'x-api-key: lyrebird_placeholder_anthropic' \
  https://api.anthropic.com/v1/messages >/dev/null

PATH="$LYREBIRD_HOME/bin:$PATH" datadog -fsS \
  -H 'DD-API-KEY: lyrebird_placeholder_dd_api' \
  -H 'DD-APPLICATION-KEY: lyrebird_placeholder_dd_app' \
  https://api.datadoghq.com/api/v1/validate >/dev/null

PATH="$LYREBIRD_HOME/bin:$PATH" aws --endpoint-url https://s3.amazonaws.com \
  --region us-east-1 s3api list-buckets >/dev/null

"$GO" run ./cmd/lyre exec psql -- psql --version >/dev/null

printf 'paths demo ok: custom header, multi-header, SigV4, and Route B executed through Lyrebird fixtures\n'
