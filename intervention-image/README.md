# Intervention Image on go-php

Draw a PNG distance chart with the GD driver.

From this directory, install dependencies with Composer and run the Go server.

```sh
composer install --no-dev --no-scripts
go test .
go run .
```

In another terminal, try this request.

```sh
curl -fsS http://127.0.0.1:8080/ -o /tmp/rides.png
```

The 720 by 210 image has three bars. Each kilometer occupies 20 pixels.

Go mounts this directory and runs [public/index.php](public/index.php) for each request.
Use `go run . -addr 127.0.0.1:9090` to change the port.
