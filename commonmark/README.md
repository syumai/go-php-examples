# CommonMark on go-php

Preview a Markdown form with raw HTML stripped and unsafe links disabled.

From this directory, install dependencies with Composer and run the Go server.

```sh
composer install --no-dev --no-scripts
go test .
go run .
```

In another terminal, try this request.

```sh
curl --data-urlencode 'source=Hello **Tokyo**' http://127.0.0.1:8080/
```

The HTML contains `<strong>Tokyo</strong>`. Open the same URL in a browser to edit the source.

Go mounts this directory and runs [public/index.php](public/index.php) for each request.
Use `go run . -addr 127.0.0.1:9090` to change the port.
