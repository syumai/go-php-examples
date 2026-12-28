#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
curl -fsSL --retry 3 https://wordpress.org/wordpress-6.9.1.tar.gz -o "$tmp/wp.tar.gz"
echo "85c8436998870e42a39ae7558b096d19d294a0cd2adb7c87ee764db973b01953  $tmp/wp.tar.gz" | shasum -a 256 -c -
tar -xzf "$tmp/wp.tar.gz" -C "$tmp"
CGO_ENABLED=0 go run ./cmd/bundle "$tmp/wordpress"
