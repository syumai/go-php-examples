#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
if [ ! -f site/wp.zip ]; then
    sh scripts/bundle.sh
fi
if [ "${1-}" = --sqlite ] && [ ! -f cmd/local/sqlite-plugin.zip ]; then
    tmp=$(mktemp -d)
    trap 'rm -rf "$tmp"' EXIT
    curl -fsSL --retry 3 https://downloads.wordpress.org/plugin/sqlite-database-integration.2.1.16.zip -o "$tmp/plugin.zip"
    echo "ccc69cada05983e6c2dac8c0962b548c437b4c96c00ea41b0e130fc128671391  $tmp/plugin.zip" | shasum -a 256 -c -
    mv "$tmp/plugin.zip" cmd/local/sqlite-plugin.zip
fi
