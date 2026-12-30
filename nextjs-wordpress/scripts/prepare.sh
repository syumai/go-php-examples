#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
if [ ! -f site/wp.zip ]; then
    sh scripts/bundle.sh
fi
