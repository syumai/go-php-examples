# go-php examples

Runnable applications using [go-php](https://github.com/syumai/go-php).
Start with [Laravel](laravel/basic) for a front controller, or [gphp](gphp) to run a PHP script.
Each example is a standalone directory with its own Go module. Copy just that directory and follow its README. The first run
downloads dependencies. No sibling checkout, system PHP installation
or global Composer command is required for the local examples.

## Quick start

Install gphp once with Go 1.27.5+ if needed.

```sh
go install github.com/syumai/go-php/cmd/gphp@v0.1.0
```

Each example pins [go-php v0.1.0](https://github.com/syumai/go-php/releases/tag/v0.1.0) in its own go.mod. The default runtime is
[phpwasm2go v0.3.1](https://github.com/syumai/phpwasm2go/tree/v0.3.1).

When `vendor/` is missing, gphp installs packages from the lock file on first use.
From `commonmark/` run

```sh
gphp http run -addr 127.0.0.1:8080 public/index.php
```

Open http://127.0.0.1:8080/ and submit some Markdown. Stop the server
and package the application, including its dependencies, with

```sh
gphp http build -o ../commonmark-server public/index.php
../commonmark-server -addr 127.0.0.1:8080
```

All 11 examples with a checked-in `public/index.php` support both commands.
The PHP extensions required by these apps are built into gphp.
In gphp/ you can also run `go tool gphp test` with the version in go.mod.
Run `make run` in [wordpress](wordpress) for a local SQLite site. The
separate [nextjs-wordpress](nextjs-wordpress) example uses MySQL. Embed
uses a Go callback, and Laravel.io runs upstream tests in a temporary checkout.

## Go integration

To run the custom Go handler in `symfony/`, install the PHP packages first.
Use `-mod=readonly` to keep Go from treating PHP's `vendor/` as Go modules.

```sh
gphp mod download --locked --no-dev
go test -mod=readonly ./...
go run -mod=readonly .
```

Open http://127.0.0.1:8080/bay.
The locked installer fetches two pinned Composer runtime classes and
their license, without downloading or running the Composer PHAR.
Move any vendor/ created by an older installer aside before reinstalling.
Laravel.io documents its remaining platform exceptions.
Extensions, Laravel.io and both WordPress examples use Make for setup and testing. Laravel.io needs
Git. WordPress requires Go 1.27.5+ and downloads verified upstream archives
with curl, shasum and tar. The SQLite example also needs unzip. Native PHP comparisons,
Next.js builds and Vercel deployment have separate prerequisites.

## Verification

Install gphp first. Both scripts use isolated directories copied from the Git index.

- `./scripts/check-standalone.sh` runs all 16 examples using gphp and Go.
  Set `CHECK_NATIVE=1` to include native builds with a host C toolchain.
  See [Extensions](extensions) for Linux dependencies.
- `./scripts/check-gphp.sh` exercises the installed gphp with curl, first
  against the development server and then against an executable after
  removing the example copy. Set PORT to override port 18374.

The compatibility directory compares upstream projects with native PHP.

## Frameworks and libraries

| Example | What it demonstrates |
| --- | --- |
| [Laravel](laravel/basic) | A multi-page walking guide with Blade, route details, a trip planner and a JSON API |
| [Laravel.io](laravel/laravel-io) | Run 224 upstream Pest tests (one upstream skip) using FreeType, PDO SQLite and OpenSSL with gphp, go-php and PHP CLI |
| [WordPress](wordpress) | Serve a regular WordPress directory with Go and a local SQLite database |
| [Next.js + WordPress](nextjs-wordpress) | Mount WordPress on a Next.js Go Route Handler with MySQL and optional Vercel deployment |
| [Symfony + Twig](symfony) | Match a route with Symfony Routing, read the request with HttpFoundation and render a Twig view. |
| [Slim](slim) | Filter cycling routes with a PSR-7 JSON API. |
| [GraphQL PHP](graphql-php) | Select ride fields from a typed schema using a GraphQL variable. |
| [CommonMark](commonmark) | Preview a Markdown form with raw HTML stripped and unsafe links disabled. |
| [Dompdf](dompdf) | Render an A5 cycling guide as a PDF in memory. |
| [Intervention Image](intervention-image) | Draw a PNG distance chart with the GD driver. |
| [PhpSpreadsheet](phpspreadsheet) | Create an Excel workbook with line items, formulas and a calculated total. |
| [League CSV](league-csv) | Read a CSV file with quoted fields and aggregate distance by route. |
| [Cron Expression](cron-expression) | Calculate the next three scheduled runs in Asia/Tokyo from a fixed Friday morning. |

## Go integration and CLI

| Example | What it demonstrates |
| --- | --- |
| [gphp](gphp) | Run, test, build and serve a multi-file PHP script with the CLI. |
| [Extensions](extensions) | Pack an itinerary with guest extensions and optionally combine PECL and PIE packages using native link and load modes. |
| [Embed](embed) | Package a PHP receipt generator with a Go callback in one executable. |

## Compatibility

The [test report](compatibility/RESULTS.md) compares 10,198 upstream tests,
75 library operations and 11 CLI commands with native PHP.

The framework examples use different PHP extension subsets. See each README for
the supported features and build dependencies. Both the [WordPress](wordpress/WORDPRESS-LICENSE.txt) and
[Next.js + WordPress](nextjs-wordpress/WORDPRESS-LICENSE.txt) examples include the WordPress license and credits.
