#!/bin/sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
GO=${GO:-go}
GH=${GH:-gh}
PORT=${PORT:-18181}
TOKEN=${TOKEN:-ghp_real_fixture}
WORK=${WORK:-$(mktemp -d /tmp/lyrebird-gh-demo.XXXXXX)}

export LYREBIRD_HOME="$WORK/home"

"$GO" run ./cmd/lyre-fixture -listen "127.0.0.1:$PORT" -token "$TOKEN" >"$WORK/fixture.log" 2>"$WORK/fixture.err" &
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

cd "$ROOT"
"$GO" run ./cmd/lyre install gh -real "$(command -v "$GH")" -proxy "http://127.0.0.1:$PORT"

PATH="$LYREBIRD_HOME/bin:$PATH" GH_CONFIG_DIR="$WORK/gh-config" gh api user

creds=$(printf 'protocol=https\nhost=github.com\n\n' | PATH="$LYREBIRD_HOME/bin:$PATH" gh auth git-credential get)
username=$(printf '%s\n' "$creds" | awk -F= '$1=="username"{print $2}')
password=$(printf '%s\n' "$creds" | awk -F= '$1=="password"{print $2}')
header=$(printf '%s:%s' "$username" "$password" | base64 | tr -d '\n')

GIT_SSL_CAINFO="$LYREBIRD_HOME/server/ca.pem" \
HTTPS_PROXY="http://127.0.0.1:$PORT" \
git -c credential.helper= \
  -c "http.extraHeader=Authorization: Basic $header" \
  ls-remote https://github.com/wenfengwang/lyrebird.git >/dev/null

printf 'demo ok: real gh and git used placeholders locally, fixture upstream saw only server-held credentials\n'
