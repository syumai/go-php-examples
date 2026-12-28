# PhpSpreadsheet on go-php

Create an Excel workbook with line items, formulas and a calculated total.

With gphp installed, run these commands from this directory.

```sh
gphp mod download --locked --no-dev --ignore-platform-req=ext-fileinfo --ignore-platform-req=ext-iconv --ignore-platform-req=ext-zip
gphp http run -addr 127.0.0.1:8080 public/index.php
```

This example skips install checks for `ext-fileinfo`, `ext-iconv`, `ext-zip`. The sample
uses only features supported by the embedded interpreter.

To run the Go integration tests and server, use Go 1.25+ and a POSIX shell.
The launcher builds the pinned gphp with Go Modules and runs the same
locked install on first use. No system PHP or Composer is required.

```sh
./local test
./local
```

In another terminal, try this request.

```sh
curl -fsS http://127.0.0.1:8080/ -o /tmp/budget.xlsx
```

Open the workbook and change a quantity. The initial total in D4 is 4,800.

Go mounts this directory and runs [public/index.php](public/index.php) for each request.
Use `./local -addr 127.0.0.1:9090` to change the port.

The launcher uses `-mod=readonly` so Go leaves Composer's vendor directory
alone. It preserves existing installations. To reset the PHP packages,
move `vendor/` aside and run `./local` again.
