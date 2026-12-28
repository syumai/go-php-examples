# Dompdf on go-php

Render an A5 cycling guide as a PDF in memory.

## Run with gphp

From this directory, use Go 1.27.5+ to install the CLI once. No system PHP or Composer is required.

```sh
go install github.com/syumai/go-php/cmd/gphp@latest
gphp mod download --locked --no-dev --ignore-platform-req=ext-iconv
gphp http run -addr 127.0.0.1:8080 public/index.php
```

This example skips install checks for `ext-iconv`. The sample
uses only features supported by the embedded interpreter.

In another terminal, try this request.

```sh
curl -fsS http://127.0.0.1:8080/ -o /tmp/rides.pdf
```

Open the PDF to see the distance and duration of each ride.

## Build a standalone server

Stop the development server first. Build from a clean directory with the
dependencies installed. Keep secrets and generated files outside the app.

```sh
gphp http build -o ../dompdf-server public/index.php
../dompdf-server -addr 127.0.0.1:8080
```

## Run the Go integration

Stop any running server first. If gphp has already installed the packages,
skip the download. Use `-mod=readonly` so Go leaves PHP's `vendor/` alone.

```sh
gphp mod download --locked --no-dev --ignore-platform-req=ext-iconv
go test -mod=readonly ./...
go run -mod=readonly .
```
