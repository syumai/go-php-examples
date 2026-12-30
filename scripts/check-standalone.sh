#!/bin/sh
# Exercise each example from the Git index in a separate directory.
set -eu
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export GOWORK=off
gphp version
for file in $(git ls-files "*/go.mod"); do
    dir=${file%/go.mod}
    echo "Checking $dir"
    git ls-files -z -- "$dir" | git checkout-index --stdin -z --prefix="$work/copy/"
    mv "$work/copy/$dir" "$work/example"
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
            extensions)
                make test
                if [ "${CHECK_NATIVE:-0}" = 1 ]; then make test-native; fi ;;
            embed)
                go test -count=1 ./...
                go build -o bin/receipt .
                ./bin/receipt tea coffee | grep -q '770 JPY' ;;
            laravel/laravel-io|wordpress|nextjs-wordpress) make test ;;
            *)
                gphp mod download --locked --no-dev
                gphp run -l public/index.php
                if [ -d tests ]; then gphp test tests; fi
                go test -mod=readonly -count=1 ./... ;;
        esac
    )
    rm -rf "$work/example" "$work/copy"
done
