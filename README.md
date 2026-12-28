# go-php examples

Runnable applications using [go-php](https://github.com/syumai/go-php).
Start with [Laravel](laravel) for a front controller, or [gphp](gphp) to run a PHP script.
Each example is a standalone directory with its own Go module, launcher
and offline dependencies. Copy the complete directory to another machine.
A parent checkout, PHP installation, Composer and remote services are
unnecessary for the local examples.

## Quick start

Use Go 1.25+ (1.26+ for WordPress), a POSIX shell and tar. From the
example directory, follow its README. For example, in `symfony/` run

```sh
./local test
./local
```

Open http://127.0.0.1:8080/bay. Stop the server before starting another
example on port 8080. See the individual READMEs for the CLI, embedded
receipt and Laravel.io test runner. The optional PHP CLI comparisons,
Next.js build and Vercel deployment have separate prerequisites.

Go may print "downloading" when populating an empty cache. The launcher
only reads module archives from the example's `offline/proxy/` directory.
The copies share identical Git objects, but each checkout needs disk space
for its own self-contained files. The compatibility directory is a separate
development suite for comparing upstream projects with native PHP.

Run `./scripts/check-standalone.sh` to check the staged directories one
at a time with fresh module caches. Each example includes dependency
provenance in `offline/README.md`. Read its notices before redistribution.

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
55 library operations and 11 CLI commands with native PHP.

The framework examples use different PHP extension subsets. See each README for
the supported features and build dependencies. The WordPress example retains
its [license and credits](wordpress/WORDPRESS-LICENSE.txt).
