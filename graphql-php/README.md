# GraphQL PHP on go-php

Select ride fields from a typed schema using a GraphQL variable.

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
curl -H 'Content-Type: application/json' -d '{"query":"query Find($id: ID!) { ride(id: $id) { name km } }","variables":{"id":"bay"}}' http://127.0.0.1:8080/
```

The returned ride is Tokyo Bay, 24 km.

Go mounts this directory and runs [public/index.php](public/index.php) for each request.
Use `./local -addr 127.0.0.1:9090` to change the port.


The launcher uses `-mod=readonly` so Go leaves Composer's vendor directory
alone. It preserves existing installations. To reset the PHP packages,
move `vendor/` aside and run `./local` again.
