#!/bin/sh
set -eu
base=${1%/}
check_page() {
  html=$(curl -fsS "$base/$1")
  printf '%s' "$html" | grep -Fq "$2"
  printf '%s' "$html" | grep -Fq 'WordPress 6.9.1 · PHP 8.6.1'
  echo "Passed /$1"
}
check_page '' '<h2>Across the language boundary</h2>'
check_page '?p=1' '<p>Next.js dispatches'
check_page '?p=2' '<h1>A filesystem in a single file</h1>'
check_page '?p=3' 'These posts live in a table called wp_posts.'
test "$(curl -sS -o /dev/null -w '%{http_code}' "$base/?p=0")" = 404
echo "Passed unknown post"
