# Cron Expression on go-php

Calculate the next three scheduled runs in Asia/Tokyo from a fixed Friday morning.

With gphp installed, run these commands from this directory.

```sh
gphp mod download --locked --no-dev
gphp http run -addr 127.0.0.1:8080 public/index.php
```

To run the Go integration tests and server, use Go 1.25+ and a POSIX shell.
The launcher builds the pinned gphp with Go Modules and runs the same
locked install on first use. No system PHP or Composer is required.

```sh
./local test
./local
```

In another terminal, try this request.

```sh
curl -G --data-urlencode 'schedule=0 9 * * MON-FRI' http://127.0.0.1:8080/
```

The first run is Monday, December 28, 2026 at 09:00 JST. Invalid expressions return HTTP 422. No scheduler is started.

Go mounts this directory and runs [public/index.php](public/index.php) for each request.
Use `./local -addr 127.0.0.1:9090` to change the port.

The launcher uses `-mod=readonly` so Go leaves Composer's vendor directory
alone. It preserves existing installations. To reset the PHP packages,
move `vendor/` aside and run `./local` again.
