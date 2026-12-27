// Run Laravel.io's Pest tests using the embedded PHP interpreter.
package main

import (
	"context"
	"log"
	"os"

	php "github.com/syumai/go-php"
)

func run() error {
	p, err := php.New(php.Config{
		Root:  os.Args[1],
		Env:   []string{"GPHP_CLI=1", "PHP_PATH=/gphp", "TMPDIR=/tmp", "DB_CONNECTION=sqlite", "DB_DATABASE=:memory:"},
		Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr,
	})
	if err != nil {
		return err
	}
	defer p.Close()
	return p.RunFile(context.Background(), "vendor/bin/pest", os.Args[2:])
}

func main() {
	if len(os.Args) < 3 {
		log.Fatal("usage: laravel-io ROOT PEST_ARGS...")
	}
	if err := run(); err != nil {
		if code, ok := php.ExitCode(err); ok {
			os.Exit(code)
		}
		log.Fatal(err)
	}
}
