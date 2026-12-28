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

app.tar.gz contains [Laravel.io](https://github.com/laravelio/laravel.io/tree/b9f773bcd49b2e7a2cd06adac5c0c3ab26b2768e)
with its application license and Composer dependencies. The fixture omits
repository tooling, hidden root files, .env files and the proprietary livewire/flux
package. Composer autoload metadata was regenerated without Flux.
Filament 5.12.6 and Laravel Nightwatch license files have been restored
from their upstream repositories. See LICENSE.inter for the Inter font.
The application and selected tests retain their original source.
