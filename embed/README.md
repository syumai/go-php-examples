# A PHP receipt in one Go executable

Go embeds the PHP application, supplies a product lookup through `PHP.Bind`,
and passes the product IDs to `PHP.RunFile`. The PHP script prints the receipt.
The executable can run from a directory without any PHP files.

Use Go 1.25+ and a POSIX shell. Go Modules fetches the pinned interpreter on first use.

```sh
./local test
./local build -o bin/receipt .
./bin/receipt tea coffee
```

The receipt totals 770 JPY. An unknown product returns an error from Go to PHP.
