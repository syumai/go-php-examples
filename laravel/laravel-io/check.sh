#!/bin/sh
set -eu
cd "$(dirname "$0")"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
offline=no
if [ "${1-}" = --offline ]; then
    offline=yes
    bundle="$PWD/offline/app.tar.gz"
else
    rev=b9f773bcd49b2e7a2cd06adac5c0c3ab26b2768e
    git init -q "$work/app"
    git -C "$work/app" fetch -q --depth=1 https://github.com/laravelio/laravel.io.git "$rev"
    git -C "$work/app" checkout -q --detach "$rev"
    composer --working-dir="$work/app" install --no-interaction --no-plugins --no-scripts \
        --prefer-dist --no-progress --ignore-platform-req=php+
fi
go build -o "$work/check" .
go build -o "$work/gphp" github.com/syumai/go-php/cmd/gphp
cp sqlite.php "$work/baseline.php"
set -- --colors=never --display-skipped
while IFS= read -r suite; do
    set -- "$@" "$suite"
done < suites.txt
run_suite() {
    label=$1
    shift
    # Only clear generated files inside the disposable upstream checkout.
    if [ "$offline" = yes ]; then
        # A fresh upstream tree keeps database state and caches isolated.
        mkdir "$work/tree-$label"
        tar xzf "$bundle" -C "$work/tree-$label"
        cd "$work/tree-$label/app"
    else
        cd "$work/app"
        git clean -qfdx -e vendor/
    fi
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
    if [ "$offline" = no ]; then git diff --exit-code -- tests app composer.lock; fi
}
run_suite gphp env -i PHP_PATH=/gphp DB_CONNECTION=sqlite DB_DATABASE=:memory: \
    "$work/gphp" run -root . vendor/bin/pest "$@"
run_suite go-php "$@"
if [ "$offline" = yes ]; then exit 0; fi
run_suite 'PHP CLI' env -i PATH="$PATH" TMPDIR="$work" DB_CONNECTION=sqlite DB_DATABASE=:memory: \
    "$(command -v php)" vendor/bin/pest "$@"
