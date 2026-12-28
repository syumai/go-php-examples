# PhpSpreadsheet on go-php

Create an Excel workbook with line items, formulas and a calculated total.

Copy this directory, including `offline/`, and run the following commands
here with Go 1.25+, a POSIX shell and tar. The launcher uses the bundled
Go module proxy and extracts the locked production packages into `vendor/`
on first use. PHP, Composer and network access are unnecessary.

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
