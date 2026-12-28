# Run, test and build with gphp

Install gphp with Go 1.25+ and run these commands from this directory.

```sh
go install github.com/syumai/go-php/cmd/gphp@latest
mkdir -p bin
gphp run public/index.php Ada
gphp test
gphp test -c -o bin/greeting.test
./bin/greeting.test
gphp build -o ./bin/hello public/index.php
./bin/hello Ada
```

The test executable includes the PHP tests and their dependencies.
Both commands that pass `Ada` print `Hello, Ada!`. To serve the same script over HTTP, run

```sh
gphp http run public/index.php
```

Open http://localhost:8080/?name=Ada to see the greeting.
The entry point loads src/greeting.php with a relative include.

To use the pinned version with a POSIX shell, replace `gphp` with `./local`.
The launcher uses `go tool gphp` with the version in go.mod.

To build an HTTP server, stop the development server and run

```sh
gphp http build -o bin/server public/index.php
gphp licenses -binary bin/server > bin/notices.txt
./bin/server -addr 127.0.0.1:8080
```

Review the notices and application license before redistribution.
