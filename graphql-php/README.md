# GraphQL PHP on go-php

Select ride fields from a typed schema using a GraphQL variable.

## Run with gphp

From this directory, use Go 1.27.5+ to install the CLI once. No system PHP or Composer is required.

```sh
go install -mod=readonly github.com/syumai/go-php/cmd/gphp
gphp http run -addr 127.0.0.1:8080 public/index.php
```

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

Stop any running server first. If gphp has already installed the packages,
skip the download. Use `-mod=readonly` so Go leaves PHP's `vendor/` alone.

```sh
gphp mod download --locked --no-dev
go test -mod=readonly ./...
go run -mod=readonly .
```
