# Tokyo on foot

This small Laravel 13 app renders a list of Tokyo walks with Blade. A Go
HTTP server mounts this directory, then sends every request to the PHP front
controller with [phphttp.Handler](https://pkg.go.dev/github.com/syumai/go-php/phphttp).
The controller, routes, views and Composer packages stay in the Laravel tree.

## Run the Go server

Use Go 1.25 or newer, Composer 2 and PHP 8.6 for dependency installation.
Run these commands from this directory. The Go module is one level up so
Composer owns the local vendor directory.

```sh
composer install --no-dev --no-scripts --prefer-dist
go test -count=1 .
go run .
```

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
go install github.com/syumai/go-php/cmd/gphp@v0.0.0-20261227115547-ecf7a9933c44
export PATH="$(go env GOPATH)/bin:$PATH"
gphp run artisan route:list --json
mkdir -p ../bin
gphp http build -o ../bin/walks public/index.php
../bin/walks -addr 127.0.0.1:8080
```

Only the executable is needed on the target machine. Run
`./check-binary.sh` to build and test from a temporary directory. Use
a clean checkout without secrets and install production dependencies before
packaging. The compatibility tests use additional development packages.

## Upstream application tests

[Laravel.io](laravel-io) runs tests from the community portal, including SQLite-backed article creation, API requests and encrypted session cookies.
