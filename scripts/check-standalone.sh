#!/bin/sh
# Exercise each example from the Git index in a separate directory.
set -eu
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export GOWORK=off
gphp version
for file in */go.mod laravel/laravel-io/go.mod; do
    dir=${file%/go.mod}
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
                mkdir -p bin
                test "$(gphp run public/index.php Ada)" = "Hello, Ada!"
                gphp test
                go tool gphp test
                gphp test -c -o bin/greeting.test
                ./bin/greeting.test
                gphp build -o bin/hello public/index.php
                test "$(./bin/hello Ada)" = "Hello, Ada!" ;;
            embed)
                go test -count=1 ./...
                go build -o bin/receipt .
                ./bin/receipt tea coffee | grep -q '770 JPY' ;;
            laravel/laravel-io|wordpress) make test ;;
            *)
                flags=$(sed -n 's/^gphp mod download //p' README.md | tail -1)
                gphp mod download ${flags:?missing install flags}
                gphp run -l public/index.php
                go test -mod=readonly -count=1 ./... ;;
        esac
    )
    rm -rf "$work/example" "$work/copy"
done
