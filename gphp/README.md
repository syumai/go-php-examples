# Run, test and build with gphp

Run these commands here with Go 1.25+ and a POSIX shell. The launcher builds
the pinned gphp CLI from the included module archive. It works without a
global gphp installation, PHP, Composer or network access.

```sh
./local run public/index.php Ada
./local test
./local build -o ./bin/hello public/index.php
./bin/hello Ada
```

Both commands that pass `Ada` print `Hello, Ada!`. To serve the same script over HTTP, run

```sh
./local http run public/index.php
```

Open http://localhost:8080/?name=Ada to see the greeting.
The entry point loads src/greeting.php with a relative include.
