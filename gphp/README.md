# Run, test and build with gphp

Install gphp with Go 1.25+ and run these commands from this directory.

```sh
go install github.com/syumai/go-php/cmd/gphp@latest
mkdir -p bin
gphp run public/index.php Ada
gphp test
gphp build -o ./bin/hello public/index.php
./bin/hello Ada
```

Both commands that pass `Ada` print `Hello, Ada!`. To serve the same script over HTTP, run

```sh
gphp http run public/index.php
```

Open http://localhost:8080/?name=Ada to see the greeting.
The entry point loads src/greeting.php with a relative include.

To use the pinned version with a POSIX shell, replace `gphp` with `./local`.
The launcher builds it through Go Modules.
