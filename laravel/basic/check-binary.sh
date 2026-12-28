#!/bin/sh
# Build a server, then exercise it from a directory without PHP or vendor files.
set -eu
work=$(mktemp -d)
server=""
cleanup() {
    if [ -n "$server" ]; then kill "$server" 2>/dev/null || true; wait "$server" 2>/dev/null || true; fi
    rm -rf "$work"
}
trap cleanup EXIT
gphp http build -o "$work/walks" public/index.php
gphp licenses -binary "$work/walks" >"$work/notices.txt"
grep -Fq 'Composer "laravel/framework"' "$work/notices.txt"
grep -Fq '===== LICENSE.gmp =====' "$work/notices.txt"
grep -Fq '===== LICENSE.icu =====' "$work/notices.txt"
grep -Fq "===== LICENSE.libzip =====" "$work/notices.txt"
grep -Fq "===== LICENSE.libmagic =====" "$work/notices.txt"
grep -Fq "===== LICENSE.libiconv =====" "$work/notices.txt"
cd "$work"
addr=127.0.0.1:${PORT:-18373}
./walks -addr "$addr" >server.log 2>&1 &
server=$!
sleep 1
url="http://$addr"
curl --retry 5 --retry-connrefused --retry-delay 1 -fsS "$url/?minutes=40" -o page.html
kill -0 "$server"
grep -q Yanaka page.html
if grep -q Sumida page.html; then exit 1; fi
grep -Fq 'href="/walks/yanaka"' page.html
curl -fsS "$url/walks/kanda" -o detail.html
grep -Fq 'href="/plan?walk=kanda"' detail.html
curl -fsS "$url/plan?walk=kanda" -o plan.html
grep -Fq 'value="kanda" selected' plan.html
curl -fsS "$url/itinerary?walk=kanda&start=09%3A00&pause=15" -o itinerary.html
grep -Fq '<time>10:05</time>' itinerary.html
test "$(curl -sS -o invalid.html -w '%{http_code}' "$url/itinerary?walk=kanda")" = 422
grep -Fq 'role="alert"' invalid.html
curl -fsS "$url/api/walks/kanda" | grep -q '"name":"Kanda"'
curl -fsS -d 'minutes=60' "$url/api/plan" | grep -Fq '["yanaka","kanda"]'
curl -fsS -H 'Content-Type: application/json' -d '{"minutes":60}' "$url/api/plan" | grep -Fq '["yanaka","kanda"]'
test "$(curl -sS -o /dev/null -w '%{http_code}' -d 'minutes=500' "$url/api/plan")" = 422
echo "Standalone Laravel server passed"
