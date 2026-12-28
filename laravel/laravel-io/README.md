# Laravel.io application tests

Run the [community portal's Pest tests](https://github.com/laravelio/laravel.io/tree/b9f773bcd49b2e7a2cd06adac5c0c3ab26b2768e/tests)
with Laravel 13.49.0 and PHP 8.6.1. The same [test selection](suites.txt)
runs through the Go library, gphp and native PHP CLI. Each process uses a
new SQLite database in memory. PHP handles session cookie encryption through
its OpenSSL extension in all three runs.

The [published interpreter](https://github.com/syumai/go-php/commit/eb4ed3d504e3fbb0f28e59a08634623576311d6d)
includes intl, GMP, PDO SQLite, OpenSSL and GD with FreeType. The example uses no PHP function replacements.

| Runtime | Passed | Assertions | Errors | Skips | PHPUnit time |
| --- | ---: | ---: | ---: | ---: | ---: |
| go-php | 223 | 514 | 0 | 1 | 15.542 s |
| gphp | 223 | 514 | 0 | 1 | 14.834 s |
| PHP CLI | 223 | 514 | 0 | 1 | 5.317 s |

Times are from one run on macOS arm64 with Go 1.27.5 and cgo disabled.
These times exclude dependency installation and compilation and are not isolated benchmarks.

## Run offline

Use Go 1.25+, a POSIX shell and tar. Run from this directory. The bundled
application and its locked test dependencies are extracted into a fresh
temporary tree for each runtime. The PHP CLI reference run is optional.

```sh
./local
```

Both gphp and the Go library should report 224 tests, 514 assertions
and one upstream skip. No Git checkout, Composer or database server is
required. The fixture excludes proprietary livewire/flux. See
[offline/README.md](offline/README.md) for the exact scope and licenses.

## Optional comparison with native PHP

Use Go 1.25+, Git, Composer 2 and PHP CLI with GD (FreeType), PDO SQLite, OpenSSL and the
extensions required by the app's lockfile. Run from this directory on a
machine where you trust the upstream code.

```sh
./check.sh
```

The script checks out a pinned revision into a temporary directory and
installs its locked dependencies. The app declares PHP 8.5.*. Composer
ignores the PHP upper bound for this PHP 8.6.1 comparison. The script
cleans generated files between runs and checks exit codes, exact test
and assertion counts, and the upstream source diff.

## Database setup

Laravel.io keeps its early schema in a MySQL dump. The later migrations
assume those tables already exist. The script adds [one migration](sqlite.php)
to the temporary checkout. It translates the dump's table definitions,
foreign keys and indexes for SQLite. Laravel creates the migration repository
and runs the remaining upstream migrations. The application and its test
files stay unchanged.

The [Go runner](main.go) exposes only the CLI and test environment settings
to the guest. PHP_PATH keeps Symfony from launching a shell to locate the
PHP executable. The guest supplies its default temporary directory. The runner sets DB_CONNECTION
to sqlite and DB_DATABASE to :memory:.

## Coverage

The selection covers all Unit tests, all Integration files, and the User and PastebinRedirect
Feature tests. It exercises Markdown and HTML processing, the sitemap
Artisan command, Eloquent models and queries, the article API,
validation and jobs. It includes creating and
updating articles, submitting drafts for approval, creating replies,
deleting threads and exercising Laravel's HTTP redirects.

GenerateSocialShareImageTest exercises GD and FreeType using the application's
font. The upstream suite explicitly skips the article image test on every
runtime. The runner checks the identity of the skipped test.

This is a SQLite compatibility check. It does not cover MySQL-specific
behavior, browser tests, production deployment or the entire upstream suite.
