# League CSV on go-php

Read a CSV file with quoted fields and aggregate distance by route.

From this directory, install dependencies with Composer and run the Go server.

```sh
composer install --no-dev --no-scripts
go test .
go run .
```

In another terminal, try this request.

```sh
curl -fsS http://127.0.0.1:8080/
```

The two River rows total 20 km. The comma in Tokyo, Bay stays inside one field.

Go mounts this directory and runs [public/index.php](public/index.php) for each request.
Use `go run . -addr 127.0.0.1:9090` to change the port.
