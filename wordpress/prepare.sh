#!/bin/sh
# Install into a new directory and leave existing sites untouched.
set -eu
dest=${1:-public}
if [ -e "$dest" ]; then
    test -f "$dest/wp-settings.php" && test -f "$dest/wp-content/db.php" && test -f "$dest/wp-config.php" && exit 0
    echo "Incomplete WordPress site at $dest. Move it aside before setup." >&2
    exit 1
fi
stage=$(mktemp -d "$(dirname "$dest")/.wp-setup-XXXXXXXX")
trap 'rm -rf "$stage"' EXIT
curl -fsSL --retry 3 https://wordpress.org/wordpress-6.9.1.tar.gz -o "$stage/wp.tar.gz"
curl -fsSL --retry 3 https://downloads.wordpress.org/plugin/sqlite-database-integration.2.1.16.zip -o "$stage/sqlite.zip"
(
    cd "$stage"
    echo '85c8436998870e42a39ae7558b096d19d294a0cd2adb7c87ee764db973b01953  wp.tar.gz' | shasum -a 256 -c -
    echo 'ccc69cada05983e6c2dac8c0962b548c437b4c96c00ea41b0e130fc128671391  sqlite.zip' | shasum -a 256 -c -
    tar -xzf wp.tar.gz
    unzip -q sqlite.zip -d wordpress/wp-content/plugins
    cp wordpress/wp-content/plugins/sqlite-database-integration/db.copy wordpress/wp-content/db.php
)
cp wp-config.php "$stage/wordpress/"
mv "$stage/wordpress" "$dest"
