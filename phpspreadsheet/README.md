# PhpSpreadsheet on go-php

Create an Excel workbook with line items, formulas and a calculated total.

## Run with gphp

From this directory, use Go 1.25+ to install the CLI once. No system PHP or Composer is required.

```sh
go install github.com/syumai/go-php/cmd/gphp@latest
gphp mod download --locked --no-dev --ignore-platform-req=ext-fileinfo --ignore-platform-req=ext-iconv --ignore-platform-req=ext-zip
gphp http run -addr 127.0.0.1:8080 public/index.php
```

This example skips install checks for `ext-fileinfo`, `ext-iconv`, `ext-zip`. The sample
uses only features supported by the embedded interpreter.

To use the version pinned in go.mod without a global install, run
`./local gphp http run -addr 127.0.0.1:8080 public/index.php` in a POSIX shell.
The launcher installs the locked dependencies on first use.

In another terminal, try this request.

```sh
curl -fsS http://127.0.0.1:8080/ -o /tmp/budget.xlsx
```

Open the workbook and change a quantity. The initial total in D4 is 4,800.

## Build a standalone server

Stop the development server first. Build from a clean directory with the
dependencies installed. Keep secrets and generated files outside the app.

```sh
gphp http build -o ../phpspreadsheet-server public/index.php
../phpspreadsheet-server -addr 127.0.0.1:8080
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
