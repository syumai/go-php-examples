# Symfony + Twig on go-php

Match a route with Symfony Routing, read the request with HttpFoundation and render a Twig view.

From this directory, install dependencies with Composer and run the Go server.

```sh
composer install --no-dev --no-scripts
go test .
go run .
```

In another terminal, try this request.

```sh
curl -i http://127.0.0.1:8080/bay
```

The bay ride takes 100 minutes. Unknown routes return HTTP 404.

Go mounts this directory and runs [public/index.php](public/index.php) for each request.
Use `go run . -addr 127.0.0.1:9090` to change the port.
