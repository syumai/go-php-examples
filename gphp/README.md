# Run, test and build with gphp

Run these commands in this directory with [gphp](https://github.com/syumai/go-php#the-gphp-command) installed.

```sh
gphp run public/index.php Ada
gphp test
mkdir -p ../bin
gphp build -o ../bin/hello public/index.php
../bin/hello Ada
```

Both commands that pass `Ada` print `Hello, Ada!`. To serve the same script over HTTP, run

```sh
gphp http run public/index.php
```

Open http://localhost:8080/?name=Ada to see the greeting.
The entry point loads src/greeting.php with a relative include.
