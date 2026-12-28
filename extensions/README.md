# Pack an itinerary with PHP extensions

Copy this directory and run the commands here with Go 1.27.5 or later.
`go tool gphp` uses the version pinned in go.mod. The first build downloads
the [SDK runtime](https://github.com/syumai/phpwasm2go/tree/v0.2.1-sdk.1).
No system PHP, Composer or C compiler is needed for the first example.

## Guest extensions

The script removes duplicate stops with `Ds\Set`, serializes the ordered
route with igbinary, compresses it with Brotli and checks the restored
route before printing it.

```sh
go tool gphp ext list
go tool gphp run -ext pecl:ds,pecl:igbinary,pecl:brotli itinerary.php
mkdir -p bin
go tool gphp build -ext pecl:ds,pecl:igbinary,pecl:brotli -o bin/itinerary itinerary.php
./bin/itinerary Tokyo Kanda Tokyo Ueno
```

The default route prints `Kanda -> Ueno -> Asakusa`. The executable prints
`Tokyo -> Kanda -> Ueno` with the arguments above. Only the selected guest
extensions are activated. The SDK binary includes all six guest implementations.

## Mix guest and native extensions

Keep ds and igbinary in the guest, switch compression to LZF from PECL
and generate a trip ID with UUID from PIE. Native code runs with host
privileges. Use trusted packages on macOS or Linux with a C compiler
and linker. Linux also needs objcopy and libuuid headers (`uuid-dev` on
Debian), plus libuuid at runtime.

```sh
mkdir -p bin
GPHPNATIVE=link go tool gphp build -ext pecl:ds,pecl:igbinary -ext pecl:lzf,pie:pecl/uuid -o bin/trip-link itinerary.php
GPHPNATIVE=load go tool gphp build -ext pecl:ds,pecl:igbinary -ext pecl:lzf,pie:pecl/uuid -o bin/trip-load itinerary.php
./bin/trip-link
./bin/trip-load
go tool gphp licenses -binary bin/trip-load > bin/notices.txt
```

Each execution adds a new `Trip` line before the route. The default
`link` mode links the native objects into the executable. The `load` mode
extracts embedded shared libraries at runtime and needs an executable
temporary directory. The mode only affects native extensions.

Run `make test` for the guest example and `make test-native` for both
native builds. See the [extension SDK](https://github.com/syumai/go-php/tree/main/ext)
for supported functions and packaging details.
