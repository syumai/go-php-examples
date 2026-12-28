# Symfony + Twig on go-php

Match a route with Symfony Routing, read the request with HttpFoundation and render a Twig view.

## Run with gphp

From this directory, use Go 1.25+ to install the CLI once. No system PHP or Composer is required.

```sh
go install github.com/syumai/go-php/cmd/gphp@latest
gphp mod download --locked --no-dev --ignore-platform-req=ext-iconv
gphp http run -addr 127.0.0.1:8080 public/index.php
```

This example skips install checks for `ext-iconv`. The sample
uses only features supported by the embedded interpreter.

To use the version pinned in go.mod without a global install, run
`./local gphp http run -addr 127.0.0.1:8080 public/index.php` in a POSIX shell.
The launcher installs the locked dependencies on first use.

In another terminal, try this request.

```sh
curl -i http://127.0.0.1:8080/bay
```

The bay ride takes 100 minutes. Unknown routes return HTTP 404.

## Build a standalone server

Stop the development server first. Build from a clean directory with the
dependencies installed. Keep secrets and generated files outside the app.

```sh
gphp http build -o ../symfony-server public/index.php
../symfony-server -addr 127.0.0.1:8080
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
