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
cp sqlite.php "$work/baseline.php"
set -- --colors=never
while IFS= read -r suite; do
    set -- "$@" "$suite"
done < suites.txt
cd "$work/app"
run_suite() {
    label=$1
    shift
    # Only clear generated files inside the disposable upstream checkout.
    git clean -qfdx -e vendor/
    cp "$work/baseline.php" database/migrations/2024_01_01_000000_sqlite.php
    echo "Running $label"
    if ! "$@" >"$work/output" 2>&1; then
        cat "$work/output"
        exit 1
    fi
    cat "$work/output"
    grep -Fxq 'OK (222 tests, 509 assertions)' "$work/output"
    git diff --exit-code -- tests app composer.lock
}
run_suite gphp env -i PHP_PATH=/gphp TMPDIR=/tmp DB_CONNECTION=sqlite DB_DATABASE=:memory: \
    "$work/gphp" run -root . vendor/bin/pest "$@"
run_suite go-php "$work/check" "$PWD" "$@"
run_suite 'PHP CLI' env -i PATH="$PATH" TMPDIR="$work" DB_CONNECTION=sqlite DB_DATABASE=:memory: \
    "$(command -v php)" vendor/bin/pest "$@"
