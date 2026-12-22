#!/usr/bin/env bash
set -euo pipefail
cd /tmp
stop_server() {
  if [[ -n ${pid:-} ]]; then
    kill "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
    pid=
  fi
}
trap stop_server EXIT

for version in Baseline Candidate; do
  for fixture in hello flow; do
    PATH_FILE_CONFIG="/fixtures/$fixture.yaml" PORT=9090 "/binfiles/$version" >server.log 2>&1 &
    pid=$!
    url=http://127.0.0.1:9090
    for _ in {1..100}; do
      if ! kill -0 "$pid" 2>/dev/null; then cat server.log; exit 1; fi
      if curl -s --max-time 1 -o /dev/null "$url/"; then break; fi
      sleep 0.1
    done
    for request in 'GET /hello' 'GET /HELLO' 'POST /hello' 'GET /missing'; do
      read -r method route <<< "$request"
      : > body
      status=$(curl -sS --max-time 4 -X "$method" -D headers -o body -w '%{http_code}' "$url$route") || {
        echo "$version $fixture $request failed" >&2
        grep -m1 'panic serving' server.log >&2 || true
        status=transport-error
        touch failed
      }
      if [[ "$fixture $request" == 'hello GET /hello' && "$status" != 200 ]]; then
        cat server.log
        exit 1
      fi
      {
        echo "$fixture $request $status"
        awk 'tolower($0) ~ /^(content-type|x-flow):/ {sub(/\r$/, ""); print}' headers | sort
        cat body
        echo
      } >> "$version.txt"
    done
    stop_server
  done
done
cat Baseline.txt
diff -u Baseline.txt Candidate.txt
test ! -e failed
echo '8 matching HTTP responses'
