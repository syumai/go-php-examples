# go-php examples

Runnable applications using [go-php](https://github.com/syumai/go-php).
Start with [Laravel](laravel) for a front controller, or [gphp](gphp) to run a PHP script.
Each example is a standalone directory with its own launcher and Go
module. Copy just that directory and follow its README. The first run
downloads dependencies. No sibling checkout, system PHP installation
or global Composer command is required for the local examples.

## Quick start

Install gphp once with Go 1.25+ if needed.

```sh
go install github.com/syumai/go-php/cmd/gphp@v0.0.0-20261228150523-ab0d64f4261f
```

With gphp on your PATH, run a PHP application directly. From `commonmark/` run

```sh
gphp mod download --locked --no-dev
gphp http run public/index.php
```

Alternatively, use Go 1.25+ (1.26+ for WordPress) and a POSIX shell to
test and run the Go integration. In `symfony/` run

```sh
./local test
./local
```

Open http://127.0.0.1:8080/bay. The launcher uses Go Modules to build
the pinned gphp and installs the packages in composer.lock on first use.
The locked installer fetches two pinned Composer runtime classes and
their license, without downloading or running the Composer PHAR.
Move any vendor/ created by an older installer aside before reinstalling.
See each README for any platform checks skipped by the example.
Laravel.io also needs Git. WordPress downloads verified upstream archives
with curl, shasum and tar and uses SQLite locally. Native PHP comparisons,
Next.js builds and Vercel deployment have separate prerequisites.

Run `./scripts/check-standalone.sh` to check examples in isolated
directories from the Git index. The compatibility directory is a separate
development suite for comparing upstream projects with native PHP.

## Frameworks and libraries

| Example | What it demonstrates |
| --- | --- |
| [Laravel](laravel) | A Go HTTP server running Laravel routes, Blade, form validation and JSON responses |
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
