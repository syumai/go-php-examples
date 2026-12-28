#!/bin/sh
# Exercise each example from the Git index with an empty module cache.
set -eu
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export GOMODCACHE="$work/modules" GOCACHE="$work/build"
for file in */local laravel/laravel-io/local; do
    dir=${file%/local}
    echo "Checking $dir"
    git ls-files -z -- "$dir" | git checkout-index --stdin -z --prefix="$work/copy/"
    mv "$work/copy/$dir" "$work/example"
    if [ "$dir" = laravel ]; then
        # The application must also work without its separate test project.
        rm -rf "$work/example/laravel-io"
    fi
    (
        cd "$work/example"
        case "$dir" in
            gphp)
                test "$(./local run public/index.php Ada)" = "Hello, Ada!"
                ./local test
                ./local build -o bin/hello public/index.php
                test "$(./bin/hello Ada)" = "Hello, Ada!" ;;
            embed)
                ./local test
                ./local build -o bin/receipt .
                ./bin/receipt tea coffee | grep -q '770 JPY' ;;
            laravel/laravel-io) ./local ;;
            *) ./local test ;;
        esac
    )
    rm -rf "$work/example" "$work/copy"
    go clean -modcache
done
