# Laravel.io application tests

Run the [community portal's Pest tests](https://github.com/laravelio/laravel.io/tree/b9f773bcd49b2e7a2cd06adac5c0c3ab26b2768e/tests)
with Laravel 13.49.0 and PHP 8.6.1. The same [test selection](suites.txt)
runs through the Go library, gphp and native PHP CLI. Each process uses a
new SQLite database in memory. PHP handles session cookie encryption through
its OpenSSL extension in all three runs.

The [published interpreter](https://github.com/syumai/go-php/commit/241fb990c2edc35b42b89bf49b9a7a31b171ecf7)
includes PDO SQLite and OpenSSL. The example uses no PHP function replacements.

| Runtime | Passed | Assertions | Errors | Skips | PHPUnit time |
| --- | ---: | ---: | ---: | ---: | ---: |
| go-php | 222 | 509 | 0 | 0 | 31.364 s |
| gphp | 222 | 509 | 0 | 0 | 26.631 s |
| PHP CLI | 222 | 509 | 0 | 0 | 14.246 s |

Times are from one run on macOS arm64 with Go 1.27.5 and cgo disabled.
The compatibility matrix ran concurrently. These times exclude dependency installation and compilation and are not isolated benchmarks.

## Reproduce

Use Go 1.25+, Git, Composer 2 and PHP CLI with PDO SQLite, OpenSSL and the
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

The selection covers all Unit tests, all Integration files except
GenerateSocialShareImageTest.php, and the User and PastebinRedirect
Feature tests. It exercises Markdown and HTML processing, the sitemap
Artisan command, Eloquent models and queries, the article API,
validation and jobs. It includes creating and
updating articles, submitting drafts for approval, creating replies,
deleting threads and exercising Laravel's HTTP redirects.

A separate 224-test run including GenerateSocialShareImageTest.php
reported one error because GD lacks the FreeType function imageftbbox().
The upstream suite explicitly skips the other test in that file.

This is a SQLite compatibility check. It does not cover MySQL-specific
behavior, browser tests, production deployment or the entire upstream suite.
