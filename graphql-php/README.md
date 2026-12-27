# GraphQL PHP on go-php

Select ride fields from a typed schema using a GraphQL variable.

From this directory, install dependencies with Composer and run the Go server.

```sh
composer install --no-dev --no-scripts
go test .
go run .
```

In another terminal, try this request.

```sh
curl -H 'Content-Type: application/json' -d '{"query":"query Find($id: ID!) { ride(id: $id) { name km } }","variables":{"id":"bay"}}' http://127.0.0.1:8080/
```

The returned ride is Tokyo Bay, 24 km.

Go mounts this directory and runs [public/index.php](public/index.php) for each request.
Use `go run . -addr 127.0.0.1:9090` to change the port.
