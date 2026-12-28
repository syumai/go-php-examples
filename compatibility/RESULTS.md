# Compatibility results

Each row runs in a new process. See [the methodology](README.md) for scope and flags.

## Upstream tests

| Package | Check | PHP CLI | gphp |
| --- | --- | --- | --- |
| laravel/framework v13.49.0 | 17 files on PHPUnit 13.5.6 | Tests: 1775, Assertions: 8050, PHPUnit Deprecations: 1. | Tests: 1775, Assertions: 8050, PHPUnit Deprecations: 1. |
| symfony/routing v8.2.2 | 8 files on PHPUnit 13.5.6 | Tests: 596, Assertions: 1261, PHPUnit Deprecations: 1. | Tests: 596, Assertions: 1261, PHPUnit Deprecations: 1. |
| symfony/http-foundation v8.2.2 | 19 files on PHPUnit 13.5.6 | Tests: 1502, Assertions: 3043, PHPUnit Deprecations: 1, Skipped: 1. | Tests: 1502, Assertions: 3043, PHPUnit Deprecations: 1, Skipped: 1. |
| symfony/http-kernel v8.2.2 | 5 files on PHPUnit 13.5.6 | Tests: 126, Assertions: 212, PHPUnit Deprecations: 1. | Tests: 126, Assertions: 212, PHPUnit Deprecations: 1. |
| symfony/console v8.2.2 | 5 files on PHPUnit 13.5.6 | Tests: 259, Assertions: 572, PHPUnit Deprecations: 1, Skipped: 1. | Tests: 259, Assertions: 572, PHPUnit Deprecations: 1, Skipped: 1. |
| slim/slim 4.16.3 | 5 files on PHPUnit 13.5.6 | Tests: 197, Assertions: 327, PHPUnit Deprecations: 1. | Tests: 197, Assertions: 327, PHPUnit Deprecations: 1. |
| slim/psr7 1.9.0 | 11 files on PHPUnit 13.5.6 | Tests: 353, Assertions: 534, PHPUnit Deprecations: 1, PHPUnit Notices: 2. | Tests: 353, Assertions: 534, PHPUnit Deprecations: 1, PHPUnit Notices: 2. |
| symfony/validator v8.2.2 | 25 files on PHPUnit 13.5.6 | Tests: 3131, Assertions: 5240, PHPUnit Deprecations: 1, Skipped: 1. | Tests: 3131, Assertions: 5240, PHPUnit Deprecations: 1, Skipped: 1. |
| doctrine/collections 3.1.1 | 8 files on PHPUnit 13.5.6 | Tests: 236, Assertions: 539, PHPUnit Deprecations: 1. | Tests: 236, Assertions: 539, PHPUnit Deprecations: 1. |
| guzzlehttp/psr7 2.13.9 | 25 files on PHPUnit 9.6.39 | Tests: 1281, Assertions: 2783, Skipped: 4. | Tests: 1281, Assertions: 2783, Skipped: 4. |
| php-di/php-di 7.1.2 | 5 files on PHPUnit 11.5.58 | Tests: 31, Assertions: 59, Skipped: 3. | Tests: 31, Assertions: 59, Skipped: 3. |
| monolog/monolog 3.14.0 | 6 files on PHPUnit 11.5.58 | Tests: 136, Assertions: 325, PHPUnit Deprecations: 12. | Tests: 136, Assertions: 325, PHPUnit Deprecations: 12. |
| twig/twig v3.32.1 | 21 files on PHPUnit 13.5.6 | Tests: 575, Assertions: 1294, PHPUnit Deprecations: 6, PHPUnit Notices: 3, Risky: 6. | Tests: 575, Assertions: 1294, PHPUnit Deprecations: 6, PHPUnit Notices: 3, Risky: 6. |
## Library operations

| Package | Check | PHP CLI | gphp |
| --- | --- | --- | --- |
| symfony/http-kernel v8.2.2 | Dispatch an HTTP request to a controller | OK | OK |
| symfony/routing v8.2.2 | Match a path parameter | OK | OK |
| symfony/console v8.2.2 | Bind command arguments | OK | OK |
| symfony/cache v8.2.2 | Save and get a cache item | OK | OK |
| symfony/validator v8.2.2 | Reject a negative number | OK | OK |
| symfony/serializer v8.2.2 | Encode JSON | OK | OK |
| symfony/yaml v8.2.2 | Round-trip nested YAML | OK | OK |
| symfony/dom-crawler v8.2.2 | Extract HTML text with XPath | OK | OK |
| symfony/css-selector v8.2.1 | Convert CSS to XPath | OK | OK |
| slim/slim 4.16.3 | Route a PSR-7 request | OK | OK |
| twig/twig v3.32.1 | Render an escaped template | OK | OK |
| php-di/php-di 7.1.2 | Resolve a dependency | OK | OK |
| doctrine/collections 3.1.1 | Filter a collection | OK | OK |
| doctrine/dbal 4.6.0 | Execute a SQLite query and roll back a transaction | OK | OK |
| illuminate/collections v13.49.0 | Map and sum a collection | OK | OK |
| guzzlehttp/guzzle 7.19.2 | Execute a request with a mock handler | OK | OK |
| guzzlehttp/psr7 2.13.9 | Replace a URI query | OK | OK |
| monolog/monolog 3.14.0 | Write a structured log record | OK | OK |
| nesbot/carbon 3.17.0 | Compute a leap day | OK | OK |
| dragonmantank/cron-expression v3.6.1 | Calculate the next cron run | OK | OK |
| composer/semver 3.6.2 | Check a package constraint | OK | OK |
| nikic/php-parser v5.10.0 | Parse a PHP expression into an AST | OK | OK |
| vlucas/phpdotenv v5.8.1 | Parse a dotenv string | OK | OK |
| league/commonmark 2.11.5 | Render a Markdown heading | OK | OK |
| erusev/parsedown 1.8.0 | Render Markdown emphasis | OK | OK |
| league/csv 9.31.1 | Read a quoted CSV field | OK | OK |
| league/flysystem 3.36.0 | In-memory read/write with extension-based MIME detection | OK | OK |
| league/uri 7.10.1 | Read the host of a URI | OK | OK |
| ramsey/uuid 4.10.0 | Generate and parse a UUID | OK | OK |
| brick/math 0.17.2 | Multiply large integers | OK | OK |
| webmozart/assert 2.6.0 | Check a non-empty string | OK | OK |
| fakerphp/faker v1.24.1 | Generate a formatted value | OK | OK |
| egulias/email-validator 4.0.5 | Validate an email address | OK | OK |
| phpmailer/phpmailer v7.5.0 | Compose a MIME message without delivery | OK | OK |
| firebase/php-jwt v7.3.1 | Sign and verify HS256 and RS256 tokens | OK | OK |
| predis/predis v3.8.2 | Build a Redis command without a connection | OK | OK |
| webonyx/graphql-php v15.54.6 | Execute a GraphQL query | OK | OK |
| phpoffice/phpspreadsheet 5.13.0 | Set and read a spreadsheet cell | OK | OK |
| intervention/image 3.11.10 | Create a GD image | OK | OK |
| dompdf/dompdf v3.1.6 | Render a PDF in memory | OK | OK |
| cakephp/validation 5.4.6 | Reject an empty required name | OK | OK |
| laminas/laminas-diactoros 3.10.2 | Read a JSON response | OK | OK |
| nette/utils v4.1.7 | Convert case in a UTF-8 string | OK | OK |
| mustache/mustache v3.2.0 | Render a Mustache variable | OK | OK |
| symfony/mailer v8.2.2 | Prepare mail with a null transport | OK | OK |
| opis/closure 4.5.0 | Round-trip a locally created closure | OK | OK |
| phpoffice/phpword 1.4.0 | Create a document and add text | OK | OK |
| symfony/expression-language v8.2.2 | Evaluate an expression | OK | OK |
| symfony/finder v8.2.2 | Find a local PHP source file | OK | OK |
| symfony/filesystem v8.2.2 | Create, read and delete a temporary file | OK | OK |
| symfony/string v8.2.2 | Turn a string into camel case | OK | OK |
| symfony/translation v8.2.2 | Translate with an array loader | OK | OK |
| symfony/uid v8.2.1 | Round-trip a UUID | OK | OK |
| doctrine/inflector 2.1.1 | Pluralize a noun | OK | OK |
| league/mime-type-detection 1.17.0 | Detect a MIME type from an extension | OK | OK |
| symfony/http-foundation v8.2.2 | Parse a JSON request and negotiate languages | OK | OK |
| symfony/event-dispatcher v8.2.1 | Respect priority and stop propagation | OK | OK |
| symfony/mime v8.2.2 | Encode a Unicode email subject | OK | OK |
| symfony/clock v8.2.0 | Advance a mock clock across midnight | OK | OK |
| symfony/var-exporter v8.2.2 | Restore shared object identity | OK | OK |
| symfony/var-dumper v8.2.1 | Inspect an array without printing it | OK | OK |
| guzzlehttp/promises 2.6.5 | Recover from a rejected promise | OK | OK |
| slim/psr7 1.9.0 | Keep the original request immutable | OK | OK |
| nikic/fast-route 1.4.0 | Dispatch constrained route parameters | OK | OK |
| league/container 5.2.0 | Resolve a shared factory once | OK | OK |
| league/config v1.2.0 | Validate typed configuration | OK | OK |
| league/flysystem-memory 3.31.0 | Move a binary file and check its size | OK | OK |
| nette/schema v1.4.0 | Reject a value below a numeric minimum | OK | OK |
| masterminds/html5 2.13.0 | Parse malformed HTML into a DOM tree | OK | OK |
| ramsey/collection 2.1.1 | Filter a typed collection | OK | OK |
| phpoption/phpoption 1.10.0 | Map present and absent values | OK | OK |
| composer/pcre 3.4.0 | Extract Unicode named captures | OK | OK |
| illuminate/macroable v13.49.0 | Bind a closure to a macro receiver | OK | OK |
| laravel/serializable-closure v2.2.0 | Serialize a closure with a captured variable | OK | OK |
| dflydev/dot-access-data v3.0.3 | Update nested configuration by path | OK | OK |
## Command-line tools

| Package | Check | PHP CLI | gphp |
| --- | --- | --- | --- |
| phpunit/phpunit 13.5.6 | Version | OK | OK |
| phpstan/phpstan 2.4.1 | Level 0 analysis | OK | OK |
| rector/rector 2.9.7 | One rule, dry run | OK | OK |
| squizlabs/php_codesniffer 4.0.4 | PSR-12 | OK | OK |
| friendsofphp/php-cs-fixer v3.95.33 | Single quote rule, dry run | OK | OK |
| composer/composer 2.11.4 | Version | OK | OK |
| composer/composer 2.11.4 | Validate project | OK | OK |
| nikic/php-parser v5.10.0 | Dump AST | OK | OK |
| seld/jsonlint 1.12.5 | Validate JSON | OK | OK |
| symfony/yaml v8.2.2 | Validate YAML | OK | OK |
| laravel/framework v13.49.0 | Artisan route list | OK | OK |
