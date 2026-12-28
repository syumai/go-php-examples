# Tokyo on foot

This small Laravel 13 app renders a list of Tokyo walks with Blade. A Go
HTTP server mounts this directory, then sends every request to the PHP front
controller with [phphttp.Handler](https://pkg.go.dev/github.com/syumai/go-php/phphttp).
The controller, routes, views and Composer packages stay in the Laravel tree.

## Run with gphp

From this directory, use Go 1.25+ to install the CLI once. No system PHP or Composer is required.

```sh
go install github.com/syumai/go-php/cmd/gphp@latest
gphp mod download --locked --no-dev --ignore-platform-req=ext-fileinfo --ignore-platform-req=ext-iconv
gphp http run -addr 127.0.0.1:8080 public/index.php
```

This example skips install checks for `ext-fileinfo`, `ext-iconv`. The sample
uses only features supported by the embedded interpreter.

To use the version pinned in go.mod without a global install, run
`./local gphp http run -addr 127.0.0.1:8080 public/index.php` in a POSIX shell.
The launcher installs the locked dependencies on first use.

Open http://127.0.0.1:8080/ or try these requests.

```sh
curl 'http://127.0.0.1:8080/?minutes=40'
curl http://127.0.0.1:8080/api/walks/kanda
curl -d minutes=60 http://127.0.0.1:8080/api/plan
curl -H 'Content-Type: application/json' -d '{"minutes":60}' http://127.0.0.1:8080/api/plan
curl -i -d minutes=500 http://127.0.0.1:8080/api/plan
```

The last request should return HTTP 422. The app is stateless and uses
URL-encoded forms or JSON. It needs no database, application key or asset build.
It leaves out the session, cookie encryption and CSRF middleware groups.
The POST endpoint only calculates a suggested itinerary. Keep the sample
on localhost. Laravel needs write access to bootstrap/cache and storage.

## Build a standalone server

```sh
mkdir -p bin
gphp run artisan route:list --json
gphp http build -o bin/walks public/index.php
gphp licenses -binary bin/walks > bin/THIRD-PARTY-NOTICES.txt
./bin/walks -addr 127.0.0.1:8080
```

Only the executable is needed on the target machine. Run
`./local check` to build and test from a temporary directory. Use
a clean checkout without secrets for packaging. The compatibility tests use additional development packages.

## Review before distribution

Generate the notice report from the exact executable you ship. Review
`REVIEW` lines, application rights, data and other assets. The license
for the interpreter's own code does not cover your application or Composer
packages. Provide the sources and relinking material described in the
[go-php distribution guide](https://github.com/syumai/go-php/blob/main/DISTRIBUTION.md).
Use `gphp licenses -strict -binary bin/walks` to fail on unresolved
metadata. Keep generated reports outside the packaged directory.

With this lockfile, the production build reports 75 Composer packages.
The development build reports 79 and flags missing license files for
orchestra/sidekick and orchestra/testbench-core. Both reports flag the
missing application license at the project root. The interpreter's MIT
license does not resolve that warning.

## Separate integration suite

[Laravel.io](laravel-io) runs tests from the community portal, including SQLite-backed article creation, API requests and encrypted session cookies.

## Run the Go integration

Use a POSIX shell to test and start the custom Go handler.

```sh
./local test
./local
```

The launcher uses `-mod=readonly` so Go leaves Composer's vendor directory
alone. It preserves existing installations. To reset the PHP packages,
move `vendor/` aside and run `./local` again.
