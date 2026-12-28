# GraphQL PHP on go-php

Select ride fields from a typed schema using a GraphQL variable.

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
curl -H 'Content-Type: application/json' -d '{"query":"query Find($id: ID!) { ride(id: $id) { name km } }","variables":{"id":"bay"}}' http://127.0.0.1:8080/
```

The returned ride is Tokyo Bay, 24 km.

## Build a standalone server

Stop the development server first. Build from a clean directory with the
dependencies installed. Keep secrets and generated files outside the app.

```sh
gphp http build -o ../graphql-php-server public/index.php
../graphql-php-server -addr 127.0.0.1:8080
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
