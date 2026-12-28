# PHP compatibility checks

[Results](RESULTS.md) compare PHP CLI 8.6.1 and the PHP 8.6.1 interpreter
compiled into gphp. The report covers selected upstream tests, individual
library operations and offline CLI commands. Each process gets a separate
temporary directory. A successful check applies to the named operation.

On macOS arm64 the selected suites reported 10,198 tests on each runtime,
with no failures or errors. Both recorded 24,239 assertions, ten skips
and six risky tests. The previous gaps in Symfony HttpFoundation and
Validator closed with the addition of intl and GMP. All 75
library checks succeeded. All 11 CLI commands succeeded on both runtimes.

## Reproduce

Use Git, Python 3.10+, Go 1.27.5+ and PHP 8.6.1. The native
reference run uses a full PHP installation including GD with FreeType, Argon2, BCMath, GMP, intl,
PDO SQLite, OpenSSL, DOM, libxml, mbstring, XML, XMLWriter, ZIP and zlib. Run these
commands in this directory with a clean checkout. Use a development machine
where you trust the locked packages and upstream tests.

```sh
go install github.com/syumai/go-php/cmd/gphp@v0.0.0-20261228163035-666b9b09b932
export PATH="$(go env GOPATH)/bin:$PATH"
gphp mod download --locked --ignore-platform-req=ext-iconv --ignore-platform-req=ext-fileinfo --ignore-platform-req=ext-zip
(cd tools && gphp mod download --locked --ignore-platform-req=ext-iconv)
(cd phpunit9 && gphp mod download --locked)
(cd phpunit11 && gphp mod download --locked)
(cd ../laravel/basic && gphp mod download --locked --ignore-platform-req=ext-iconv --ignore-platform-req=ext-fileinfo)
python3 fetch.py
python3 -m unittest test_metrics
python3 run.py
```

Both runtimes use the same vendor trees. The selected cases avoid the unsupported extension paths listed in the install commands.
The Laravel tests need dev dependencies including Testbench. Install with
`--no-dev` again before packaging the [Laravel example](../laravel/basic).
Set `GPHP` to an executable path to check a local build. Raw output stays
under the ignored logs directory. The runner regenerates RESULTS.md and
exits nonzero on an unexpected failure or if the two test counts differ.

### Detecting regressions

[baseline.json](baseline.json) records the minimum guest tests and assertions
per suite, maximum skips and risky tests, and the observed assertion and skip
gaps relative to PHP CLI. The runner checks both the absolute counts and the
runtime differences. Reducing coverage on both runtimes also fails the check.
Review changes to the upstream test selection and raw logs before adjusting
the baseline. The runner never updates it automatically.

## Upstream test selection

[fetch.py](fetch.py) checks out the exact source references in composer.lock
and copies upstream test trees into upstream/. Many Composer release archives
omit these files. [suites.py](suites.py) lists the 160 complete test files
selected from 13 packages. No individual assertions are rewritten or filtered.
The selection focuses on framework code that runs in one process without
external services.

- Laravel covers configuration, container resolution, routing, arrays,
  collections, Argon2i and Argon2id hashing, encryption, query building and SQLite grammars.
  Collator runs through the built-in ICU extension. Testbench supplies
  the framework's version helpers.
- Symfony covers routing, requests and responses, kernel events, controller
  resolution, console input and validation. The PHPUnit bridge handles
  simulated clocks and DNS. The tools project includes Symfony's ICU polyfill.
- Slim and Slim PSR-7 use their original bootstrap scripts. Twig covers the
  lexer, parser, compiler, environment and markup.
- Doctrine Collections, Guzzle PSR-7, PHP-DI and Monolog cover collections,
  messages, URIs, dependency injection, levels, formatting and processors.

The projects use separate PHPUnit installations to match test metadata.
Guzzle PSR-7 uses PHPUnit 9, PHP-DI and Monolog use 11, and the remaining
suites use 13. Each group loads its application dependencies and test
namespaces through [bootstrap.php](bootstrap.php). For example, inspect a
single operation or run a selected Laravel test file from this directory.

```sh
php check.php symfony/http-kernel
gphp run check.php symfony/http-kernel
(cd .. && gphp run -root . compatibility/tools/vendor/bin/phpunit \
    --no-configuration --do-not-cache-result --bootstrap compatibility/bootstrap.php \
    compatibility/upstream/laravel/framework/*/tests/Support/SupportCollectionTest.php)
```

## Reading the report

- PHPUnit summaries retain skips, deprecations, notices and risky tests.
  Twig has six risky tests on each runtime involving an error handler
  and tests without assertions.
  Terminal color support, PHP version and APCu affect skips. Both
  runtimes skip the expired Europe/Saratov case. The ICU data versions
  differ, so matching totals do not imply identical locale data.
- Other probes found limitations outside this selection. Monolog's logger
  tests exercise unsupported fibers. Its line formatter checks an upstream
  vendor path that differs here. Symfony HttpKernel tests requiring isolated
  child processes cannot run in gphp.
- [cases.php](cases.php) checks 75 library operations. For example, Doctrine
  executes a SQLite query and rolls back a transaction, Flysystem uses memory storage
  and extension-based MIME detection, and Finder searches a nested fixture
  directory. Finder at the virtual root can yield different results.
- The CLI checks use small local fixtures. PHPStan runs in debug mode with
  one process. The gphp invocation sets `USE_ZEND_ALLOC=0` because the default
  Zend allocator trapped during this analysis. Rector and PHP CS Fixer run in
  dry-run mode. PHP CS Fixer warns that its supported syntax ends at PHP 8.5.
  PHP_CodeSniffer uses a fixed report width and may warn when probing for a
  terminal because gphp cannot start subprocesses.
- Composer validates the locked project offline. The JWT check exercises
  HS256 and RS256. Symfony Filesystem creates, reads and removes a file
  using the guest's default temporary directory without setting TMPDIR.
- Additional exploratory runs outside the selection found unsupported
  subprocess-based stream tests in Slim and
  Guzzle, and differences in Symfony IpUtils IPv6 formatting. The
  [Laravel.io application tests](../laravel/laravel-io) have their own
  database setup and counts.
