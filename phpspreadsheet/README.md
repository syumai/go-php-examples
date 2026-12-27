# PhpSpreadsheet on go-php

Create an Excel workbook with line items, formulas and a calculated total.

From this directory, install dependencies with Composer and run the Go server.

```sh
composer install --no-dev --no-scripts
go test .
go run .
```

In another terminal, try this request.

```sh
curl -fsS http://127.0.0.1:8080/ -o /tmp/budget.xlsx
```

Open the workbook and change a quantity. The initial total in D4 is 4,800.

Go mounts this directory and runs [public/index.php](public/index.php) for each request.
Use `go run . -addr 127.0.0.1:9090` to change the port.
