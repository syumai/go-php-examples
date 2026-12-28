#!/bin/sh
set -eu
cd "$(dirname "$0")"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mode=${1-}
rev=b9f773bcd49b2e7a2cd06adac5c0c3ab26b2768e
git init -q "$work/app"
git -C "$work/app" fetch -q --depth=1 https://github.com/laravelio/laravel.io.git "$rev"
git -C "$work/app" checkout -q --detach "$rev"
go build -o "$work/check" .
go build -o "$work/gphp" github.com/syumai/go-php/cmd/gphp
(
    cd "$work/app"
    "$work/gphp" mod download --locked --ignore-platform-req=php+ --ignore-platform-req=php-64bit \
        --ignore-platform-req=ext-curl --ignore-platform-req=ext-zip \
        --ignore-platform-req=ext-fileinfo --ignore-platform-req=ext-iconv
)
cp sqlite.php "$work/baseline.php"
set -- --colors=never --display-skipped
while IFS= read -r suite; do
    set -- "$@" "$suite"
done < suites.txt
run_suite() {
    label=$1
    shift
    # Only clear generated files inside the disposable upstream checkout.
    cd "$work/app"
    git clean -qfdx -e vendor/
    cp "$work/baseline.php" database/migrations/2024_01_01_000000_sqlite.php
    echo "Running $label"
    if [ "$label" = go-php ]; then set -- "$work/check" "$PWD" "$@"; fi
    if ! "$@" >"$work/output" 2>&1; then
        cat "$work/output"
        exit 1
    fi
    cat "$work/output"
    # Only the image comparison disabled in upstream's source may be skipped.
    grep -Fq 'GenerateSocialShareImageTest::__pest_evaluable_social_image_is_generated_for_articles' "$work/output"
    grep -Fxq 'Tests: 224, Assertions: 514, Skipped: 1.' "$work/output"
    git diff --exit-code -- tests app composer.lock
}
run_suite gphp env -i PHP_PATH=/gphp DB_CONNECTION=sqlite DB_DATABASE=:memory: \
    "$work/gphp" run -root . vendor/bin/pest "$@"
run_suite go-php "$@"
if [ "$mode" = --go-only ]; then exit 0; fi
run_suite 'PHP CLI' env -i PATH="$PATH" TMPDIR="$work" DB_CONNECTION=sqlite DB_DATABASE=:memory: \
    "$(command -v php)" vendor/bin/pest "$@"
