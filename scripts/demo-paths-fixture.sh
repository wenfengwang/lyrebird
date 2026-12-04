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
"$GO" run ./cmd/lyre-pg-fixture -listen "127.0.0.1:15432" >"$WORK/pg.log" 2>"$WORK/pg.err" &
pgpid=$!
cleanup() {
  kill "$pid" 2>/dev/null || true
  kill "$pgpid" 2>/dev/null || true
  wait "$pid" 2>/dev/null || true
  wait "$pgpid" 2>/dev/null || true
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
"$GO" run ./cmd/lyre install gcloud -real "$(command -v curl)" -proxy "http://127.0.0.1:$PORT"
"$GO" build -o "$WORK/grpcdemo-real" ./cmd/lyre-grpc-client
"$GO" run ./cmd/lyre install grpcdemo -real "$WORK/grpcdemo-real" -proxy "http://127.0.0.1:$PORT"

PATH="$LYREBIRD_HOME/bin:$PATH" anthropic -fsS \
  -H 'x-api-key: lyrebird_placeholder_anthropic' \
  https://api.anthropic.com/v1/messages >/dev/null

PATH="$LYREBIRD_HOME/bin:$PATH" datadog -fsS \
  -H 'DD-API-KEY: lyrebird_placeholder_dd_api' \
  -H 'DD-APPLICATION-KEY: lyrebird_placeholder_dd_app' \
  https://api.datadoghq.com/api/v1/validate >/dev/null

python3 - "$PORT" "$LYREBIRD_HOME/server/ca.pem" <<'PY'
import socket, sys
port = int(sys.argv[1])
request = (
    "GET http://api.datadoghq.com/live HTTP/1.1\r\n"
    "Host: api.datadoghq.com\r\n"
    "Connection: Upgrade\r\n"
    "Upgrade: lyrebird-stream\r\n"
    "DD-API-KEY: lyrebird_placeholder_dd_api\r\n"
    "DD-APPLICATION-KEY: lyrebird_placeholder_dd_app\r\n"
    "\r\n"
)
sock = socket.create_connection(("127.0.0.1", port), timeout=5)
sock.sendall(request.encode())
chunks = []
while True:
    chunk = sock.recv(4096)
    if not chunk:
        break
    chunks.append(chunk)
    if b"fixture-stream-ok" in b"".join(chunks):
        break
sock.close()
body = b"".join(chunks).decode(errors="replace")
if "101 Switching Protocols" not in body or "fixture-stream-ok" not in body:
    raise SystemExit(body)
PY

PATH="$LYREBIRD_HOME/bin:$PATH" aws --endpoint-url https://s3.amazonaws.com \
  --region us-east-1 s3api list-buckets >/dev/null

token_json=$(PATH="$LYREBIRD_HOME/bin:$PATH" gcloud -fsS \
  -X POST https://oauth2.googleapis.com/token \
  -d 'grant_type=refresh_token&refresh_token=local-placeholder')
printf '%s' "$token_json" | grep 'ya29.lyrebird.placeholder' >/dev/null
PATH="$LYREBIRD_HOME/bin:$PATH" gcloud -fsS \
  -H 'Authorization: Bearer ya29.lyrebird.placeholder' \
  https://storage.googleapis.com/storage/v1/b >/dev/null
PATH="$LYREBIRD_HOME/bin:$PATH" grpcdemo | grep '^pong$' >/dev/null

"$GO" run ./cmd/lyre exec psql -- psql --version >/dev/null
psql 'host=127.0.0.1 port=15432 user=lyrebird dbname=postgres sslmode=disable' -tAc 'select 1 as one' | grep '^1$' >/dev/null

printf 'paths demo ok: custom header, multi-header, Upgrade long connection, OAuth mint, HTTP/2 gRPC, SigV4, Route B, and Postgres wire protocol executed through Lyrebird fixtures\n'
