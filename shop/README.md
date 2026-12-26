# Multi-file PHP application

Run these commands in this directory with [gphp](https://github.com/syumai/go-php#the-gphp-command) installed.

```sh
gphp run public/index.php Ada
gphp test
mkdir -p ../bin
gphp build -o ../bin/hello public/index.php
../bin/hello Ada
gphp http run public/index.php
```

Open http://localhost:8080/?name=Ada to try the same script over HTTP.
The entry point loads src/greeting.php with a relative include.
