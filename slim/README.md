# Slim on go-php

Filter cycling routes with a PSR-7 JSON API.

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
curl -H 'Content-Type: application/json' -d '{"minutes":30}' http://127.0.0.1:8080/plan
```

Only Yoyogi Park fits. A negative budget returns HTTP 422.

Go mounts this directory and runs [public/index.php](public/index.php) for each request.
Use `./local -addr 127.0.0.1:9090` to change the port.

The launcher uses `-mod=readonly` so Go leaves Composer's vendor directory
alone. It preserves existing installations. To reset the PHP packages,
move `vendor/` aside and run `./local` again.
