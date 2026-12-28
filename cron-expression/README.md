# Cron Expression on go-php

Calculate the next three scheduled runs in Asia/Tokyo from a fixed Friday morning.

## Run with gphp

From this directory, use Go 1.27.5+ to install the CLI once. No system PHP or Composer is required.

```sh
go install -mod=readonly github.com/syumai/go-php/cmd/gphp
gphp http run -addr 127.0.0.1:8080 public/index.php
```

In another terminal, try this request.

```sh
curl -G --data-urlencode 'schedule=0 9 * * MON-FRI' http://127.0.0.1:8080/
```

The first run is Monday, December 28, 2026 at 09:00 JST. Invalid expressions return HTTP 422. No scheduler is started.

## Build a standalone server

Stop the development server first. Build from a clean directory with the
dependencies installed. Keep secrets and generated files outside the app.

```sh
gphp http build -o ../cron-expression-server public/index.php
../cron-expression-server -addr 127.0.0.1:8080
```

## Run the Go integration

Stop any running server first. If gphp has already installed the packages,
skip the download. Use `-mod=readonly` so Go leaves PHP's `vendor/` alone.

```sh
gphp mod download --locked --no-dev
go test -mod=readonly ./...
go run -mod=readonly .
```
