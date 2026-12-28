# CommonMark on go-php

Preview a Markdown form with raw HTML stripped and unsafe links disabled.

## Run with gphp

From this directory, use Go 1.27.5+ to install the CLI once. No system PHP or Composer is required.

```sh
go install -mod=readonly github.com/syumai/go-php/cmd/gphp
gphp http run -addr 127.0.0.1:8080 public/index.php
```

In another terminal, try this request.

```sh
curl --data-urlencode 'source=Hello **Tokyo**' http://127.0.0.1:8080/
```

The HTML contains `<strong>Tokyo</strong>`. Open the same URL in a browser to edit the source.

## Build a standalone server

Stop the development server first. Build from a clean directory with the
dependencies installed. Keep secrets and generated files outside the app.

```sh
gphp http build -o ../commonmark-server public/index.php
../commonmark-server -addr 127.0.0.1:8080
```

## Run the Go integration

Stop any running server first. If gphp has already installed the packages,
skip the download. Use `-mod=readonly` so Go leaves PHP's `vendor/` alone.

```sh
gphp mod download --locked --no-dev
go test -mod=readonly ./...
go run -mod=readonly .
```
