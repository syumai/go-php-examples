# Cron Expression on go-php

Calculate the next three scheduled runs in Asia/Tokyo from a fixed Friday morning.

From this directory, install dependencies with Composer and run the Go server.

```sh
composer install --no-dev --no-scripts
go test .
go run .
```

In another terminal, try this request.

```sh
curl -G --data-urlencode 'schedule=0 9 * * MON-FRI' http://127.0.0.1:8080/
```

The first run is Monday, December 28, 2026 at 09:00 JST. Invalid expressions return HTTP 422. No scheduler is started.

Go mounts this directory and runs [public/index.php](public/index.php) for each request.
Use `go run . -addr 127.0.0.1:9090` to change the port.
