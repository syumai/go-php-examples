# go-php examples

Runnable applications using [go-php](https://github.com/syumai/go-php).
Start with [Laravel](laravel) for a front controller, or [gphp](gphp) to run a PHP script.
Run each example from its own directory. Each Composer project has its own lockfile.

## Quick start

Use Go 1.25 or later and Composer 2. The Composer examples were tested
with PHP 8.6 for dependency installation. The Go server runs the PHP code.

```sh
cd symfony
composer install --no-dev --no-scripts
go test .
go run .
```

Open http://127.0.0.1:8080/bay. To try another example, stop the server
and repeat the steps in that directory. WordPress, gphp and Embed have
separate instructions.

## Frameworks and libraries

| Example | What it demonstrates |
| --- | --- |
| [Laravel](laravel) | A Go HTTP server running Laravel routes, Blade, form validation and JSON responses |
| [Laravel.io](laravel/laravel-io) | Run 224 upstream Pest tests (one upstream skip) using FreeType, PDO SQLite and OpenSSL with gphp, go-php and PHP CLI |
| [Next.js + WordPress](wordpress) | Next.js Go Route Handler and Vercel deployment for full WordPress with the standard installer, block editor and MySQL or MariaDB |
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
55 library operations and 11 CLI commands with native PHP.

The framework examples use different PHP extension subsets. See each README for
the supported features and build dependencies. The WordPress example retains
its [license and credits](wordpress/WORDPRESS-LICENSE.txt).
