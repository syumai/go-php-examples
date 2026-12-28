# Offline dependencies

The local Go file proxy contains the modules used by this example, pinned
in go.mod and go.sum. The Go toolchain checks module content against go.sum.
The launcher disables remote lookup and the online checksum service for
this process. Keep the proxy files with the example. No symlinks to another
checkout are required.

The [go-php source](https://github.com/syumai/go-php/tree/eb4ed3d504e3fbb0f28e59a08634623576311d6d)
and third-party notices are included in the module ZIP. The original Go
runtime project code is MIT licensed. The interpreter embeds LGPL libraries.
See GO-PHP-NOTICES.txt for terms and relinking requirements. Its matching
[php-wasm recipe](https://github.com/syumai/php-wasm/tree/91ccf1374)
pins the PHP, GMP and other source archives and documents `make sources`.
Review downstream application and asset terms separately.

The vendor tree in php.tar.gz comes from this example's composer.lock.
It was installed with Composer 2 using `install --no-dev --no-plugins
--no-scripts --prefer-dist` in an empty directory containing the Composer
manifest and lockfile. The packages include their upstream license files.
