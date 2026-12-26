# PHP compatibility checks

[Results](RESULTS.md) compare PHP CLI 8.6.1 and the PHP 8.6.1 interpreter
compiled into gphp. The report covers selected upstream tests, individual
library operations and offline CLI commands. Each process gets a separate
temporary directory. A successful check applies to the named operation.

On macOS arm64 the selected suites reported 5,338 tests on each runtime,
with no failures or errors. PHP CLI recorded 12,027 assertions, four skips
and three risky tests. gphp recorded 12,020 assertions, six skips and the
same three risky tests. The additional skips require intl and GMP. All 55
library checks succeeded. Ten of the 11 CLI commands succeeded on gphp.

## Reproduce

Use Git, Python 3.10+, Go 1.25+ and Composer 2 with PHP 8.6.1. The native
reference run uses a full PHP installation including GD, BCMath, GMP, intl,
OpenSSL, DOM, libxml, mbstring, XML, XMLWriter, ZIP and zlib. Run these
commands in this directory with a clean checkout. Use a development machine
where you trust the locked packages and upstream tests.

```sh
go install github.com/syumai/go-php/cmd/gphp@v0.0.0-20261226235512-d1181a72c40c
export PATH="$(go env GOPATH)/bin:$PATH"
for project in . tools phpunit9 phpunit11 ../laravel; do
    composer --working-dir="$project" install --prefer-dist --no-interaction --no-scripts
done
python3 fetch.py
python3 run.py
```

The Laravel tests need dev dependencies including Testbench. Install with
`--no-dev` again before packaging the [Laravel example](../laravel).
Set `GPHP` to an executable path to check a local build. Raw output stays
under the ignored logs directory. The runner regenerates RESULTS.md and
exits nonzero on an unexpected failure or if the two test counts differ.

## Upstream test selection

[fetch.py](fetch.py) checks out the exact source references in composer.lock
and copies upstream test trees into upstream/. Many Composer release archives
omit these files. [suites.py](suites.py) lists the 78 complete test files
selected from 13 packages. No individual assertions are rewritten or filtered.
The selection focuses on framework code that runs in one process without
external services.

- Laravel covers configuration, container resolution, routing, arrays,
  collections and HTML strings. Its run uses `gphp run -collation` for the
  comparison subset of Collator backed by Go x/text. The full intl extension
  remains unavailable. Testbench supplies the framework's version helpers.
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
(cd .. && gphp run -root . -collation compatibility/tools/vendor/bin/phpunit \
    --no-configuration --do-not-cache-result --bootstrap compatibility/bootstrap.php \
    compatibility/upstream/laravel/framework/*/tests/Support/SupportCollectionTest.php)
```

## Reading the report

- PHPUnit summaries retain skips, deprecations, notices and risky tests.
  Twig has three risky tests involving error handlers on both runtimes.
  Terminal color support, PHP version, APCu, GMP and intl affect skips.
- Other probes found limitations outside this selection. Monolog's logger
  tests exercise unsupported fibers. Its line formatter checks an upstream
  vendor path that differs here. Symfony HttpKernel tests requiring isolated
  child processes cannot run in gphp.
- [cases.php](cases.php) checks 55 library operations. For example, Doctrine
  builds SQL without connecting to a server, Flysystem uses memory storage
  and extension-based MIME detection, and Finder searches a nested fixture
  directory. Finder at the virtual root can yield different results.
- The CLI checks use small local fixtures. PHPStan runs in debug mode with
  one process. The gphp invocation sets `USE_ZEND_ALLOC=0` because the default
  Zend allocator trapped during this analysis. Rector and PHP CS Fixer run in
  dry-run mode. PHP CS Fixer warns that its supported syntax ends at PHP 8.5.
  PHP_CodeSniffer uses a fixed report width and may warn when probing for a
  terminal because gphp cannot start subprocesses.
- Composer can print its version. Project validation currently requires
  OpenSSL. The runner recognizes that specific failure and reports it as
  blocked. Use native Composer for dependency installation.
