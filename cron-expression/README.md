# Cron Expression on go-php

Calculate the next three scheduled runs in Asia/Tokyo from a fixed Friday morning.

## Run with gphp

From this directory, use Go 1.25+ to install the CLI once. No system PHP or Composer is required.

```sh
go install github.com/syumai/go-php/cmd/gphp@latest
gphp http run -addr 127.0.0.1:8080 public/index.php
```

To use the version pinned in go.mod without a global install, run
`./local gphp http run -addr 127.0.0.1:8080 public/index.php` in a POSIX shell.
The launcher installs the locked dependencies on first use.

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

Use a POSIX shell to test and start the custom Go handler.

```sh
./local test
./local
```

Go mounts this directory and runs [public/index.php](public/index.php) for each request.
Use `./local -addr 127.0.0.1:9090` to change the port.

The launcher uses `-mod=readonly` so Go leaves Composer's vendor directory
alone. It preserves existing installations. To reset the PHP packages,
move `vendor/` aside and run `./local` again.
