// Command embed bundles PHP source and exposes a Go lookup function.
package main

import (
	"context"
	"embed"
	"errors"
	"io"
	"log"
	"os"

	php "github.com/syumai/go-php"
)

//go:embed app
var files embed.FS

func run(ctx context.Context, out io.Writer, ids []string) error {
	p, err := php.New(php.Config{FS: files, Stdout: out})
	if err != nil {
		return err
	}
	defer p.Close()
	prices := map[string]int{"coffee": 450, "tea": 320}
	err = p.Bind("go_price", func(_ context.Context, args []php.Value) (php.Value, error) {
		if len(args) != 1 {
			return php.Value{}, errors.New("expected one product")
		}
		id, err := php.As[string](args[0])
		if err != nil {
			return php.Value{}, err
		}
		price, ok := prices[id]
		if !ok {
			return php.Value{}, errors.New("unknown product")
		}
		return php.ValueOf(price), nil
	})
	if err != nil {
		return err
	}
	return p.RunFile(ctx, "app/receipt.php", ids)
}
func main() {
	if err := run(context.Background(), os.Stdout, os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
