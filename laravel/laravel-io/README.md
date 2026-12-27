# Laravel.io application tests

Run the community portal's [upstream Pest tests](https://github.com/laravelio/laravel.io/tree/b9f773bcd49b2e7a2cd06adac5c0c3ab26b2768e/tests)
against Laravel 13.49.0 and PHP 8.6.1. The script checks out the pinned app in a
temporary directory, installs its locked dependencies, and clears generated
files between runs. It checks the exit status and exact PHPUnit summary.

| Runtime | Tests passed | Assertions |
| --- | ---: | ---: |
| gphp | 72 | 134 |
| go-php with the test-only cookie adapter | 74 | 138 |
| PHP CLI with OpenSSL | 74 | 138 |

The 72 common cases cover the complete Unit directory, Markdown conversion,
HTML sanitization, the sitemap Artisan command and the user model. The
command test uses Laravel.io's own mock for the crawler. Two additional
HTTP tests send requests to the old pastebin URLs through Laravel's kernel
and check the redirects. No external website is contacted for the redirects.

## Reproduce

Use Go 1.25+, Git, Composer 2 and PHP CLI with the extensions required by
the lockfile. Run from this directory on a machine where you trust the
upstream code. The script downloads dependencies and runs application code.

```sh
go test .
./check.sh
```

The app declares PHP 8.5.*. To compare both interpreters on PHP 8.6.1,
Composer ignores the PHP upper bound during installation. These results
cover the selected cases on that version. The script leaves the app,
its tests and its lockfile unchanged.

## Runtime differences

The runner sets PHP_PATH so Symfony can look up the PHP executable without
starting a shell. TMPDIR points to the guest temporary directory. The tests
run inside a single Pest process.

The HTTP redirects write encrypted session cookies. The embedded PHP build
lacks OpenSSL. For these tests, main.go supplies the specific AES-256-CBC
encryption operation via Go's crypto/aes and crypto/cipher. Laravel handles
the session, IV generation and message authentication. The adapter has no
decryption support. Keep it confined to this test harness. The Go tests
compare its output with PHP CLI for three input lengths.

Database-backed scenarios, browser tests and production startup are outside
this selection. The published go-php build lacks PDO. Running the full
portal requires additional extensions and services.
