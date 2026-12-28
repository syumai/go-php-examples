# go-php examples

Runnable applications using [go-php](https://github.com/syumai/go-php).
Start with [Laravel](laravel/basic) for a front controller, or [gphp](gphp) to run a PHP script.
Each example is a standalone directory with its own Go module. Copy just that directory and follow its README. The first run
downloads dependencies. No sibling checkout, system PHP installation
or global Composer command is required for the local examples.

## Quick start

Install gphp once with Go 1.27.5+ if needed.

```sh
go install github.com/syumai/go-php/cmd/gphp@latest
```

To reproduce the tested version, replace `@latest` with
`@v0.0.0-20261228163035-666b9b09b932`. This revision uses
[phpwasm2go v0.1.1](https://github.com/syumai/phpwasm2go/tree/v0.1.1).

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

All 11 examples with a public/index.php support both commands. Dompdf,
Laravel, PhpSpreadsheet and Symfony require the explicit install flags in
their READMEs before the first run.
In gphp/ you can also run `go tool gphp test` with the version in go.mod.
WordPress uses its own Go routing and database integration. Embed uses a Go
callback, and Laravel.io runs upstream tests in a temporary checkout.

## Go integration

To run the custom Go handler in `symfony/`, install the PHP packages first.
Use `-mod=readonly` to keep Go from treating PHP's `vendor/` as Go modules.

```sh
gphp mod download --locked --no-dev --ignore-platform-req=ext-iconv
go test -mod=readonly ./...
go run -mod=readonly .
```

Open http://127.0.0.1:8080/bay.
The locked installer fetches two pinned Composer runtime classes and
their license, without downloading or running the Composer PHAR.
Move any vendor/ created by an older installer aside before reinstalling.
See each README for any platform checks skipped by the example.
Laravel.io and WordPress use Make for setup and testing. Laravel.io needs
Git. WordPress requires Go 1.27.5+ and downloads verified upstream archives
with curl, shasum and tar and uses SQLite locally. Native PHP comparisons,
Next.js builds and Vercel deployment have separate prerequisites.

## Verification

Install gphp first. Both scripts use isolated directories copied from the Git index.

- `./scripts/check-standalone.sh` runs all 14 examples using gphp and Go.
- `./scripts/check-gphp.sh` exercises the installed gphp with curl, first
  against the development server and then against an executable after
  removing the example copy. Set PORT to override port 18374.

The compatibility directory compares upstream projects with native PHP.

## Frameworks and libraries

| Example | What it demonstrates |
| --- | --- |
| [Laravel](laravel/basic) | A Go HTTP server running Laravel routes, Blade, form validation and JSON responses |
| [Laravel.io](laravel/laravel-io) | Run 224 upstream Pest tests (one upstream skip) using FreeType, PDO SQLite and OpenSSL with gphp, go-php and PHP CLI |
| [Next.js + WordPress](wordpress) | Standalone WordPress with SQLite and optional Next.js, MySQL and Vercel deployment |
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
| [Embed](embed) | Package a PHP receipt generator with a Go callback in one executable. |

## Compatibility

The [test report](compatibility/RESULTS.md) compares 10,198 upstream tests,
75 library operations and 11 CLI commands with native PHP.

The framework examples use different PHP extension subsets. See each README for
the supported features and build dependencies. The WordPress example retains
its [license and credits](wordpress/WORDPRESS-LICENSE.txt).
