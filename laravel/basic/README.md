# Tokyo on foot

A multi-page Laravel 13 walking guide. Laravel renders every page with
Blade, including the route details, planner, itinerary and errors. Links
and forms work with JavaScript disabled. The PHP entry point is
[public/index.php](public/index.php). The Go integration serves the same
application through [phphttp.Handler](https://pkg.go.dev/github.com/syumai/go-php/phphttp).

## Run with gphp

From this directory, use Go 1.27.5+ to install the CLI once. No system PHP or Composer is required.

```sh
go install -mod=readonly github.com/syumai/go-php/cmd/gphp
gphp http run -addr 127.0.0.1:8080 public/index.php
```

## Try the guide

1. Open [the walks](http://127.0.0.1:8080/), filter by duration and follow
   the link to [Kanda](http://127.0.0.1:8080/walks/kanda).
2. Choose **Plan this walk**, enter a start time and pick a break length.
3. Choose **View itinerary**. A 09:00 start with a 15-minute break
   puts you in Jimbocho at 10:05. Use **Edit plan** to change your choices.
4. Bookmark the itinerary URL, share it or print it. Times are local to
   Tokyo. A walk that crosses midnight shows `+1 day`.

The [routes](routes/web.php) use the same [walk data](config/walks.php)
for HTML and JSON. Each stop stores a cumulative walking time in minutes.
The break follows the second stop. The planner uses GET because it only
calculates a schedule. Invalid input returns the form with HTTP 422.

## Check the responses

```sh
curl 'http://127.0.0.1:8080/?minutes=40'
curl 'http://127.0.0.1:8080/itinerary?walk=kanda&start=09%3A00&pause=15'
curl http://127.0.0.1:8080/api/walks/kanda
curl -d minutes=60 http://127.0.0.1:8080/api/plan
curl -H 'Content-Type: application/json' -d '{"minutes":60}' http://127.0.0.1:8080/api/plan
curl -i -d minutes=500 http://127.0.0.1:8080/api/plan
```

The last request should return HTTP 422. The app is stateless and uses
URL-encoded forms or JSON. It needs no database, application key or asset build.
It leaves out the session, cookie encryption and CSRF middleware groups.
The JSON POST endpoint lists walks within the given time budget. Keep the sample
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
`./check-binary.sh` to build and test from a temporary directory. Use
a clean checkout without secrets for packaging. The compatibility tests use additional development packages.

## Review before distribution

Generate the notice report from the exact executable you ship. Review
`REVIEW` lines, application rights, data and other assets. The license
for the interpreter's own code does not cover your application or Composer
packages. Provide the sources and relinking material described in the
[go-php distribution guide](https://github.com/syumai/go-php/blob/main/DISTRIBUTION.md).
Use `gphp licenses -strict -binary bin/walks` to fail on unresolved
metadata. Keep generated reports outside the packaged directory.

With this lockfile, the production build reports 74 Composer packages.
The development build reports 78 and flags missing license files for
orchestra/sidekick and orchestra/testbench-core. Both reports flag the
missing application license at the project root. The interpreter's MIT
license does not resolve that warning.

## Separate integration suite

[Laravel.io](../laravel-io) runs tests from the community portal, including SQLite-backed article creation, API requests and encrypted session cookies.

## Run the Go integration

Stop any running server first. If gphp has already installed the packages,
skip the download. Use `-mod=readonly` so Go leaves PHP's `vendor/` alone.

```sh
gphp mod download --locked --no-dev
go test -mod=readonly ./...
go run -mod=readonly .
```
