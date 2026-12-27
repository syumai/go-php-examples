#!/bin/sh
set -eu
cd "$(dirname "$0")"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
rev=b9f773bcd49b2e7a2cd06adac5c0c3ab26b2768e
git init -q "$work/app"
git -C "$work/app" fetch -q --depth=1 https://github.com/laravelio/laravel.io.git "$rev"
git -C "$work/app" checkout -q --detach "$rev"
composer --working-dir="$work/app" install --no-interaction --no-plugins --no-scripts \
    --prefer-dist --no-progress --ignore-platform-req=php+
go build -o "$work/check" .
go build -o "$work/gphp" github.com/syumai/go-php/cmd/gphp
cd "$work/app"
run_suite() {
    label=$1
    expected=$2
    shift 2
    echo "Running $label"
    if ! "$@" >"$work/output" 2>&1; then
        cat "$work/output"
        exit 1
    fi
    cat "$work/output"
    grep -Fxq "OK ($expected)" "$work/output"
    git diff --exit-code -- tests app composer.lock
}
set -- --colors=never tests/Unit tests/Integration/Markdown tests/Integration/Helpers \
    tests/Integration/Commands/GenerateSitemapTest.php tests/Feature/UserTest.php
run_suite gphp '72 tests, 134 assertions' env -i PHP_PATH=/gphp TMPDIR=/tmp \
    "$work/gphp" run -root . vendor/bin/pest "$@"
git clean -qfdx -e vendor/
set -- "$@" tests/Feature/PastebinRedirectTest.php
run_suite go-php '74 tests, 138 assertions' "$work/check" "$PWD" "$@"
# Native PHP gets a clean tree without the guest's cached paths.
git clean -qfdx -e vendor/
run_suite 'PHP CLI' '74 tests, 138 assertions' php vendor/bin/pest "$@"
