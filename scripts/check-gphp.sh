#!/bin/sh
# Run the documented CLI against isolated copies, then serve each binary alone.
set -eu
cd "$(dirname "$0")/.."
work=$(mktemp -d)
server=
stop_server() {
    if [ -n "$server" ]; then
        kill "$server" 2>/dev/null || true
        wait "$server" 2>/dev/null || true
        server=
    fi
}
cleanup() {
    stop_server
    rm -rf "$work"
}
trap cleanup EXIT
addr=127.0.0.1:${PORT:-18374}
url=http://$addr
request() {
    curl --max-time 20 -fsS "$@" -o "$work/body"
}
check_server() {
    "$@" >"$work/log" 2>&1 &
    server=$!
    i=0
    until curl -s --max-time 5 -o /dev/null "$url/"; do
        i=$((i+1))
        if [ "$i" -ge 60 ] || ! kill -0 "$server" 2>/dev/null; then
            cat "$work/log" >&2
            exit 1
        fi
        sleep 1
    done
    kill -0 "$server"
    case "$dir" in
        commonmark) request -d 'source=Hello+**Tokyo**' "$url/"; match='<strong>Tokyo</strong>' ;;
        cron-expression) request "$url/"; match='2026-12-28T09:00:00+09:00' ;;
        dompdf) request "$url/"; match='%PDF-' ;;
        gphp) request "$url/?name=Ada"; match='Hello, Ada!' ;;
        graphql-php) request -H 'Content-Type: application/json' -d '{"query":"{ ride(id: \"bay\") { name } }"}' "$url/"; match='Tokyo Bay' ;;
        intervention-image) request "$url/"; match='PNG' ;;
        laravel) request "$url/api/walks/kanda"; match='"name":"Kanda"' ;;
        league-csv) request "$url/"; match='"River": 20' ;;
        phpspreadsheet) request "$url/"; match='xl/workbook.xml' ;;
        slim) request -H 'Content-Type: application/json' -d '{"minutes":30}' "$url/plan"; match='Yoyogi Park' ;;
        symfony) request "$url/bay"; match='100 minutes' ;;
        *) echo "Missing HTTP check for $dir" >&2; exit 1 ;;
    esac
    LC_ALL=C grep -aFq "$match" "$work/body"
    stop_server
}
gphp version
root=$PWD
mkdir "$work/standalone"
for entry in */public/index.php; do
    dir=${entry%%/*}
    echo "Checking $dir with gphp http run"
    git ls-files -z -- "$dir" | git checkout-index --stdin -z --prefix="$work/"
    if [ "$dir" = laravel ]; then rm -rf "$work/laravel/laravel-io"; fi
    cd "$work/$dir"
    # Only examples requiring platform overrides need an explicit install.
    flags=$(sed -n '/^## Run the Go integration/q; s/^gphp mod download //p' README.md)
    if [ -n "$flags" ]; then gphp mod download $flags; fi
    check_server gphp http run -addr "$addr" public/index.php
    echo "Checking $dir with gphp http build"
    gphp http build -o "$work/standalone/app" public/index.php
    cd "$work/standalone"
    rm -rf "$work/$dir"
    check_server ./app -addr "$addr"
    rm ./app
    cd "$root"
done
