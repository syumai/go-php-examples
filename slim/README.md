# Slim on go-php

Filter cycling routes with a PSR-7 JSON API.

From this directory, install dependencies with Composer and run the Go server.

```sh
composer install --no-dev --no-scripts
go test .
go run .
```

In another terminal, try this request.

```sh
curl -H 'Content-Type: application/json' -d '{"minutes":30}' http://127.0.0.1:8080/plan
```

Only Yoyogi Park fits. A negative budget returns HTTP 422.

Go mounts this directory and runs [public/index.php](public/index.php) for each request.
Use `go run . -addr 127.0.0.1:9090` to change the port.
