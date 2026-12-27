#!/bin/sh
set -eu
base=${1%/}
curl -fsS "$base/wp-login.php" | grep 'id="user_login"' >/dev/null
curl -fsS "$base/wp-includes/css/dashicons.min.css" | grep 'dashicons' >/dev/null
curl -fsS "$base/?rest_route=/wp/v2/posts" | grep '^\[' >/dev/null
test "$(curl -sS -o /dev/null -w '%{http_code}' "$base/wp-config.php")" = 404
echo "WordPress smoke checks passed"
