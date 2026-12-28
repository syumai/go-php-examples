# PhpSpreadsheet on go-php

Create an Excel workbook with line items, formulas and a calculated total.

## Run with gphp

From this directory, use Go 1.27.5+ to install the CLI once. No system PHP or Composer is required.

```sh
go install -mod=readonly github.com/syumai/go-php/cmd/gphp
gphp http run -addr 127.0.0.1:8080 public/index.php
```

In another terminal, try this request.

```sh
curl -fsS http://127.0.0.1:8080/ -o /tmp/budget.xlsx
```

Run `gphp test` after installing the dependencies to write and reload the
workbook with PhpSpreadsheet and PHP's built-in ZIP extension.

Open the workbook and change a quantity. The initial total in D4 is 4,800.

## Build a standalone server

Stop the development server first. Build from a clean directory with the
dependencies installed. Keep secrets and generated files outside the app.

```sh
gphp http build -o ../phpspreadsheet-server public/index.php
../phpspreadsheet-server -addr 127.0.0.1:8080
```

## Run the Go integration

Stop any running server first. If gphp has already installed the packages,
skip the download. Use `-mod=readonly` so Go leaves PHP's `vendor/` alone.

```sh
gphp mod download --locked --no-dev
go test -mod=readonly ./...
go run -mod=readonly .
```
